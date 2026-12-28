package spansoff

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

func log(ctx context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "work")
	defer span.End()
	slog.WarnContext(ctx, "parent")
}
