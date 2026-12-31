package loggergo

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/wasilak/loggergo/lib/types"
)

type ctxKey string

func initRedacting(t *testing.T, keys []string, extra types.Config) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	preserveGlobals(t)

	var buf bytes.Buffer
	cfg := extra
	cfg.OutputStream = &buf
	cfg.Output = types.OutputConsole
	cfg.Format = types.LogFormatJSON
	cfg.RedactKeys = keys

	_, logger, err := Init(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	return logger, &buf
}

func decode(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, buf.String())
	}

	return entry
}

func TestRedactKeysHidesValues(t *testing.T) {
	logger, buf := initRedacting(t, []string{"password", "Authorization"}, types.Config{})

	logger.Info("login", "user", "ada", "password", "hunter2", "authorization", "Bearer abc")

	entry := decode(t, buf)
	if entry["user"] != "ada" {
		t.Errorf("user = %v, other keys must stay", entry["user"])
	}
	for _, key := range []string{"password", "authorization"} {
		if entry[key] != "[REDACTED]" {
			t.Errorf("%s = %v, want [REDACTED] (matching ignores case)", key, entry[key])
		}
	}
	if strings.Contains(buf.String(), "hunter2") || strings.Contains(buf.String(), "Bearer abc") {
		t.Errorf("a secret reached the output: %s", buf.String())
	}
}

func TestRedactKeysReachesGroupsAndWith(t *testing.T) {
	logger, buf := initRedacting(t, []string{"token"}, types.Config{})

	logger.With("token", "from-with").
		WithGroup("req").
		Info("x", slog.Group("headers", slog.String("token", "nested")), slog.String("token", "in-group"))

	if strings.Contains(buf.String(), "from-with") || strings.Contains(buf.String(), "nested") || strings.Contains(buf.String(), "in-group") {
		t.Errorf("a secret reached the output: %s", buf.String())
	}
}

// Values added from the context go through the same filter.
func TestRedactKeysCoversContextKeys(t *testing.T) {
	logger, buf := initRedacting(t, []string{"api_key"}, types.Config{ContextKeys: []interface{}{ctxKey("api_key")}})

	ctx := context.WithValue(context.Background(), ctxKey("api_key"), "s3cret")
	logger.InfoContext(ctx, "call")

	if strings.Contains(buf.String(), "s3cret") {
		t.Errorf("a context value reached the output: %s", buf.String())
	}
}

func TestNoRedactKeysChangesNothing(t *testing.T) {
	logger, buf := initRedacting(t, nil, types.Config{})

	logger.Info("x", "password", "visible")

	if entry := decode(t, buf); entry["password"] != "visible" {
		t.Errorf("password = %v, nothing is redacted unless RedactKeys is set", entry["password"])
	}
}
