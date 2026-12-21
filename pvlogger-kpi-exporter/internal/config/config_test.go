package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("KPI_EXPORT_PATH", "/tmp/export")
	t.Setenv("KPI_FILE_PREFIX", "kpi")
	t.Setenv("KPI_KEY_PREFIX", "site")

	_ = os.Unsetenv("REST_HOST")
	_ = os.Unsetenv("REST_PORT")
	_ = os.Unsetenv("REST_PATH")
	_ = os.Unsetenv("REST_PROTOCOL")
	_ = os.Unsetenv("REST_AVERAGE_PATH")
	_ = os.Unsetenv("KPI_AVERAGE_MINUTES")

	cfg := Load()

	if cfg.ExportPath != "/tmp/export" {
		t.Errorf("expected '/tmp/export', got '%s'", cfg.ExportPath)
	}
	if cfg.FilePrefix != "kpi" {
		t.Errorf("expected 'kpi', got '%s'", cfg.FilePrefix)
	}
	if cfg.RestHost != "localhost" {
		t.Errorf("expected default host 'localhost', got '%s'", cfg.RestHost)
	}
	if cfg.RestPort != "8083" {
		t.Errorf("expected default port '8083', got '%s'", cfg.RestPort)
	}
	if cfg.RestPath != "/v1/read-latest-kpi" {
		t.Errorf("expected default path, got '%s'", cfg.RestPath)
	}
	if cfg.RestProtocol != "http" {
		t.Errorf("expected default protocol 'http', got '%s'", cfg.RestProtocol)
	}
	if cfg.RestAveragePath != "/v1/read-average-power" {
		t.Errorf("expected default average path, got '%s'", cfg.RestAveragePath)
	}
	if cfg.AverageMinutes != 5 {
		t.Errorf("expected default average window 5, got %d", cfg.AverageMinutes)
	}
}

func TestLoad_CustomValues(t *testing.T) {
	t.Setenv("KPI_EXPORT_PATH", "/data/kpis")
	t.Setenv("KPI_FILE_PREFIX", "solar")
	t.Setenv("KPI_KEY_PREFIX", "site")
	t.Setenv("REST_HOST", "data-accessor")
	t.Setenv("REST_PORT", "9090")
	t.Setenv("REST_PATH", "/v2/kpi")
	t.Setenv("REST_PROTOCOL", "https")

	cfg := Load()

	if cfg.ExportPath != "/data/kpis" {
		t.Errorf("expected '/data/kpis', got '%s'", cfg.ExportPath)
	}
	if cfg.FilePrefix != "solar" {
		t.Errorf("expected 'solar', got '%s'", cfg.FilePrefix)
	}
	if cfg.RestHost != "data-accessor" {
		t.Errorf("expected 'data-accessor', got '%s'", cfg.RestHost)
	}
	if cfg.RestPort != "9090" {
		t.Errorf("expected '9090', got '%s'", cfg.RestPort)
	}
	if cfg.RestPath != "/v2/kpi" {
		t.Errorf("expected '/v2/kpi', got '%s'", cfg.RestPath)
	}
	if cfg.RestProtocol != "https" {
		t.Errorf("expected 'https', got '%s'", cfg.RestProtocol)
	}
}

// The env helper functions themselves are covered in pv-logger/config.

func TestMode_DefaultsToExport(t *testing.T) {
	_ = os.Unsetenv("KPI_EXPORTER_MODE")
	if m := Mode(); m != ModeExport {
		t.Errorf("expected %q, got %q", ModeExport, m)
	}
}

func TestLoadServe_Defaults(t *testing.T) {
	t.Setenv("KPI_FILE_PREFIX", "pv")
	t.Setenv("KPI_KEY_PREFIX", "site")
	_ = os.Unsetenv("HTTP_PORT")
	_ = os.Unsetenv("KPI_EXPORT_TOKEN_FILE")

	cfg := LoadServe()

	if cfg.HTTPPort != "8080" || cfg.TokenFile != "/etc/pvlogger-export/token" || cfg.FilePrefix != "pv" || cfg.KeyPrefix != "site" {
		t.Errorf("unexpected serve defaults: %+v", cfg)
	}
	if cfg.RestPath != "/v1/read-latest-kpi" {
		t.Errorf("serve must read the data accessor like the CronJob, got %q", cfg.RestPath)
	}
}

func TestLoadRelay_DefaultsAndRequired(t *testing.T) {
	t.Setenv("KPI_EXPORT_PATH", "/export")
	t.Setenv("UPSTREAM_URL", "https://pvlogger-export.example.ts.net/v1/export/latest")
	t.Setenv("UPSTREAM_TOKEN", "t")
	_ = os.Unsetenv("TS_AUTHKEY")
	_ = os.Unsetenv("TS_HOSTNAME")
	_ = os.Unsetenv("TS_STATE_DIR")

	cfg := LoadRelay()

	if cfg.TSAuthKey != "" || cfg.TSHostname != "pvlogger-relay" || cfg.TSStateDir != "/var/lib/pvlogger-relay" || cfg.HTTPPort != "8080" {
		t.Errorf("unexpected relay defaults: %+v", cfg)
	}

	_ = os.Unsetenv("UPSTREAM_TOKEN")
	defer func() {
		if recover() == nil {
			t.Error("expected a panic without UPSTREAM_TOKEN")
		}
	}()
	LoadRelay()
}

// The receiver's key prefix has no default (ADR-0021): a deployment that
// forgets it must not start with keys the receiver does not know.
func TestLoadServe_RequiresTheKeyPrefix(t *testing.T) {
	t.Setenv("KPI_FILE_PREFIX", "pv")
	_ = os.Unsetenv("KPI_KEY_PREFIX")
	defer func() {
		if recover() == nil {
			t.Error("expected a panic without KPI_KEY_PREFIX")
		}
	}()
	LoadServe()
}

func TestLoadServe_AverageMinutes(t *testing.T) {
	t.Setenv("KPI_FILE_PREFIX", "kpi")
	t.Setenv("KPI_KEY_PREFIX", "site")
	t.Setenv("KPI_AVERAGE_MINUTES", "15")

	if got := LoadServe().AverageMinutes; got != 15 {
		t.Errorf("expected 15, got %d", got)
	}
}

func TestParseAverageMinutes(t *testing.T) {
	for raw, want := range map[string]bool{"1": true, "5": true, "60": true, "0": false, "61": false, "-5": false, "5m": false, "": false} {
		if _, ok := parseAverageMinutes(raw); ok != want {
			t.Errorf("parseAverageMinutes(%q): ok = %v, want %v", raw, ok, want)
		}
	}
}
