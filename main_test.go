package loggergo

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/wasilak/loggergo/lib"
)

// TestMain points every OTLP exporter at a loopback sink so that no test can reach a real
// collector (or fail/slow down because localhost:4318 is closed). Tests that assert on exports
// install their own collector with t.Setenv.
func TestMain(m *testing.M) {
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	os.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", sink.URL+"/v1/logs")
	os.Setenv("OTEL_EXPORTER_OTLP_LOGS_PROTOCOL", "http/protobuf")
	os.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")
	code := m.Run()
	sink.Close()
	os.Exit(code)
}

// otlpCollector starts a loopback OTLP/HTTP log collector and points the exporter at it.
// It returns the number of export requests received so far.
func otlpCollector(t *testing.T) *atomic.Int32 {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		n.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", srv.URL+"/v1/logs")
	return &n
}

// breakOtel makes otelgo reject its TLS configuration (client cert without key), which makes
// OtelMode fail deterministically without any network access.
func breakOtel(t *testing.T) {
	t.Helper()
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", "/nonexistent/cert.pem")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", "")
}

// captureStderr swaps os.Stderr for a pipe; the returned func restores it and returns the output.
func captureStderr(t *testing.T) (stop func() string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	prev := os.Stderr
	os.Stderr = w
	done := make(chan string, 1)
	go func() {
		var b bytes.Buffer
		_, _ = b.ReadFrom(r)
		done <- b.String()
	}()
	var out string
	var stopped bool
	stop = func() string {
		if !stopped {
			stopped = true
			os.Stderr = prev
			_ = w.Close()
			out = <-done
			_ = r.Close()
		}
		return out
	}
	t.Cleanup(func() { stop() })
	return stop
}

// preserveGlobals restores slog.Default, the shared level var and the library's cleanup list.
func preserveGlobals(t *testing.T) {
	t.Helper()
	prevDefault := slog.Default()
	prevLevel := logLevel.Level()
	prevActive := activeLevel.Load()
	prevCfg := lib.GetConfig()
	t.Cleanup(func() {
		_ = lib.Shutdown()
		slog.SetDefault(prevDefault)
		logLevel.Set(prevLevel)
		activeLevel.Store(prevActive)
		lib.SetConfig(prevCfg)
	})
}
