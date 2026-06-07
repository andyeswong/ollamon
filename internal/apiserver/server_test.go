package apiserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ollamon/internal/config"
)

// newTestServer builds a Server with no GPU collector (telemetry reported as
// unavailable) so handlers can be exercised without a driver.
func newTestServer() *Server {
	return &Server{cfg: config.AgentConfig{HostName: "test", ProbeTimeout: 200}, gpu: nil}
}

func TestHealth(t *testing.T) {
	s := newTestServer()
	rec := httptest.NewRecorder()
	s.handleHealth(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestSnapshotEmpty(t *testing.T) {
	s := newTestServer()
	rec := httptest.NewRecorder()
	s.handleSnapshot(rec, httptest.NewRequest(http.MethodGet, "/snapshot", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"host":"test"`) {
		t.Errorf("missing host: %s", body)
	}
	if !strings.Contains(body, `"gpu_error":"gpu collector unavailable"`) {
		t.Errorf("missing gpu_error: %s", body)
	}
}

func TestMetricsRenders(t *testing.T) {
	s := newTestServer()
	rec := httptest.NewRecorder()
	s.handleMetrics(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("content-type = %s", ct)
	}
	if !strings.Contains(rec.Body.String(), "# TYPE ollamon_instance_up gauge") {
		t.Errorf("missing metric header: %s", rec.Body.String())
	}
}
