package spans

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

func direct(parent context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(parent, "work") // want "discarded the span context"
	defer span.End()
	span.SetName("operation")
	slog.InfoContext(parent, "work")
	slog.WarnContext(parent, "still working")
}

func branch(ctx context.Context, tracer trace.Tracer, logger *slog.Logger, failed bool) {
	var span trace.Span
	_, span = tracer.Start((ctx), "operation") // want "discarded the span context"
	if failed {
		logger.ErrorContext((ctx), "failed")
	}
	span.End()
}

func logAttrs(ctx context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "operation") // want "discarded the span context"
	slog.LogAttrs(ctx, slog.LevelDebug, "log")
	span.End()
}

func kept(ctx context.Context, tracer trace.Tracer) {
	child, span := tracer.Start(ctx, "operation")
	defer span.End()
	slog.InfoContext(child, "inside")
}

func timingOnly(ctx, other context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "operation")
	slog.InfoContext(other, "unrelated")
	span.End()
	slog.InfoContext(ctx, "after")
}

func shadow(ctx, other context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "operation")
	defer span.End()
	{
		ctx := other
		slog.InfoContext(ctx, "unrelated")
	}
	go func() { slog.InfoContext(ctx, "async") }()
	ctx = other
	slog.InfoContext(ctx, "reassigned")
}

func changedSpan(ctx, other context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "operation")
	_, span = tracer.Start(other, "second")
	slog.InfoContext(ctx, "parent")
	span.End()
}

type otherTracer interface {
	Start(context.Context, string) (context.Context, trace.Span)
}

func unrelated(ctx context.Context, tracer otherTracer) {
	_, span := tracer.Start(ctx, "unrelated")
	defer span.End()
	slog.InfoContext(ctx, "parent")
}

type wrongSignature interface {
	Start(context.Context, int, ...trace.SpanStartOption) (context.Context, trace.Span)
}

func similar(ctx context.Context, tracer wrongSignature) {
	_, span := tracer.Start(ctx, 3)
	defer span.End()
	slog.InfoContext(ctx, "parent")
}

func reassignedInRange(ctx context.Context, tracer trace.Tracer, spans []trace.Span) {
	_, span := tracer.Start(ctx, "operation")
	for _, span = range spans {
		slog.WarnContext(ctx, "other operation")
		span.End()
	}
}

func methodExpression(ctx context.Context, tracer trace.Tracer) {
	_, span := trace.Tracer.Start(tracer, ctx, "operation")
	defer span.End()
	slog.InfoContext(ctx, "parent")
}

func endedInClosure(ctx context.Context, tracer trace.Tracer) {
	_, span := tracer.Start(ctx, "work")
	func() { span.End() }()
	slog.InfoContext(ctx, "after")
}
