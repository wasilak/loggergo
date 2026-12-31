# Output modes and formats

`Output` decides where a log line goes. `Format` decides how it looks on the console.

| `Output` | Goes to | When to use |
| --- | --- | --- |
| `OutputConsole` (default) | `OutputStream` (default `os.Stdout`) | Containers and local runs. A log shipper reads the stream. |
| `OutputOtel` | An OTLP logs exporter | The collector is the only log path. |
| `OutputFanout` | Console and OTLP | You want both: readable stdout and OTLP. |

If OTEL setup fails, `Init` prints a warning to stderr and uses the console only. It does not return an error for that.

| `Format` | Looks like | Notes |
| --- | --- | --- |
| `LogFormatJSON` (default) | One JSON object per line | Use in production. |
| `LogFormatText` | `key=value` text | With `DevMode: true`, `DevFlavor` picks a coloured style: `Tint`, `Slogor` or `Devslog`. |
| `LogFormatOtel` | OTEL log record layout | For pipelines that expect that shape. |

## Trace correlation

With `OtelTracingEnabled: true`, console output gets `trace_id` and `span_id` when the context passed to the log call holds an active span:

```go
ctx, span := tracer.Start(ctx, "work")
defer span.End()

logger.InfoContext(ctx, "inside the span") // carries trace_id and span_id
```

Set up the tracer provider with [otelgo](https://github.com/wasilak/otelgo). Use `logger.InfoContext(ctx, ...)`. The plain `logger.Info(...)` has no context and cannot carry a trace.

## Choosing a level at runtime

```go
loggergo.GetLogLevelAccessor().Set(slog.LevelDebug)
```

A common pattern is an admin endpoint that calls this. Protect such an endpoint, because debug logs can hold more data than info logs.
