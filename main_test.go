package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, a *app, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	a.routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestPageSaysTheMessageAndTheVersion(t *testing.T) {
	a := newApp(config{Message: "Hi there", Color: "#123456", Version: "1.2.3", Pod: "p1"})
	rec := get(t, a, "/")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Hi there") || !strings.Contains(body, "1.2.3") || !strings.Contains(body, "#123456") {
		t.Errorf("%d %s", rec.Code, body)
	}
}

func TestMessageIsEscaped(t *testing.T) {
	rec := get(t, newApp(config{Message: "<script>x</script>"}), "/")
	if strings.Contains(rec.Body.String(), "<script>") {
		t.Errorf("not escaped: %s", rec.Body.String())
	}
}

func TestInfoIsJSON(t *testing.T) {
	rec := get(t, newApp(config{Message: "m", Color: "c", Version: "v", Pod: "p"}), "/api/info")
	if got := strings.TrimSpace(rec.Body.String()); got != `{"message":"m","color":"c","version":"v","pod":"p"}` {
		t.Errorf("info: %s", got)
	}
}

func TestBrokenFailsTheChecksAndThePage(t *testing.T) {
	a := newApp(config{Broken: true})
	for _, path := range []string{"/healthz", "/readyz", "/"} {
		if rec := get(t, a, path); rec.Code != 500 {
			t.Errorf("%s: %d, want 500", path, rec.Code)
		}
	}
}

func TestReadyOnlyAfterTheStartupDelay(t *testing.T) {
	a := newApp(config{StartupDelay: time.Hour})
	if rec := get(t, a, "/readyz"); rec.Code != 503 {
		t.Errorf("readyz during startup: %d", rec.Code)
	}
	if rec := get(t, a, "/healthz"); rec.Code != 200 {
		t.Errorf("healthz during startup: %d, want 200 (alive, not ready)", rec.Code)
	}
	a.started = time.Now().Add(-2 * time.Hour)
	if rec := get(t, a, "/readyz"); rec.Code != 200 {
		t.Errorf("readyz after startup: %d", rec.Code)
	}
}

func TestMetricsCountRequestsAndErrors(t *testing.T) {
	a := newApp(config{})
	get(t, a, "/")
	get(t, a, "/")
	a.cfg.Broken = true
	get(t, a, "/")
	body := get(t, a, "/metrics").Body.String()
	if !strings.Contains(body, "hello_requests_total 3") || !strings.Contains(body, "hello_errors_total 1") {
		t.Errorf("metrics: %s", body)
	}
}

func TestUnknownPathIs404(t *testing.T) {
	if rec := get(t, newApp(config{}), "/nope"); rec.Code != 404 {
		t.Errorf("%d", rec.Code)
	}
}
