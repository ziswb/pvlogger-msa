package kpi

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"pvlogger-kpi-exporter/internal/config"
)

// An unresponsive data accessor must fail the export instead of hanging the
// CronJob (security finding 40).
func TestFetchKpis_TimesOutOnStalledServer(t *testing.T) {
	stop := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-stop:
		}
	}))
	defer srv.Close()
	defer close(stop) // runs first: lets the stalled handler return
	defer func(c *http.Client) { httpClient = c }(httpClient)
	httpClient = &http.Client{Timeout: 100 * time.Millisecond}

	u, _ := url.Parse(srv.URL)
	host, port, _ := net.SplitHostPort(u.Host)
	cfg := &config.Config{RestProtocol: u.Scheme, RestHost: host, RestPort: port, RestPath: "/kpi"}

	start := time.Now()
	if _, err := FetchKpis(cfg); err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("expected to give up after ~100ms, took %s", elapsed)
	}
}

func TestFetchKpis_DefaultClientHasTimeout(t *testing.T) {
	if httpClient.Timeout != 30*time.Second {
		t.Errorf("expected a 30s timeout, got %s", httpClient.Timeout)
	}
}

// One export = the latest row plus the mean of the window ending at that row's
// timestamp, asked for with the configured window.
func TestFetchExport_AveragesUpToTheLatestRow(t *testing.T) {
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_, _ = w.Write([]byte(`{"createdAt":1760994900123,"solarPower":4.2}`))
		case "/average":
			gotQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"from":1760994600123,"until":1760994900123,"samples":5,"solarPower":4.1}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	export, err := FetchExport(testConfig(t, srv.URL, 15))
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery.Get("until") != "1760994900123" || gotQuery.Get("minutes") != "15" {
		t.Errorf("average asked with %v, want until=1760994900123 minutes=15", gotQuery)
	}
	if export.Latest.SolarPower != 4.2 || export.Average.SolarPower != 4.1 || export.Average.Samples != 5 {
		t.Errorf("unexpected export %+v / %+v", export.Latest, export.Average)
	}
}

// No average, no export: a file with made-up averages would be worse than
// one missed pull.
func TestFetchExport_FailsWithoutAverage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			_, _ = w.Write([]byte(`{"createdAt":1760994900123}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	if _, err := FetchExport(testConfig(t, srv.URL, 5)); err == nil {
		t.Fatal("expected an error when the average is missing")
	}
}

func testConfig(t *testing.T, serverURL string, minutes int) *config.Config {
	t.Helper()
	u, _ := url.Parse(serverURL)
	host, port, _ := net.SplitHostPort(u.Host)
	return &config.Config{RestProtocol: u.Scheme, RestHost: host, RestPort: port, RestPath: "/latest",
		RestAveragePath: "/average", AverageMinutes: minutes}
}
