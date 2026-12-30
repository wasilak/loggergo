package types

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

// captureDefaultLogger redirects slog.Default() into a buffer for the test duration.
// It mutates global state, so callers must not run in parallel.
func captureDefaultLogger(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestDevFlavorFromString(t *testing.T) {
	tests := []struct {
		in       string
		want     DevFlavor
		wantWarn bool
	}{
		{"tint", DevFlavorTint, false},
		{"slogor", DevFlavorSlogor, false},
		{"devslog", DevFlavorDevslog, false},
		{"nope", DevFlavorTint, true},
		{"", DevFlavorTint, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			buf := captureDefaultLogger(t)
			if got := DevFlavorFromString(tt.in); got != tt.want {
				t.Errorf("DevFlavorFromString(%q) = %v, want %v", tt.in, got, tt.want)
			}
			if warned := strings.Contains(buf.String(), "level=WARN"); warned != tt.wantWarn {
				t.Errorf("warning logged = %v, want %v (log: %q)", warned, tt.wantWarn, buf.String())
			}
		})
	}
}

func TestLogFormatFromString(t *testing.T) {
	tests := []struct {
		in       string
		want     LogFormat
		wantWarn bool
	}{
		{"json", LogFormatJSON, false},
		{"text", LogFormatText, false},
		{"otel", LogFormatOtel, false},
		{"plain", LogFormatText, false},
		{"PLAIN", LogFormatText, false},
		{"JSON", LogFormatJSON, false},
		{"Text", LogFormatText, false},
		{"OTEL", LogFormatOtel, false},
		{" json\n", LogFormatJSON, false},
		{"bogus", LogFormatText, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			buf := captureDefaultLogger(t)
			if got := LogFormatFromString(tt.in); got != tt.want {
				t.Errorf("LogFormatFromString(%q) = %v, want %v", tt.in, got, tt.want)
			}
			if warned := strings.Contains(buf.String(), "level=WARN"); warned != tt.wantWarn {
				t.Errorf("warning logged = %v, want %v", warned, tt.wantWarn)
			}
		})
	}
}

func TestLogLevelFromString(t *testing.T) {
	tests := []struct {
		in       string
		want     slog.Level
		wantWarn bool
	}{
		{"debug", slog.LevelDebug, false},
		{"INFO", slog.LevelInfo, false},
		{"warn", slog.LevelWarn, false},
		{"error", slog.LevelError, false},
		{"ERROR+2", slog.LevelError + 2, false},
		{"bogus", slog.LevelInfo, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			buf := captureDefaultLogger(t)
			if got := LogLevelFromString(tt.in); got != tt.want {
				t.Errorf("LogLevelFromString(%q) = %v, want %v", tt.in, got, tt.want)
			}
			if warned := strings.Contains(buf.String(), "level=WARN"); warned != tt.wantWarn {
				t.Errorf("warning logged = %v, want %v", warned, tt.wantWarn)
			}
		})
	}
}

func TestOutputTypeFromString(t *testing.T) {
	tests := []struct {
		in       string
		want     OutputType
		wantWarn bool
	}{
		{"console", OutputConsole, false},
		{"otel", OutputOtel, false},
		{"fanout", OutputFanout, false},
		{"bogus", OutputConsole, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			buf := captureDefaultLogger(t)
			if got := OutputTypeFromString(tt.in); got != tt.want {
				t.Errorf("OutputTypeFromString(%q) = %v, want %v", tt.in, got, tt.want)
			}
			if warned := strings.Contains(buf.String(), "level=WARN"); warned != tt.wantWarn {
				t.Errorf("warning logged = %v, want %v", warned, tt.wantWarn)
			}
		})
	}
}

func TestAllEnums(t *testing.T) {
	t.Parallel()
	if got := len(AllDevFlavors()); got != 3 {
		t.Errorf("AllDevFlavors() len = %d, want 3", got)
	}
	if got := len(AllLogFormats()); got != 3 {
		t.Errorf("AllLogFormats() len = %d, want 3", got)
	}
	if got := len(AllOutputTypes()); got != 3 {
		t.Errorf("AllOutputTypes() len = %d, want 3", got)
	}
	want := []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError}
	got := AllLogLevels()
	if len(got) != len(want) {
		t.Fatalf("AllLogLevels() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("AllLogLevels()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestInitError(t *testing.T) {
	t.Parallel()
	cause := errors.New("boom")
	e := &InitError{Stage: "handler_creation", Cause: cause}

	if msg := e.Error(); !strings.Contains(msg, "handler_creation") || !strings.Contains(msg, "boom") {
		t.Errorf("Error() = %q, want stage and cause", msg)
	}
	if !errors.Is(e, cause) {
		t.Error("errors.Is(InitError, cause) = false, want true")
	}
	if e.Unwrap() != cause {
		t.Errorf("Unwrap() = %v, want %v", e.Unwrap(), cause)
	}
}
