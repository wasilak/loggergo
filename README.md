# LoggerGo

![GitHub tag (with filter)](https://img.shields.io/github/v/tag/wasilak/loggergo) ![GitHub go.mod Go version (branch & subdirectory of monorepo)](https://img.shields.io/github/go-mod/go-version/wasilak/loggergo/main) [![Go Reference](https://pkg.go.dev/badge/github.com/wasilak/loggergo.svg)](https://pkg.go.dev/github.com/wasilak/loggergo) [![Maintainability](https://api.codeclimate.com/v1/badges/87dcca9e40f33cf221af/maintainability)](https://codeclimate.com/github/wasilak/loggergo/maintainability)

A lightweight, customizable logging library for Go, designed to provide flexible and production-ready logging capabilities with OpenTelemetry integration.

## Features

- 🚀 **Simple API** - Easy-to-use interface built on Go's standard `log/slog`
- 📊 **Multiple Output Modes** - Console, OpenTelemetry, or fanout to both
- 🎨 **Flexible Formats** - JSON, text, or OTEL format with dev-friendly flavors
- 🔍 **OpenTelemetry Integration** - Automatic trace ID and span ID injection
- 🧵 **Thread-Safe** - Safe for concurrent use across goroutines
- 🛡️ **Robust Error Handling** - Graceful degradation and comprehensive validation
- 📝 **Context-Aware** - Automatic extraction of values from context
- ⚡ **Dynamic Level Changes** - Adjust log levels at runtime
- ✅ **Production-Ready** - Extensively tested with property-based tests

## Architecture

```mermaid
flowchart TD
    A[User Code] --> B[Config.Validate]
    B -->|valid| C[loggergo.Init]
    B -->|invalid| D[Validation Error]
    
    C --> E[Thread-Safe Config Access]
    E --> F{Output Mode}
    
    F -->|console| G[Console Mode + Error Handling]
    F -->|otel| H[OTEL Mode + Fallback]
    F -->|fanout| I[Fanout Mode + Partial Failure Handling]
    
    G --> J[Handler Selection]
    H --> K[OTEL Bridge + Retry Logic]
    I --> L[Multi-Handler with Error Isolation]
    
    J --> M[Context Handler Wrapper]
    K --> M
    L --> M
    
    M --> N[slog.Logger]
    N --> O[Output Destinations]
    
    style B fill:#b2f2bb
    style D fill:#ffc9c9
    style E fill:#a5d8ff
    style K fill:#ffec99
```

## Installation

```bash
go get github.com/wasilak/loggergo
```

## Quick Start

```go
package main

import (
    "context"
    "log/slog"
    "github.com/wasilak/loggergo"
)

func main() {
    ctx := context.Background()
    
    // Minimal configuration
    config := loggergo.Config{
        Level: slog.LevelInfo,
    }
    
    ctx, logger, err := loggergo.Init(ctx, config)
    if err != nil {
        panic(err)
    }
    
    logger.Info("Hello, LoggerGo!")
    logger.Debug("This won't be logged (level is Info)")
    logger.Error("Something went wrong", "error", "example error")
}
```

## Common Usage Patterns

### Console Logging with JSON Format

```go
config := loggergo.Config{
    Level:  slog.LevelInfo,
    Format: loggergo.Types.LogFormatJSON,
    Output: loggergo.Types.OutputConsole,
}
ctx, logger, err := loggergo.Init(ctx, config)
```

### Development Mode with Pretty Output

```go
config := loggergo.Config{
    Level:     slog.LevelDebug,
    Format:    loggergo.Types.LogFormatText,
    Output:    loggergo.Types.OutputConsole,
    DevMode:   true,
    DevFlavor: loggergo.Types.DevFlavorTint, // or DevFlavorSlogor, DevFlavorDevslog
}
ctx, logger, err := loggergo.Init(ctx, config)
```

### OpenTelemetry Integration

```go
config := loggergo.Config{
    Level:              slog.LevelInfo,
    Output:             loggergo.Types.OutputOtel,
    OtelLoggerName:     "myapp/logger",
    OtelServiceName:    "myapp",
    OtelTracingEnabled: true,
}
ctx, logger, err := loggergo.Init(ctx, config)
// Logs will include trace_id and span_id when available
```

### Fanout Mode (Console + OTEL)

```go
config := loggergo.Config{
    Level:           slog.LevelInfo,
    Format:          loggergo.Types.LogFormatJSON,
    Output:          loggergo.Types.OutputFanout,
    OtelLoggerName:  "myapp/logger",
    OtelServiceName: "myapp",
}
ctx, logger, err := loggergo.Init(ctx, config)
// Logs go to both console and OTEL
```

### Context-Aware Logging

```go
type contextKey string
const requestIDKey contextKey = "request_id"

config := loggergo.Config{
    Level:              slog.LevelInfo,
    ContextKeys:        []interface{}{requestIDKey},
    ContextKeysDefault: "unknown",
}
ctx, logger, err := loggergo.Init(ctx, config)

// Add value to context
ctx = context.WithValue(ctx, requestIDKey, "req-123")

// This log will automatically include request_id: "req-123"
logger.InfoContext(ctx, "Processing request")
```

### Hiding Secrets

```go
config := loggergo.Config{
    Level:      slog.LevelInfo,
    RedactKeys: []string{"password", "authorization", "api_key"},
}
```

Values of these keys become `[REDACTED]`, ignoring case, at any depth of a group, and also when they come from the context. Message text and error strings are not scanned.

### Dynamic Log Level Changes

```go
ctx, logger, err := loggergo.Init(ctx, config)

// Get the level accessor
levelVar := loggergo.GetLogLevelAccessor()

// Change level at runtime (thread-safe)
levelVar.Set(slog.LevelDebug)
logger.Debug("Now this will be logged")

levelVar.Set(slog.LevelWarn)
logger.Info("This won't be logged anymore")
```

If you pass your own `*slog.LevelVar` as `Config.Level`, it is the live level: changing it applies to the logger, and `GetLogLevelAccessor()` returns the same variable. With any other `Config.Level` value, `GetLogLevelAccessor()` returns the logger's own variable.

## Configuration Reference

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Level` | `slog.Leveler` | `slog.LevelInfo` | Log level (Debug, Info, Warn, Error) |
| `Format` | `LogFormat` | `LogFormatJSON` | Output format (JSON, Text, OTEL) |
| `Output` | `OutputType` | `OutputConsole` | Output mode (Console, OTEL, Fanout) |
| `DevMode` | `bool` | `false` | Enable development mode with pretty output |
| `DevFlavor` | `DevFlavor` | `DevFlavorTint` | Dev format flavor (Tint, Slogor, Devslog) |
| `OutputStream` | `io.Writer` | `os.Stdout` | Output destination |
| `SetAsDefault` | `bool` | `false` | Register as `slog.Default()` (must be set to `true` explicitly) |
| `OtelTracingEnabled` | `bool` | `false` | Enable OTEL tracing (must be set to `true` explicitly) |
| `OtelLoggerName` | `string` | `"my/pkg/name"` | OTEL logger name (required for OTEL/Fanout) |
| `OtelServiceName` | `string` | `"my-service"` | OTEL service name (required for OTEL/Fanout) |
| `ContextKeys` | `[]interface{}` | `[]` | Keys to extract from context |
| `ContextKeysDefault` | `interface{}` | `nil` | Default value for missing context keys |
| `RedactKeys` | `[]string` | `[]` | Attribute keys whose values become `[REDACTED]` |

### Configuration Validation

`Init` merges your `Config` over the defaults and then validates the result. Unset `Level`, `Output`, `OtelLoggerName` and `OtelServiceName` are filled from the defaults, so they do not fail. Contradictory input does:

```go
config := loggergo.Config{
    Level:              slog.LevelInfo,
    ContextKeysDefault: "unknown", // Invalid: needs ContextKeys
}

ctx, logger, err := loggergo.Init(ctx, config)
if err != nil {
    // err is a *types.InitError (Stage "validation") wrapping a *types.ValidationError
    fmt.Printf("Configuration error: %v\n", err)
}
```

## Troubleshooting

### Issue: OTEL initialization fails

**Symptom:** Warning message "OTEL initialization failed, falling back to console mode"

**Solution:** LoggerGo automatically falls back to console mode when OTEL setup fails. Check:
- OTEL endpoint is reachable
- `OtelLoggerName` and `OtelServiceName` are set correctly
- OTEL environment variables are configured

### Issue: Boolean fields not merging correctly

**Symptom:** Boolean config values (DevMode, SetAsDefault) unexpectedly change to false

**Solution:** When using partial config overrides, explicitly set all boolean fields:

```go
// ❌ Wrong: DevMode will be false (Go default)
override := loggergo.Config{Level: slog.LevelDebug}

// ✅ Correct: Explicitly preserve DevMode
override := loggergo.Config{
    Level:   slog.LevelDebug,
    DevMode: true, // Explicitly set
}
```

### Issue: Context values not appearing in logs

**Symptom:** Context keys configured but values don't appear in log output

**Solution:** Ensure you're using `*Context` methods:

```go
// ❌ Wrong: Context not passed
logger.Info("message")

// ✅ Correct: Context passed
logger.InfoContext(ctx, "message")
```

### Issue: Logs not appearing

**Symptom:** No log output

**Solution:** Check log level filtering:

```go
config := loggergo.Config{
    Level: slog.LevelWarn, // Only Warn and Error will be logged
}
ctx, logger, err := loggergo.Init(ctx, config)
logger.Info("This won't appear") // Info < Warn
logger.Error("This will appear") // Error >= Warn
```

## Examples

See the [examples/](examples/) directory for complete working examples:

- [examples/simple/](examples/simple/) - Basic usage
- [examples/otel/](examples/otel/) - OpenTelemetry integration
- [examples/context/](examples/context/) - Context-aware logging
- [examples/advanced/](examples/advanced/) - Advanced configuration
- [examples/http/](examples/http/) - `net/http` service with a request ID and redaction

More: [docs/FRAMEWORKS.md](docs/FRAMEWORKS.md) (gin, echo, chi, fiber, net/http) and [docs/MODES.md](docs/MODES.md) (outputs, formats, trace correlation).

## Upgrade Notes

This library is on the v1 line. See the [changelog](CHANGELOG.md) and the [releases](https://github.com/wasilak/loggergo/releases) for the latest tag. There is no v2.

- **Deprecated helpers:** `lib.DevFlavorFromString`, `lib.LogLevelFromString` and `lib.LogFormatFromString` are deprecated. Use the `types` equivalents (or `loggergo.Types.*`).

```go
import "github.com/wasilak/loggergo/lib/types"

flavor := types.DevFlavorFromString("tint")
level := types.LogLevelFromString("info")
format := types.LogFormatFromString("json")
output := types.OutputTypeFromString("console")
```

- **Validation:** `Init` validates the merged configuration and returns a `*types.InitError`. `Level` and `Output` are not required in practice: they default to `slog.LevelInfo` and `OutputConsole`. `OtelLoggerName` and `OtelServiceName` have defaults, so validation only fails for contradictory input such as `ContextKeysDefault` without `ContextKeys`.

```go
ctx, logger, err := loggergo.Init(ctx, config)
var initErr *types.InitError
if errors.As(err, &initErr) {
    fmt.Printf("Failed at stage: %s\n", initErr.Stage)
    fmt.Printf("Cause: %v\n", initErr.Cause)
}
```

- **Validate before Init:** `config.Validate()` checks a `Config` on its own. It does not apply defaults, so a bare `Config{}` fails it (`Level` is nil and `Output` is unset).

- **Configuration access:** `loggergo.GetConfig()` returns a copy of the current configuration and is safe for concurrent use. There is no public setter: pass the configuration to `Init`.

- **OTEL fallback:** if OTEL setup fails, `Init` prints a warning to stderr and falls back to console mode.

- **Shutdown:** call `loggergo.Shutdown()` (or `loggergo.ShutdownContext(ctx)` to bound the wait) to flush and release OTEL providers.

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Run `go test ./...` and `go test -race ./...`
5. Submit a pull request

## License

See [LICENSE](LICENSE) file for details.

## Links

- [Documentation](https://pkg.go.dev/github.com/wasilak/loggergo)
- [GitHub Repository](https://github.com/wasilak/loggergo)
- [Issue Tracker](https://github.com/wasilak/loggergo/issues)
