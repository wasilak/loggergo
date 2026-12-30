package modes

import (
	"context"
	"log/slog"

	"github.com/wasilak/loggergo/lib"
	otellogs "github.com/wasilak/otelgo/logs"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
)

// otelMode returns a slog.Handler for OpenTelemetry mode based on the provided defaultConfig.
// It initializes the otellogs package and returns a handler with the otelslog.WithLoggerProvider option.
// Returns the handler and any error encountered.
func OtelMode(ctx context.Context) (slog.Handler, context.Context, error) {
	// otelgo has no service-name field: Attributes is the only way to set the resource's
	// service.name. Note that a non-empty Attributes replaces otelgo's default attributes.
	otelGoLogsConfig := otellogs.OtelGoLogsConfig{
		Attributes: []attribute.KeyValue{
			attribute.String("service.name", lib.GetConfig().OtelServiceName),
		},
	}

	ctx, provider, err := otellogs.Init(ctx, otelGoLogsConfig)
	if err != nil {
		return nil, ctx, err
	}

	// Register cleanup for OTEL provider
	// The provider has a Shutdown method that needs to be called
	// to flush any pending logs and release resources
	lib.RegisterCleanupContext(func(ctx context.Context) error {
		if provider != nil {
			return provider.Shutdown(ctx)
		}
		return nil
	})

	return otelslog.NewHandler(lib.GetConfig().OtelLoggerName, otelslog.WithLoggerProvider(provider)), ctx, nil
}
