package modes

import (
	"fmt"
	"log/slog"

	"github.com/wasilak/loggergo/lib"
	"github.com/wasilak/loggergo/lib/outputs"
	"github.com/wasilak/loggergo/lib/types"
	otelgoslog "github.com/wasilak/otelgo/slog"
)

// consoleMode returns a slog.Handler based on the provided defaultConfig and opts.
// It checks the defaultConfig.Format and sets up the appropriate handler based on the format.
// If defaultConfig.OtelTracingEnabled is true, it wraps the handler with otelgoslog.NewTracingHandler.
// Returns the handler and any error encountered.
func ConsoleMode(opts slog.HandlerOptions) (slog.Handler, error) {
	var handler slog.Handler
	var err error

	switch lib.GetConfig().Format {
	case types.LogFormatOtel:
		return outputs.SetupOtelFormat()
	case types.LogFormatJSON:
		handler = slog.NewJSONHandler(lib.GetConfig().OutputStream, &opts)
	case types.LogFormatText:
		handler, err = outputs.SetupPlainFormat(opts)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown log format %q. Valid options: [loggergo.Types.LogFormatJSON, loggergo.Types.LogFormatText, loggergo.Types.LogFormatOtel]", lib.GetConfig().Format)
	}

	if lib.GetConfig().OtelTracingEnabled {
		handler = otelgoslog.NewTracingHandler(handler)
	}

	return handler, nil
}
