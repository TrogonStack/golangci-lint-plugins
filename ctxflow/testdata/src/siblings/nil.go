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
