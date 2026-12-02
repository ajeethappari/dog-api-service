package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"go.opentelemetry.io/otel/trace"
)

func New(level, environment string) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(level) {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l, AddSource: strings.EqualFold(environment, "development")}))
}

type nameKey struct{}

// WithName stores the dog name for request logs.
func WithName(ctx context.Context, name string) context.Context {
	if name = strings.TrimSpace(name); name == "" {
		return ctx
	}
	return context.WithValue(ctx, nameKey{}, name)
}

// GetLogger adds the caller fields and any trace ID and dog name in ctx.
func GetLogger(ctx context.Context, layer, method string) *slog.Logger {
	log := slog.Default().With("layer", layer, "method", method)
	span := trace.SpanContextFromContext(ctx)
	if span.IsValid() {
		log = log.With("trace_id", span.TraceID().String())
	}
	if name, ok := ctx.Value(nameKey{}).(string); ok {
		log = log.With("name", name)
	}
	return log
}
