package siblings

import (
	"context"
	"log/slog"
)

type requestContext = context.Context

type worker struct{}

func (worker) run(_ string, ctx requestContext) {}

func nilContext(ctx context.Context, run func(context.Context), logger *slog.Logger) {
	slog.WarnContext(nil, "warning")     // want "nil context"
	logger.WarnContext((nil), "warning") // want "nil context"
	worker{}.run("task", nil)            // want "nil context"
	worker.run(worker{}, "task", nil)    // want "nil context"
	run(nil)                             // want "nil context"
	run(ctx)
	logger.InfoContext(ctx, "ready", "value", nil)
	many := func(...context.Context) {}
	many(ctx, nil) // want "nil context"
	many(nil...)
	func(*context.Context) {}(nil)
	func(any) {}(nil)
	delete(map[context.Context]int{}, nil)
	_ = append([]context.Context{}, nil)
	type callback func(context.Context)
	_ = callback(nil)
	run(context.Context(nil)) // want "nil context"
}

func shadowed(nil context.Context, run func(context.Context)) {
	run(nil)
}

func invoke[F ~func(context.Context)](f F) {
	f(nil) // want "nil context"
}

func accept[T any](value T) {}

func explicit() {
	accept[context.Context](nil) // want "nil context"
	accept[*context.Context](nil)
}

type reader func(context.Context)
type writer func(context.Context)

func dispatch[F reader | writer](f F) {
	f(nil) // want "nil context"
}

type named interface{ Name() string }
type handler interface{ ~func(context.Context) }

func withName[F interface {
	named
	handler
}](f F) {
	f(nil) // want "nil context"
}

func withUnion[F interface {
	reader | writer
	any
}](f F) {
	f(nil) // want "nil context"
}

func zero(ctx context.Context, log func(context.Context), init func(*context.Context)) {
	var empty requestContext
	log(empty) // want "nil context"
	copy := empty
	log(copy) // want "nil context"
	var explicit context.Context = nil
	log(explicit) // want "nil context"
	slog.InfoContext(ctx, "empty data", "key", empty)
	var changed context.Context
	changed = ctx
	log(changed)
	var escaped context.Context
	init(&escaped)
	log(escaped)
	var captured context.Context
	func() { captured = ctx }()
	log(captured)
	var item context.Context
	for _, item = range []context.Context{ctx} {
		log(item)
	}
	{
		empty := ctx
		log(empty)
	}
}
