# ctxflow

Checks whether Go code passes context to the operations that need it.
The analyzer reports these cases.

- a direct or saved call to `F` when `F` takes no context but its package or receiver declares
  `FContext` or `FWithContext` taking a `context.Context` first and otherwise
  the same parameters and results, such as `slog.Info`, `logger.Warn`,
  `db.Query`, `exec.Command` or `http.NewRequest`. The sibling must be
  declared on the same type and callable on the same operand, so a method
  promoted from an embedded field, or a pointer-receiver sibling of a call on
  a value that is not addressable, is not suggested.
- any reference to `context.TODO`, including in program entry points.
- a literal `nil` or a known nil local passed to a `context.Context` parameter
  or converted to `context.Context`. This includes generic callbacks whose
  constraints combine a function signature with other interfaces. A nil log
  attribute or an unrelated function argument is fine.
- any reference to `context.Background` except one direct call per entry
  point. Each `main` in package `main`, `init`, `TestMain(*testing.M)` and
  Go example can create its own root. A loop, a function literal or a saved
  reference to the function cannot use that allowance.

A log record written without the context is not attached to the trace it
happened under, and a query or request sent without it outlives the caller
that gave up on it. The sibling rule follows the shape of an API instead of a
list of loggers, so any library using the `FContext` convention is covered.

```go
func (s *Service) Charge(ctx context.Context, id OrderID) error {
	slog.Info("charging")             // reported
	slog.InfoContext(ctx, "charging") // ok

	go s.audit(context.Background(), id)       // reported
	go s.audit(context.WithoutCancel(ctx), id) // ok

	_, err := s.db.Exec(chargeQuery, id)            // reported
	_, err = s.db.ExecContext(ctx, chargeQuery, id) // ok
	return err
}
```

## Choosing a context

Create the root at the entry point and pass it to the code that owns the
work. A callback can capture its owner's context when the owner also controls
the callback's lifetime.

```go
func main() {
	ctx := context.Background()
	run(ctx)
}
```

The limit applies to call sites in each entry point, including separate
branches. The analyzer does not count executions across a process.

When one source is clear, the diagnostic names a parameter in scope.
It can suggest a context directly or the `Context()` method on an HTTP
request, a TLS client hello or certificate request, or a test, benchmark or
fuzz parameter. Check the lifetime before using a captured parameter.

| Situation                                   | Use                                   |
| ------------------------------------------- | ------------------------------------- |
| A test                                      | `t.Context()`                         |
| Work that needs request values after cancellation | `context.WithoutCancel(ctx)` with its own timeout |
| `main` delegating to `run()`                | Build the root in `main` and pass it to `run(ctx)` |
| A callback with no context to inherit from its owner | `//nolint:ctxflow // <specific reason>`        |

## Settings

All settings are optional. Generated files are skipped. To check only the
`log/slog` package for context-aware alternatives and enable the span check,
merge this block into your golangci-lint configuration.

```yaml
linters:
  settings:
    custom:
      ctxflow:
        type: module
        settings:
          sibling-packages: [log/slog]
          discarded-span: true
```

| Setting | Default | Effect |
| --- | --- | --- |
| `sibling-calls` | `true` | Check direct calls for context-aware alternatives. |
| `saved-calls` | `true` | Check calls through locally saved functions and methods. |
| `sibling-packages` | `[]` | Limit both call checks to exact declaring package paths. An empty list includes all packages. |
| `nil-context` | `true` | Check literal nil arguments and conversions. |
| `zero-context` | `true` | Check local contexts known to be nil. |
| `background` | `true` | Check uses of `context.Background`. |
| `todo` | `true` | Check references to `context.TODO`. |
| `context-sources` | `true` | Add source suggestions to diagnostics. |
| `discarded-span` | `false` | Check for logs that use the parent after a call discards the OpenTelemetry span context. |

The saved-call and zero-context checks follow local declarations and copies.
They skip package variables, fields, reassigned variables and variables whose
address is taken. A saved function is reported only when called.

```go
warn := logger.Warn
warn("slow") // reported

var empty context.Context
logger.WarnContext(empty, "slow") // reported
```

## OpenTelemetry span contexts

A log can have the correct trace ID and still point to the parent span.
Keep the child context returned by `Tracer.Start` for work inside that span.

```go
child, span := tracer.Start(ctx, "charge")
defer span.End()
logger.InfoContext(child, "charging")
```

With `discarded-span` enabled, `_, span := tracer.Start(ctx, "charge")`
is reported when a later synchronous `slog` call in that block uses `ctx`
before an observed `span.End()`. A deferred end keeps the span in scope.
A timing span with no such log is allowed. The check compares variable
identities and skips aliases, asynchronous logs and calls inside closures.
