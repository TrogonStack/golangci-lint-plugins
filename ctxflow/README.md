# ctxflow

Checks whether Go code passes context to the operations that need it.
The analyzer reports these cases.

- a call to `F` when `F` takes no context but its package or receiver declares
  `FContext` or `FWithContext` taking a `context.Context` first and otherwise
  the same parameters and results, such as `slog.Info`, `logger.Warn`,
  `db.Query`, `exec.Command` or `http.NewRequest`. The sibling must be
  declared on the same type and callable on the same operand, so a method
  promoted from an embedded field, or a pointer-receiver sibling of a call on
  a value that is not addressable, is not suggested.
- any reference to `context.TODO`, including in program entry points.
- a literal `nil` passed to a `context.Context` parameter or converted to
  `context.Context`. The check uses the parameter type, so a nil log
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
branches. The analyzer does not count executions across a process or track
nil values through assignments.

| Situation                                   | Use                                   |
| ------------------------------------------- | ------------------------------------- |
| A test                                      | `t.Context()`                         |
| Work that needs request values after cancellation | `context.WithoutCancel(ctx)` with its own timeout |
| `main` delegating to `run()`                | Build the root in `main` and pass it to `run(ctx)` |
| A callback with no context to inherit from its owner | `//nolint:ctxflow // <specific reason>`        |

Generated files are skipped. The linter has no settings.
Enable [`nolintlint`](../README.md#suppressing-a-finding) to require a
reason for every suppression across all enabled linters.
