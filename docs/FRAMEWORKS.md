# Web frameworks

loggergo builds a `*slog.Logger`. Any HTTP middleware that takes a `*slog.Logger` works with it. The [samber/slog-*](https://github.com/samber?q=slog) packages cover the common frameworks. Set `SetAsDefault: true` and pass `slog.Default()`, or pass the logger from `Init` directly.

| Framework | Middleware package | Call |
| --- | --- | --- |
| `net/http`, gorilla/mux | `github.com/samber/slog-http` | `sloghttp.New(logger)(handler)` |
| chi | `github.com/samber/slog-chi` | `r.Use(slogchi.New(logger))` |
| echo | `github.com/samber/slog-echo` | `e.Use(slogecho.New(logger))` |
| gin | `github.com/samber/slog-gin` | `r.Use(sloggin.New(logger))` |
| fiber v2 | `github.com/samber/slog-fiber` | `app.Use(slogfiber.New(logger))` |

These versions run together in [go-hello-world](https://github.com/wasilak/go-hello-world), which serves the same routes on all five frameworks.

**fiber v2:** use `slog-fiber` v1.20.x. From v1.21 the package targets fiber v3 and panics on fiber v2.

## One request ID in every log line

Put the ID in the request context in a middleware, and list its key in `ContextKeys`:

```go
type contextKey string
const requestIDKey contextKey = "request_id"

_, logger, _ := loggergo.Init(ctx, loggergo.Config{
	Level:       slog.LevelInfo,
	ContextKeys: []interface{}{requestIDKey},
})

// in the handler: pass r.Context(), or the ID is not added
logger.InfoContext(r.Context(), "processing")
```

The key type must be string-based. Its string form is the attribute name. A `struct{}` key logs as `{}`.

See [`examples/http`](../examples/http) for a runnable version with redaction.

## Hide secrets

```go
loggergo.Config{RedactKeys: []string{"authorization", "password", "api_key"}}
```

The value of every attribute with one of these keys becomes `[REDACTED]`. Keys match without regard to case and at any depth of a group. Values added from the context are covered. The message text and error strings are not scanned, so do not put a secret in them.

Request loggers from the table above log headers only when you ask them to. If you enable header logging, list `authorization`, `cookie` and `set-cookie`.
