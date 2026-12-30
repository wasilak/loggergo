package loggergo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/wasilak/loggergo/lib"
	"github.com/wasilak/loggergo/lib/types"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestInit_ConsoleFormatLevelMatrix(t *testing.T) {
	type format struct {
		name   string
		format types.LogFormat
		dev    bool
		flavor types.DevFlavor
	}
	formats := []format{
		{"json", types.LogFormatJSON, false, types.DevFlavorTint},
		{"text", types.LogFormatText, false, types.DevFlavorTint},
		{"text-dev-tint", types.LogFormatText, true, types.DevFlavorTint},
		{"text-dev-slogor", types.LogFormatText, true, types.DevFlavorSlogor},
		{"text-dev-devslog", types.LogFormatText, true, types.DevFlavorDevslog},
	}
	for _, f := range formats {
		for _, level := range types.AllLogLevels() {
			t.Run(f.name+"/"+level.String(), func(t *testing.T) {
				preserveGlobals(t)
				var buf bytes.Buffer
				_, logger, err := Init(t.Context(), types.Config{
					Level: level, Format: f.format, DevMode: f.dev, DevFlavor: f.flavor,
					Output: types.OutputConsole, OutputStream: &buf,
				})
				if err != nil {
					t.Fatalf("Init() error = %v", err)
				}
				for _, lv := range types.AllLogLevels() {
					logger.Log(t.Context(), lv, "marker-"+lv.String())
				}
				out := buf.String()
				for _, lv := range types.AllLogLevels() {
					if got, want := strings.Contains(out, "marker-"+lv.String()), lv >= level; got != want {
						t.Errorf("level %v emitted = %v, want %v\noutput:\n%s", lv, got, want, out)
					}
				}
			})
		}
	}
}

func TestInit_SetAsDefaultFlag(t *testing.T) {
	for _, setDefault := range []bool{true, false} {
		t.Run(map[bool]string{true: "set", false: "not set"}[setDefault], func(t *testing.T) {
			preserveGlobals(t)
			before := slog.Default()
			var buf bytes.Buffer
			_, logger, err := Init(t.Context(), types.Config{
				Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputConsole,
				OutputStream: &buf, SetAsDefault: setDefault,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := slog.Default() != before; got != setDefault {
				t.Errorf("slog.Default replaced = %v, want %v", got, setDefault)
			}
			if setDefault && slog.Default() != logger {
				t.Error("slog.Default() is not the returned logger")
			}
		})
	}
}

func TestInit_DynamicLevelChange(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelError, Format: types.LogFormatJSON, Output: types.OutputConsole, OutputStream: &buf,
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("before")
	GetLogLevelAccessor().Set(slog.LevelDebug)
	logger.Debug("after")

	out := buf.String()
	if strings.Contains(out, "before") || !strings.Contains(out, "after") {
		t.Errorf("dynamic level change not honoured:\n%s", out)
	}
}

func TestInit_ContextKeysEndToEnd(t *testing.T) {
	type ctxKey string
	preserveGlobals(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputConsole, OutputStream: &buf,
		ContextKeys: []any{ctxKey("request_id"), ctxKey("user")}, ContextKeysDefault: "unknown",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	ctx = context.WithValue(ctx, ctxKey("request_id"), "r-1")
	logger.InfoContext(ctx, "with context")

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("output not JSON: %v: %s", err, buf.String())
	}
	if rec["request_id"] != "r-1" {
		t.Errorf("request_id = %v, want r-1", rec["request_id"])
	}
	if rec["user"] != "unknown" {
		t.Errorf("user = %v, want default \"unknown\"", rec["user"])
	}
}

func TestInit_TraceIDInjectedFromRecordingSpan(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputConsole, OutputStream: &buf,
		OtelTracingEnabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	tp := sdktrace.NewTracerProvider()
	t.Cleanup(func() { _ = tp.Shutdown(t.Context()) })
	ctx, span := tp.Tracer("t").Start(t.Context(), "op")
	defer span.End()

	logger.InfoContext(ctx, "inside span")

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("output not JSON: %v: %s", err, buf.String())
	}
	if rec["TraceId"] != span.SpanContext().TraceID().String() {
		t.Errorf("TraceId = %v, want %s", rec["TraceId"], span.SpanContext().TraceID())
	}
	if rec["SpanId"] != span.SpanContext().SpanID().String() {
		t.Errorf("SpanId = %v, want %s", rec["SpanId"], span.SpanContext().SpanID())
	}
}

func TestInit_OtelOutputExportsToCollector(t *testing.T) {
	preserveGlobals(t)
	requests := otlpCollector(t)
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Output: types.OutputOtel,
		OtelLoggerName: "t/logger", OtelServiceName: "t-service",
	})
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	logger.Info("to-collector")
	if err := Shutdown(); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if requests.Load() == 0 {
		t.Error("collector received no OTLP export")
	}
}

func TestInit_FanoutWritesConsoleAndExports(t *testing.T) {
	preserveGlobals(t)
	requests := otlpCollector(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputFanout, OutputStream: &buf,
		OtelLoggerName: "t/logger", OtelServiceName: "t-service",
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("fanned-out")
	if err := Shutdown(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "fanned-out") {
		t.Errorf("console output missing record: %q", buf.String())
	}
	if requests.Load() == 0 {
		t.Error("collector received no OTLP export")
	}
}

func TestInit_OtelFailureFallsBackToConsole(t *testing.T) {
	preserveGlobals(t)
	breakOtel(t)
	stop := captureStderr(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputOtel, OutputStream: &buf,
		OtelLoggerName: "t/logger", OtelServiceName: "t-service",
	})
	stderr := stop()
	if err != nil {
		t.Fatalf("Init() error = %v, want graceful fallback", err)
	}
	if !strings.Contains(stderr, "WARNING: OTEL initialization failed") || !strings.Contains(stderr, "falling back to console mode") {
		t.Errorf("stderr missing fallback warning: %q", stderr)
	}
	logger.Info("fallback-record")
	if !strings.Contains(buf.String(), "fallback-record") {
		t.Errorf("console fallback did not receive record: %q", buf.String())
	}
}

func TestInit_FanoutOtelFailureUsesConsoleOnly(t *testing.T) {
	preserveGlobals(t)
	breakOtel(t)
	stop := captureStderr(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputFanout, OutputStream: &buf,
		OtelLoggerName: "t/logger", OtelServiceName: "t-service",
	})
	stderr := stop()
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	if !strings.Contains(stderr, "OTEL initialization failed in fanout mode") {
		t.Errorf("stderr missing fanout warning: %q", stderr)
	}
	logger.Info("console-only")
	if !strings.Contains(buf.String(), "console-only") {
		t.Errorf("console output missing record: %q", buf.String())
	}
}

func TestInit_ReturnsInitErrorOnInvalidConfig(t *testing.T) {
	preserveGlobals(t)
	// ContextKeysDefault without ContextKeys fails validation.
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Output: types.OutputConsole, OutputStream: io.Discard,
		ContextKeysDefault: "x",
	})
	if err == nil {
		t.Fatal("Init() error = nil, want validation error")
	}
	if logger != nil {
		t.Errorf("logger = %v, want nil on error", logger)
	}
	var initErr *types.InitError
	if !errors.As(err, &initErr) || initErr.Stage != "validation" {
		t.Errorf("error = %#v, want *InitError at stage validation", err)
	}
}

// TestInit_OtelFormatOutputStream covers Format=otel, which must honour Config.OutputStream.
func TestInit_OtelFormatOutputStream(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatOtel, Output: types.OutputConsole, OutputStream: &buf,
		OtelLoggerName: "fmt/logger", OtelServiceName: "fmt-service",
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("otel-format-debug")
	logger.Info("otel-format-info")

	var bodies []string
	for line := range strings.Lines(buf.String()) {
		var rec struct {
			Body     string
			Resource map[string]any
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("line is not JSON: %v: %q", err, line)
		}
		if rec.Resource["service.name"] != "fmt-service" {
			t.Errorf("service.name = %v, want fmt-service", rec.Resource["service.name"])
		}
		bodies = append(bodies, rec.Body)
	}
	if !slices.Equal(bodies, []string{"otel-format-info"}) {
		t.Errorf("exported bodies = %v, want [otel-format-info]\noutput:\n%s", bodies, buf.String())
	}
}

func TestShutdown_RunsCleanupsLIFOAndJoinsErrors(t *testing.T) {
	preserveGlobals(t)
	_ = lib.Shutdown()
	var order []int
	lib.RegisterCleanup(func() error { order = append(order, 1); return nil })
	lib.RegisterCleanup(func() error { order = append(order, 2); return errors.New("second failed") })
	lib.RegisterCleanup(func() error { order = append(order, 3); return nil })

	err := Shutdown()
	if err == nil || !strings.Contains(err.Error(), "second failed") {
		t.Errorf("Shutdown() error = %v, want it to mention the failing cleanup", err)
	}
	if want := []int{3, 2, 1}; !slices.Equal(order, want) {
		t.Errorf("cleanup order = %v, want %v", order, want)
	}
	if err := Shutdown(); err != nil {
		t.Errorf("second Shutdown() error = %v, want nil (cleanups cleared)", err)
	}
}

func TestContextHandler_SlogTest(t *testing.T) {
	var buf bytes.Buffer
	slogtest.Run(t, func(t *testing.T) slog.Handler {
		buf.Reset()
		return NewCustomContextAttributeHandler(slog.NewJSONHandler(&buf, nil), nil, nil)
	}, func(t *testing.T) map[string]any {
		var m map[string]any
		if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
			t.Fatalf("output not JSON: %v: %q", err, buf.String())
		}
		return m
	})
}

func TestContextHandler_WithAttrsAndWithGroup(t *testing.T) {
	var buf bytes.Buffer
	base := NewCustomContextAttributeHandler(slog.NewJSONHandler(&buf, nil), []any{"k"}, "dflt")

	withAttrs := base.WithAttrs([]slog.Attr{slog.String("static", "yes")})
	if _, ok := withAttrs.(*CustomContextAttributeHandler); !ok {
		t.Fatalf("WithAttrs returned %T, want *CustomContextAttributeHandler", withAttrs)
	}
	slog.New(withAttrs).Info("a")

	buf.Reset()
	grouped := base.WithGroup("g")
	if _, ok := grouped.(*CustomContextAttributeHandler); !ok {
		t.Fatalf("WithGroup returned %T, want *CustomContextAttributeHandler", grouped)
	}
	slog.New(grouped).Info("b", "x", 1)

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	g, ok := rec["g"].(map[string]any)
	if !ok || g["x"] != float64(1) {
		t.Errorf("group not applied: %v", rec)
	}
	// The default for missing context keys is added to the record, so it lands inside the group.
	if g["k"] != "dflt" {
		t.Errorf("context default not propagated through WithGroup: %v", rec)
	}
}

type panicHandler struct{ slog.Handler }

func (panicHandler) Handle(context.Context, slog.Record) error { panic("boom") }

func TestContextHandler_HandleRecoversPanic(t *testing.T) {
	stop := captureStderr(t)
	h := NewCustomContextAttributeHandler(panicHandler{slog.NewJSONHandler(io.Discard, nil)}, nil, nil)

	err := h.Handle(t.Context(), slog.Record{})
	stderr := stop()

	if err == nil || !strings.Contains(err.Error(), "panic in Handle") {
		t.Errorf("Handle() error = %v, want recovered panic error", err)
	}
	if !strings.Contains(stderr, "PANIC recovered in Handle()") {
		t.Errorf("stderr = %q, want panic notice", stderr)
	}
}

func TestTypesFacade(t *testing.T) {
	t.Parallel()
	if Types.LogFormatJSON != types.LogFormatJSON || Types.OutputFanout != types.OutputFanout || Types.DevFlavorSlogor != types.DevFlavorSlogor {
		t.Error("Types facade does not mirror lib/types constants")
	}
	if got := Types.LogLevelFromString("warn"); got != slog.LevelWarn {
		t.Errorf("Types.LogLevelFromString(warn) = %v", got)
	}
	if got := len(Types.AllOutputTypes()); got != 3 {
		t.Errorf("AllOutputTypes len = %d, want 3", got)
	}
}

func TestInit_AdditionalAttrs(t *testing.T) {
	tests := []struct {
		name   string
		format types.LogFormat
		output types.OutputType
	}{
		{"json", types.LogFormatJSON, types.OutputConsole},
		{"text", types.LogFormatText, types.OutputConsole},
		{"otel format", types.LogFormatOtel, types.OutputConsole},
		{"fanout json", types.LogFormatJSON, types.OutputFanout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			preserveGlobals(t)
			var buf bytes.Buffer
			_, logger, err := Init(t.Context(), types.Config{
				Level: slog.LevelInfo, Format: tt.format, Output: tt.output, OutputStream: &buf,
				OtelLoggerName: "attrs/logger", OtelServiceName: "attrs-service",
			}, "extra_key", "extra_value", slog.Int("extra_int", 7))
			if err != nil {
				t.Fatalf("Init() error = %v", err)
			}
			logger.Info("attrs-message")
			out := buf.String()
			for _, want := range []string{"extra_key", "extra_value", "extra_int"} {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestInit_NoAdditionalAttrs(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Format: types.LogFormatJSON, Output: types.OutputConsole, OutputStream: &buf,
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("plain")
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("output not JSON: %v: %q", err, buf.String())
	}
	if len(rec) != 3 { // time, level, msg only
		t.Errorf("unexpected record fields: %v", rec)
	}
}

// hangingCollector accepts OTLP exports and never answers, like a dead collector.
func hangingCollector(t *testing.T) {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); srv.Close() })
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", srv.URL+"/v1/logs")
}

func TestShutdownContext_HonorsDeadline(t *testing.T) {
	preserveGlobals(t)
	hangingCollector(t)
	_, logger, err := Init(t.Context(), types.Config{
		Level: slog.LevelInfo, Output: types.OutputOtel,
		OtelLoggerName: "t/logger", OtelServiceName: "t-service",
	})
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	logger.Info("never-delivered")

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = ShutdownContext(ctx)
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("ShutdownContext blocked %v, want it to return near the 300ms deadline", elapsed)
	}
	if err == nil {
		t.Error("ShutdownContext() error = nil, want the deadline error from the dead collector")
	}
}
