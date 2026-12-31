// A net/http service that logs with a request ID and hides secrets.
// It starts its own test server, sends one request and exits, so it needs no port.
//
//	go run ./examples/http
package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/wasilak/loggergo"
)

type contextKey string

// requestIDKey is also the attribute name in the log.
const requestIDKey contextKey = "request_id"

// withRequestID puts the X-Request-Id header (or a fallback) into the request context.
// ContextKeys then adds it to every log call that gets that context.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = "generated-id"
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

func main() {
	ctx := context.Background()

	_, logger, err := loggergo.Init(ctx, loggergo.Config{
		Level:  slog.LevelInfo,
		Format: loggergo.Types.LogFormatJSON,
		Output: loggergo.Types.OutputConsole,
		// Use a string-based key type: its string form is the attribute name.
		ContextKeys: []interface{}{requestIDKey},
		// Values of these attributes are replaced with [REDACTED].
		RedactKeys: []string{"authorization", "session"},
	})
	if err != nil {
		slog.Error("logger init failed", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		// Pass r.Context() to the *Context methods, or the request ID is not added.
		logger.InfoContext(r.Context(), "login attempt",
			"user", "ada",
			"session", r.Header.Get("X-Session"),
			"authorization", r.Header.Get("Authorization"),
		)
		w.WriteHeader(http.StatusNoContent)
	})

	server := httptest.NewServer(withRequestID(mux))
	defer server.Close()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/login", nil)
	req.Header.Set("X-Request-Id", "req-42")
	req.Header.Set("Authorization", "Bearer abc123")
	req.Header.Set("X-Session", "sess-9f8e7d")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.Error("request failed", "error", err)
		os.Exit(1)
	}
	_ = resp.Body.Close()
}
