package trace

import "context"

type Span interface {
	End()
	SetName(string)
}

type SpanStartOption interface{}

type Tracer interface {
	Start(context.Context, string, ...SpanStartOption) (context.Context, Span)
}
