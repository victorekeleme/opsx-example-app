// A small web app for trying everything opsx does: it says something, shows
// which version and pod answered, and can be made slow to start, unhealthy or
// failing, so rollouts, verification and rollbacks have something to react to.
package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

// version is set when the image is built (-ldflags "-X main.version=...").
var version = "dev"

type config struct {
	Message string
	Color   string
	Version string
	Pod     string
	// Broken makes /healthz and / answer 500: a bad release for the checks to catch.
	Broken bool
	// StartupDelay keeps /readyz answering 503 for this long after start.
	StartupDelay time.Duration
	// ErrorRate is the share (0 to 100) of requests to / that answer 500.
	ErrorRate int
}

func configFromEnv() config {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	pod, _ := os.Hostname()
	delay, _ := strconv.Atoi(get("STARTUP_DELAY_SECONDS", "0"))
	rate, _ := strconv.Atoi(get("ERROR_RATE_PERCENT", "0"))
	return config{
		Message:      get("MESSAGE", "Hello from opsx"),
		Color:        get("COLOR", "#1f6feb"),
		Version:      get("VERSION", version),
		Pod:          get("POD_NAME", pod),
		Broken:       get("BROKEN", "false") == "true",
		StartupDelay: time.Duration(delay) * time.Second,
		ErrorRate:    rate,
	}
}

type app struct {
	cfg      config
	started  time.Time
	requests atomic.Int64
	errors   atomic.Int64
}

func newApp(cfg config) *app { return &app{cfg: cfg, started: time.Now()} }

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", a.healthz)
	mux.HandleFunc("/readyz", a.readyz)
	mux.HandleFunc("/api/info", a.info)
	mux.HandleFunc("/metrics", a.metrics)
	mux.HandleFunc("/", a.page)
	return mux
}

// healthz is the liveness check: 200 unless the app is made broken.
func (a *app) healthz(w http.ResponseWriter, r *http.Request) {
	if a.cfg.Broken {
		http.Error(w, "broken", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, "ok")
}

// readyz is the readiness check: 503 until the startup delay has passed.
func (a *app) readyz(w http.ResponseWriter, r *http.Request) {
	if time.Since(a.started) < a.cfg.StartupDelay {
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	a.healthz(w, r)
}

func (a *app) info(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":%q,"color":%q,"version":%q,"pod":%q}`+"\n", a.cfg.Message, a.cfg.Color, a.cfg.Version, a.cfg.Pod)
}

// page is the page people look at: its colour and message say which release answered.
func (a *app) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a.requests.Add(1)
	if a.cfg.Broken || (a.cfg.ErrorRate > 0 && int(time.Now().UnixNano()/1000%100) < a.cfg.ErrorRate) {
		a.errors.Add(1)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html><head><meta charset="utf-8"><title>%s</title></head>
<body style="font-family:system-ui;margin:0;min-height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;background:%s;color:#fff">
<h1 style="font-size:3rem">%s</h1>
<p>version <b>%s</b> &middot; pod <b>%s</b></p>
</body></html>
`, html.EscapeString(a.cfg.Message), html.EscapeString(a.cfg.Color), html.EscapeString(a.cfg.Message), html.EscapeString(a.cfg.Version), html.EscapeString(a.cfg.Pod))
}

// metrics is Prometheus text, for a rollout's checks to read.
func (a *app) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# TYPE hello_requests_total counter\nhello_requests_total %d\n# TYPE hello_errors_total counter\nhello_errors_total %d\n", a.requests.Load(), a.errors.Load())
}

func main() {
	cfg := configFromEnv()
	addr := ":" + func() string {
		if p := os.Getenv("PORT"); p != "" {
			return p
		}
		return "8080"
	}()
	log.Printf("hello %s (%s) listening on %s", cfg.Version, cfg.Pod, addr)
	log.Fatal(http.ListenAndServe(addr, newApp(cfg).routes()))
}
