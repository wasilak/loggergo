package modes

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/wasilak/loggergo/lib"
	"github.com/wasilak/loggergo/lib/types"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// setConfig installs cfg as the global config and restores the previous one on cleanup.
// The global config is shared state, so tests using it must not be parallel.
func setConfig(t *testing.T, cfg types.Config) {
	t.Helper()
	prev := lib.GetConfig()
	lib.SetConfig(cfg)
	t.Cleanup(func() { lib.SetConfig(prev) })
}

func TestConsoleMode_JSON(t *testing.T) {
	var buf bytes.Buffer
	setConfig(t, types.Config{Level: slog.LevelInfo, Format: types.LogFormatJSON, OutputStream: &buf})

	h, err := ConsoleMode(slog.HandlerOptions{Level: slog.LevelInfo})
	if err != nil {
		t.Fatalf("ConsoleMode() error = %v", err)
	}
	slog.New(h).Info("hello", "k", "v")

	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not JSON: %v: %q", err, buf.String())
	}
	if got["msg"] != "hello" || got["k"] != "v" || got["level"] != "INFO" {
		t.Errorf("unexpected record: %v", got)
	}
}

func TestConsoleMode_Text(t *testing.T) {
	for _, devMode := range []bool{false, true} {
		t.Run(map[bool]string{false: "production", true: "dev"}[devMode], func(t *testing.T) {
			var buf bytes.Buffer
			setConfig(t, types.Config{
				Level: slog.LevelInfo, Format: types.LogFormatText, OutputStream: &buf,
				DevMode: devMode, DevFlavor: types.DevFlavorTint,
			})
			h, err := ConsoleMode(slog.HandlerOptions{Level: slog.LevelInfo})
			if err != nil {
				t.Fatal(err)
			}
			slog.New(h).Info("plain-text-msg")
			if !strings.Contains(buf.String(), "plain-text-msg") {
				t.Errorf("output = %q, want message", buf.String())
			}
		})
	}
}

func TestConsoleMode_OtelFormat(t *testing.T) {
	setConfig(t, types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatOtel,
		OtelLoggerName: "l", OtelServiceName: "s",
	})
	h, err := ConsoleMode(slog.HandlerOptions{})
	if err != nil {
		t.Fatalf("ConsoleMode() error = %v", err)
	}
	if h == nil {
		t.Fatal("handler is nil")
	}
	// Level filter of the otel stdout pipeline is derived from Config.Level.
	if h.Enabled(t.Context(), slog.LevelDebug) {
		t.Error("debug enabled with Info level")
	}
	if !h.Enabled(t.Context(), slog.LevelInfo) {
		t.Error("info not enabled with Info level")
	}
}

func TestConsoleMode_TracingHandler(t *testing.T) {
	tests := []struct {
		name    string
		tracing bool
		wantID  bool
	}{
		{"tracing enabled injects ids", true, true},
		{"tracing disabled leaves record alone", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			setConfig(t, types.Config{
				Level: slog.LevelInfo, Format: types.LogFormatJSON, OutputStream: &buf,
				OtelTracingEnabled: tt.tracing,
			})
			h, err := ConsoleMode(slog.HandlerOptions{Level: slog.LevelInfo})
			if err != nil {
				t.Fatal(err)
			}
			// The tracing handler only decorates records that belong to a recording span.
			tp := sdktrace.NewTracerProvider()
			t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })
			ctx, span := tp.Tracer("modes/test").Start(t.Context(), "op")
			defer span.End()
			slog.New(h).InfoContext(ctx, "traced")

			has := strings.Contains(buf.String(), span.SpanContext().TraceID().String())
			if has != tt.wantID {
				t.Errorf("trace id present = %v, want %v; output: %s", has, tt.wantID, buf.String())
			}
		})
	}
}

func TestConsoleMode_LevelFiltering(t *testing.T) {
	for _, format := range []types.LogFormat{types.LogFormatJSON, types.LogFormatText} {
		for _, level := range types.AllLogLevels() {
			t.Run(format.String()+"/"+level.String(), func(t *testing.T) {
				var buf bytes.Buffer
				setConfig(t, types.Config{Level: level, Format: format, OutputStream: &buf})
				h, err := ConsoleMode(slog.HandlerOptions{Level: level})
				if err != nil {
					t.Fatal(err)
				}
				l := slog.New(h)
				for _, lv := range types.AllLogLevels() {
					l.Log(t.Context(), lv, "msg-"+lv.String())
				}
				for _, lv := range types.AllLogLevels() {
					want := lv >= level
					if got := strings.Contains(buf.String(), "msg-"+lv.String()); got != want {
						t.Errorf("level %v logged = %v, want %v", lv, got, want)
					}
				}
			})
		}
	}
}

// otlpCollector is a loopback HTTP server that counts OTLP log exports.
func otlpCollector(t *testing.T) (url string, requests *atomic.Int32, paths chan string, bodies chan []byte) {
	t.Helper()
	requests = new(atomic.Int32)
	paths = make(chan string, 16)
	bodies = make(chan []byte, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if b, err := io.ReadAll(r.Body); err == nil {
			select {
			case bodies <- b:
			default:
			}
		}
		select {
		case paths <- r.URL.Path:
		default:
		}
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, requests, paths, bodies
}

func TestOtelMode_ExportsViaOTLPHTTP(t *testing.T) {
	url, requests, paths, bodies := otlpCollector(t)
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", url+"/v1/logs")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_PROTOCOL", "http/protobuf")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")
	// The env value differs from the config value: Config.OtelServiceName must win.
	t.Setenv("OTEL_SERVICE_NAME", "from-env")
	setConfig(t, types.Config{OtelLoggerName: "modes/test", OtelServiceName: "from-config"})
	t.Cleanup(func() { _ = lib.Shutdown() })

	h, ctx, err := OtelMode(t.Context())
	if err != nil {
		t.Fatalf("OtelMode() error = %v", err)
	}
	if h == nil || ctx == nil {
		t.Fatalf("OtelMode() returned nil handler or context: %v %v", h, ctx)
	}

	slog.New(h).InfoContext(ctx, "exported-record", "k", "v")

	// Shutdown runs the registered cleanup, which flushes the batch processor.
	if err := lib.Shutdown(); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if got := requests.Load(); got == 0 {
		t.Fatal("collector received no export request")
	}
	if p := <-paths; p != "/v1/logs" {
		t.Errorf("export path = %q, want /v1/logs", p)
	}
	// The OTLP/HTTP payload is protobuf; the resource attribute value is plain bytes in it.
	body := <-bodies
	if !bytes.Contains(body, []byte("service.name")) || !bytes.Contains(body, []byte("from-config")) {
		t.Errorf("payload has no service.name=from-config resource attribute")
	}
	if bytes.Contains(body, []byte("from-env")) {
		t.Errorf("payload carries service name from env, Config.OtelServiceName was ignored")
	}
}

func TestOtelMode_InvalidTLSConfig(t *testing.T) {
	// A client certificate without a key is rejected by otelgo before any exporter is built.
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", "/does/not/matter.pem")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", "")
	setConfig(t, types.Config{OtelLoggerName: "modes/test", OtelServiceName: "modes-test"})

	h, _, err := OtelMode(t.Context())
	if err == nil {
		t.Fatal("OtelMode() error = nil, want TLS validation error")
	}
	if h != nil {
		t.Errorf("handler = %v, want nil on error", h)
	}
}

func TestConsoleMode_UnknownFormat(t *testing.T) {
	for _, tracing := range []bool{false, true} {
		t.Run(map[bool]string{false: "no tracing", true: "tracing"}[tracing], func(t *testing.T) {
			var buf bytes.Buffer
			// The zero LogFormat is not one of json, text or otel.
			setConfig(t, types.Config{Level: slog.LevelInfo, OutputStream: &buf, OtelTracingEnabled: tracing})

			h, err := ConsoleMode(slog.HandlerOptions{Level: slog.LevelInfo})
			if err == nil {
				t.Fatal("ConsoleMode() error = nil, want error for unknown format")
			}
			if h != nil {
				t.Errorf("handler = %v, want nil on error", h)
			}
			if !strings.Contains(err.Error(), "format") {
				t.Errorf("error = %q, want it to mention the format", err)
			}
		})
	}
}
