package kpi

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"pv-logger/logging"
	"pvlogger-kpi-exporter/internal/config"
)

// httpClient bounds the call to the data accessor, reading the body included.
// http.Get uses http.DefaultClient, which has no timeout, so an unresponsive
// data accessor would hang the CronJob (security finding 40). 30 s, like the other
// Go HTTP clients in the repo. A variable only so tests can shorten it.
var httpClient = &http.Client{Timeout: 30 * time.Second}

// FetchExport fetches what one export carries: the latest KPI row and the mean
// power of the window that ends at that row's timestamp, so the averages
// describe the same moment as lastUpdateTime (ADR-0021).
func FetchExport(cfg *config.Config) (*Export, error) {
	latest, err := FetchKpis(cfg)
	if err != nil {
		return nil, err
	}
	average, err := FetchAveragePower(cfg, latest.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &Export{Latest: latest, Average: average}, nil
}

func FetchKpis(cfg *config.Config) (*Values, error) {
	kpiValues := Values{}
	if err := getJSON(dataAccessorURL(cfg, cfg.RestPath, nil), &kpiValues); err != nil {
		return nil, fmt.Errorf("failed to fetch KPIs: %w", err)
	}
	return &kpiValues, nil
}

// FetchAveragePower fetches the mean power of the KPI rows in
// (until - cfg.AverageMinutes, until]; until is epoch millis.
func FetchAveragePower(cfg *config.Config, until int64) (*AveragePower, error) {
	query := url.Values{}
	query.Set("until", strconv.FormatInt(until, 10))
	query.Set("minutes", strconv.Itoa(cfg.AverageMinutes))
	average := AveragePower{}
	if err := getJSON(dataAccessorURL(cfg, cfg.RestAveragePath, query), &average); err != nil {
		return nil, fmt.Errorf("failed to fetch the average power: %w", err)
	}
	return &average, nil
}

func dataAccessorURL(cfg *config.Config, path string, query url.Values) string {
	u := &url.URL{
		Scheme:   cfg.RestProtocol,
		Host:     net.JoinHostPort(cfg.RestHost, cfg.RestPort),
		Path:     path,
		RawQuery: query.Encode(),
	}
	return u.String()
}

func getJSON(targetURL string, target any) error {
	resp, err := httpClient.Get(targetURL)
	if err != nil {
		return err
	}
	defer func(body io.ReadCloser) {
		err := body.Close()
		if err != nil {
			logging.Error("failed to close response body", "error", err)
		}
	}(resp.Body)
	logging.Info("received response", "url", targetURL, "status", resp.Status)
	body, readErr := io.ReadAll(resp.Body)
	if logging.DebugEnabled() {
		logging.Debug("received message", "body", string(body))
	}
	if readErr != nil {
		return fmt.Errorf("failed to read response body: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return nil
}
