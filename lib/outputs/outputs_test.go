package outputs

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/slogtest"

	"github.com/wasilak/loggergo/lib"
	"github.com/wasilak/loggergo/lib/types"
	otellog "go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/sdk/log"
)

// setConfig installs cfg as the global config and restores the previous one on cleanup.
// The global config is shared state, so tests using it must not be parallel.
func setConfig(t *testing.T, cfg types.Config) {
	t.Helper()
	prev := lib.GetConfig()
	lib.SetConfig(cfg)
	t.Cleanup(func() { lib.SetConfig(prev) })
}

// runOtelHelper re-executes the test binary so that SetupOtelFormat, which binds to the
// real process stdout, can be observed without touching this process's file descriptors.
// It returns the Body of every exported record plus the raw stdout.
func runOtelHelper(t *testing.T, level slog.Level) (bodies []string, raw string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOtelHelperProcess$")
	cmd.Env = append(os.Environ(), "LOGGERGO_OTEL_HELPER=1", "LOGGERGO_OTEL_LEVEL="+level.String())
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("helper process failed: %v\nstderr: %s\nstdout: %s", err, stderr.String(), stdout.String())
	}
	for line := range strings.Lines(stdout.String()) {
		var rec struct {
			Body     string
			Resource map[string]any
			Scope    struct{ Name string }
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue // go test prints PASS/ok lines around the JSON
		}
		if rec.Scope.Name != "test/logger" || rec.Resource["service.name"] != "svc-under-test" {
			t.Errorf("record has wrong scope/resource: %s", line)
		}
		bodies = append(bodies, rec.Body)
	}
	return bodies, stdout.String()
}

// TestOtelHelperProcess is the child side of runOtelHelper; it is a no-op in a normal run.
func TestOtelHelperProcess(t *testing.T) {
	if os.Getenv("LOGGERGO_OTEL_HELPER") != "1" {
		t.Skip("helper process only")
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(os.Getenv("LOGGERGO_OTEL_LEVEL"))); err != nil {
		t.Fatal(err)
	}
	lib.SetConfig(types.Config{Level: level, OtelLoggerName: "test/logger", OtelServiceName: "svc-under-test"})
	h, err := SetupOtelFormat()
	if err != nil {
		t.Fatal(err)
	}
	l := slog.New(h)
	l.Debug("m-debug")
	l.Info("m-info", "answer", 42)
	l.Warn("m-warn")
	l.Error("m-error")
}

func TestSetupPlainFormat(t *testing.T) {
	tests := []struct {
		name    string
		devMode bool
		flavor  types.DevFlavor
	}{
		{"production text", false, types.DevFlavorTint},
		{"dev tint", true, types.DevFlavorTint},
		{"dev slogor", true, types.DevFlavorSlogor},
		{"dev devslog", true, types.DevFlavorDevslog},
		{"dev zero flavor falls back to tint", true, types.DevFlavor{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			setConfig(t, types.Config{
				Level:        slog.LevelInfo,
				Format:       types.LogFormatText,
				DevMode:      tt.devMode,
				DevFlavor:    tt.flavor,
				OutputStream: &buf,
			})

			h, err := SetupPlainFormat(slog.HandlerOptions{Level: slog.LevelInfo})
			if err != nil {
				t.Fatalf("SetupPlainFormat() error = %v", err)
			}
			if h == nil {
				t.Fatal("SetupPlainFormat() returned nil handler")
			}

			if h.Enabled(t.Context(), slog.LevelDebug) {
				t.Error("debug record enabled with Info level")
			}
			logger := slog.New(h)
			logger.Debug("hidden-debug-message")
			logger.Info("visible-info-message", "k", "v")

			out := buf.String()
			if !strings.Contains(out, "visible-info-message") {
				t.Errorf("output missing info message: %q", out)
			}
			if strings.Contains(out, "hidden-debug-message") {
				t.Errorf("output contains debug message below level: %q", out)
			}
		})
	}
}

func TestSetupPlainFormat_ProductionIsSlogText(t *testing.T) {
	var buf bytes.Buffer
	setConfig(t, types.Config{Level: slog.LevelInfo, OutputStream: &buf})

	h, err := SetupPlainFormat(slog.HandlerOptions{Level: slog.LevelInfo})
	if err != nil {
		t.Fatal(err)
	}
	slog.New(h).Info("hello", "k", "v")
	out := buf.String()
	for _, want := range []string{"level=INFO", `msg=hello`, "k=v", "time="} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q missing %q", out, want)
		}
	}
}

func TestSetupPlainFormat_SlogTest(t *testing.T) {
	var buf bytes.Buffer
	setConfig(t, types.Config{Level: slog.LevelInfo, OutputStream: &buf})

	h, err := SetupPlainFormat(slog.HandlerOptions{Level: slog.LevelInfo})
	if err != nil {
		t.Fatal(err)
	}
	// Production text mode is a plain slog.TextHandler: it must satisfy the slog.Handler contract.
	// slogtest wants parsed results; key=value parsing is done by a small helper.
	slogtest.Run(t, func(t *testing.T) slog.Handler {
		buf.Reset()
		return h
	}, func(t *testing.T) map[string]any {
		return parseTextLine(t, buf.String())
	})
}

// parseTextLine parses the single slog text-handler line into a nested map (groups use dotted keys).
func parseTextLine(t *testing.T, line string) map[string]any {
	t.Helper()
	line = strings.TrimSpace(line)
	if strings.Contains(line, "\n") {
		t.Fatalf("expected one line, got %q", line)
	}
	m := map[string]any{}
	for _, f := range splitFields(line) {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			t.Fatalf("bad field %q in %q", f, line)
		}
		v = strings.Trim(v, `"`)
		parts := strings.Split(k, ".")
		cur := m
		for _, p := range parts[:len(parts)-1] {
			next, ok := cur[p].(map[string]any)
			if !ok {
				next = map[string]any{}
				cur[p] = next
			}
			cur = next
		}
		cur[parts[len(parts)-1]] = v
	}
	return m
}

// splitFields splits on spaces outside double quotes.
func splitFields(s string) []string {
	var out []string
	var cur strings.Builder
	inQ, esc := false, false
	for _, r := range s {
		switch {
		case esc:
			esc = false
			cur.WriteRune(r)
		case r == '\\' && inQ:
			esc = true
			cur.WriteRune(r)
		case r == '"':
			inQ = !inQ
			cur.WriteRune(r)
		case r == ' ' && !inQ:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func TestSetupOtelFormat_ExportsToStdout(t *testing.T) {
	bodies, raw := runOtelHelper(t, slog.LevelInfo)
	if !slices.Equal(bodies, []string{"m-info", "m-warn", "m-error"}) {
		t.Errorf("exported bodies = %v, want [m-info m-warn m-error]\nstdout:\n%s", bodies, raw)
	}
	if !strings.Contains(raw, `"answer":42`) {
		t.Errorf("attribute missing from export:\n%s", raw)
	}
}

func TestSetupOtelFormat_LevelFilter(t *testing.T) {
	all := []string{"m-debug", "m-info", "m-warn", "m-error"}
	tests := []struct {
		level slog.Level
		want  []string
	}{
		{slog.LevelDebug, all},
		{slog.LevelInfo, all[1:]},
		{slog.LevelWarn, all[2:]},
		{slog.LevelError, all[3:]},
	}
	for _, tt := range tests {
		t.Run(tt.level.String(), func(t *testing.T) {
			t.Parallel()
			bodies, raw := runOtelHelper(t, tt.level)
			if !slices.Equal(bodies, tt.want) {
				t.Errorf("exported bodies = %v, want %v\nstdout:\n%s", bodies, tt.want, raw)
			}
		})
	}
}

type recordingProcessor struct {
	emitted     int
	shutdowns   int
	flushes     int
	shutdownErr error
}

func (p *recordingProcessor) OnEmit(context.Context, *log.Record) error           { p.emitted++; return nil }
func (p *recordingProcessor) Enabled(context.Context, log.EnabledParameters) bool { return true }
func (p *recordingProcessor) Shutdown(context.Context) error                      { p.shutdowns++; return p.shutdownErr }
func (p *recordingProcessor) ForceFlush(context.Context) error                    { p.flushes++; return nil }

func TestLevelFilterProcessor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		min         slog.Level
		sev         otellog.Severity
		wantEnabled bool
	}{
		{"debug at debug", slog.LevelDebug, otellog.SeverityDebug, true},
		{"debug below info", slog.LevelInfo, otellog.SeverityDebug, false},
		{"info at info", slog.LevelInfo, otellog.SeverityInfo, true},
		{"warn above info", slog.LevelInfo, otellog.SeverityWarn, true},
		{"info below error", slog.LevelError, otellog.SeverityInfo, false},
		{"error at error", slog.LevelError, otellog.SeverityError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			inner := &recordingProcessor{}
			p := &levelFilterProcessor{minLevel: tt.min, processor: inner}

			if got := p.Enabled(t.Context(), log.EnabledParameters{Severity: tt.sev}); got != tt.wantEnabled {
				t.Errorf("Enabled() = %v, want %v", got, tt.wantEnabled)
			}

			var rec log.Record
			rec.SetSeverity(tt.sev)
			if err := p.OnEmit(t.Context(), &rec); err != nil {
				t.Fatalf("OnEmit() error = %v", err)
			}
			wantEmitted := 0
			if tt.wantEnabled {
				wantEmitted = 1
			}
			if inner.emitted != wantEmitted {
				t.Errorf("inner emitted = %d, want %d", inner.emitted, wantEmitted)
			}
		})
	}
}

func TestLevelFilterProcessor_Delegates(t *testing.T) {
	t.Parallel()
	inner := &recordingProcessor{}
	p := &levelFilterProcessor{minLevel: slog.LevelInfo, processor: inner}

	if err := p.ForceFlush(t.Context()); err != nil || inner.flushes != 1 {
		t.Errorf("ForceFlush: err=%v flushes=%d", err, inner.flushes)
	}
	if err := p.Shutdown(t.Context()); err != nil || inner.shutdowns != 1 {
		t.Errorf("Shutdown: err=%v shutdowns=%d", err, inner.shutdowns)
	}
}

// TestSetupOtelFormat_Enabled exercises SetupOtelFormat in-process without emitting records
// (the exporter is bound to the real stdout; emission is covered through runOtelHelper).
func TestSetupOtelFormat_Enabled(t *testing.T) {
	setConfig(t, types.Config{Level: slog.LevelWarn, OtelLoggerName: "l", OtelServiceName: "s"})

	h, err := SetupOtelFormat()
	if err != nil {
		t.Fatalf("SetupOtelFormat() error = %v", err)
	}
	for _, tt := range []struct {
		level slog.Level
		want  bool
	}{
		{slog.LevelDebug, false},
		{slog.LevelInfo, false},
		{slog.LevelWarn, true},
		{slog.LevelError, true},
	} {
		if got := h.Enabled(t.Context(), tt.level); got != tt.want {
			t.Errorf("Enabled(%v) = %v, want %v", tt.level, got, tt.want)
		}
	}
}
