// Package ctxflow checks that a context.Context, once a program has one,
// keeps flowing down every call instead of being dropped along the way.
//
// It reports:
//
//   - a direct or saved call to F when F takes no context.Context but
//     the same package, or the same receiver, declares FContext or
//     FWithContext taking a context.Context first and otherwise the exact
//     same parameters and results, such as slog.Info next to
//     slog.InfoContext, (*sql.DB).Query next to QueryContext, or
//     http.NewRequest next to NewRequestWithContext;
//   - context.TODO, even in startup code, and nil passed to a
//     context.Context parameter;
//   - context.Background outside the first direct call in each main, init,
//     TestMain or example function. Loops and callbacks must reuse a context.
//
// The reason is that a context carries what a call is part of: its
// deadline, its cancellation, and the trace and request values an
// observability handler reads back out of it. A log record written without
// it is not attached to the span it happened under, and a query or a
// request sent without it outlives the caller that gave up on it. The
// sibling rule is inferred from the shape of an API rather than from a list
// of loggers, so any library following the FContext convention is covered
// without configuration.
//
// The optional discarded-span rule detects logs that use the parent after
// discarding the context returned by an OpenTelemetry tracer.
// Generated files are skipped.
package ctxflow

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Doc is the analyzer's one-line description, shown by go vet -help and
// golangci-lint's linter listing.
const Doc = "checks for dropped contexts, nil contexts and unnecessary context roots"

// Analyzer uses the default checks.
var Analyzer = New(Settings{})

type checker struct {
	*analysis.Pass
	rules
	locals
}

const contextPackage = "context"

// contextSuffixes are the spellings a context-taking sibling of F goes by
// in the standard library and the libraries that follow it: InfoContext,
// QueryContext and CommandContext, or NewRequestWithContext.
var contextSuffixes = []string{"Context", "WithContext"}

const (
	siblingMessage   = "%s drops the context; call %s with the caller's ctx instead"
	freshRootMessage = "context.%s starts a new context and loses the caller's deadline, cancellation and trace; pass ctx down, use t.Context() in a test, or context.WithoutCancel(ctx) for work that must outlive its caller"
)

func (r rules) run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		if r.discardedSpan {
			checkSpans(pass, file)
		}
		c := checker{Pass: pass, rules: r}
		if r.savedCalls || r.zeroContext || r.contextSources {
			c.locals = inspectLocals(pass.TypesInfo, file)
		}
		testFile := strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go")
		for _, decl := range file.Decls {
			c.inspect(decl, isRoot(pass, decl, testFile))
		}
	}
	return nil, nil
}

func (c *checker) inspect(node ast.Node, root bool) {
	var startup *ast.Ident
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt:
			if root {
				c.inspect(n, false)
				return false
			}
		case *ast.CallExpr:
			if c.background && root && startup == nil {
				startup = backgroundCall(c.Pass, n)
			}
			c.checkNilContext(n)
			c.checkSibling(n)
		case *ast.Ident:
			if n != startup {
				c.checkFreshRoot(n, root)
			}
		}
		return true
	})
}

// Only a direct call can create the startup context. Saving the function
// would let later code create more roots without a visible call here.
func backgroundCall(pass *analysis.Pass, call *ast.CallExpr) *ast.Ident {
	fun := ast.Unparen(call.Fun)
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		fun = selector.Sel
	}
	ident, ok := fun.(*ast.Ident)
	if ok && ident.Name == "Background" && isContextFunction(pass, ident) {
		return ident
	}
	return nil
}

func isRoot(pass *analysis.Pass, decl ast.Decl, testFile bool) bool {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || fn.Type.Results.NumFields() != 0 || fn.Type.TypeParams != nil {
		return false
	}
	if testFile && fn.Name.Name == "TestMain" {
		signature := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
		if signature.Params().Len() != 1 {
			return false
		}
		pointer, ok := types.Unalias(signature.Params().At(0).Type()).(*types.Pointer)
		return ok && isNamed(pointer.Elem(), "testing", "M")
	}
	if fn.Type.Params.NumFields() != 0 {
		return false
	}
	switch fn.Name.Name {
	case "init":
		return true
	case "main":
		return pass.Pkg.Name() == "main"
	}
	// Match go/doc's example naming rule, including non-ASCII suffixes.
	suffix, example := strings.CutPrefix(fn.Name.Name, "Example")
	first, _ := utf8.DecodeRuneInString(suffix)
	return testFile && example && !unicode.IsLower(first)
}

func isContextFunction(pass *analysis.Pass, ident *ast.Ident) bool {
	fn, ok := pass.TypesInfo.Uses[ident].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == contextPackage && fn.Signature().Recv() == nil
}

func (c *checker) checkFreshRoot(ident *ast.Ident, root bool) {
	enabled := c.background && ident.Name == "Background" || c.todo && ident.Name == "TODO"
	if !enabled || !isContextFunction(c.Pass, ident) {
		return
	}
	if root {
		c.Reportf(ident.Pos(), "context.%s at startup: call context.Background() once and pass the result down", ident.Name)
		return
	}
	c.Reportf(ident.Pos(), freshRootMessage+"%s", ident.Name, c.hint(ident.Pos()))
}

func (c *checker) hint(pos token.Pos) string {
	if c.contextSources {
		if source := c.contextSource(pos); source != "" {
			return " (available: " + source + ")"
		}
	}
	return ""
}

func (c *checker) checkNilContext(call *ast.CallExpr) {
	for i, arg := range call.Args {
		ident, ok := ast.Unparen(arg).(*ast.Ident)
		if ok && c.nilArgument(ident) && contextArgument(c.TypesInfo.Types[call.Fun], call, i) {
			c.Reportf(ident.Pos(), "nil context; pass the caller's context or use t.Context() in a test%s", c.hint(ident.Pos()))
		}
	}
}

func (c *checker) nilArgument(ident *ast.Ident) bool {
	if c.TypesInfo.Types[ident].IsNil() {
		return c.nilContext
	}
	if !c.zeroContext || !isContext(c.TypesInfo.TypeOf(ident)) {
		return false
	}
	value := c.resolve(ident)
	return value == nil || c.TypesInfo.Types[ast.Unparen(value)].IsNil()
}

func contextArgument(fun types.TypeAndValue, call *ast.CallExpr, index int) bool {
	// Builtins get synthetic signatures. A nil map key in delete is data.
	if fun.Type == nil || fun.IsBuiltin() {
		return false
	}
	// A conversion to a function type can look like a call with a nil argument.
	if fun.IsType() {
		return isContext(fun.Type)
	}
	// The call-site signature accounts for method expressions and instantiation.
	signature := callSignature(fun.Type)
	if signature == nil {
		return false
	}
	params := signature.Params()
	if signature.Variadic() && index >= params.Len()-1 && !call.Ellipsis.IsValid() {
		return isContext(params.At(params.Len() - 1).Type().(*types.Slice).Elem())
	}
	return index < params.Len() && isContext(params.At(index).Type())
}

// A callable type parameter such as F ~func(context.Context) has an
// interface as its underlying type. Follow only unambiguous constraints.
func callSignature(t types.Type) *types.Signature {
	switch underlying := t.Underlying().(type) {
	case *types.Signature:
		return underlying
	case *types.Interface:
		if underlying.IsMethodSet() {
			return nil
		}
		// In a well-typed call every type in the intersection is callable
		// with the same signature. Method-only embeddings add no signature.
		for embedded := range underlying.EmbeddedTypes() {
			if signature := callSignature(embedded); signature != nil {
				return signature
			}
		}
	case *types.Union:
		var common *types.Signature
		for term := range underlying.Terms() {
			signature, ok := term.Type().Underlying().(*types.Signature)
			if !ok || (common != nil && !types.Identical(common, signature)) {
				return nil
			}
			common = signature
		}
		return common
	}
	return nil
}

func (c *checker) checkSibling(call *ast.CallExpr) {
	target := call
	if c.savedCalls {
		if value := c.resolve(call.Fun); value != nil && value != call.Fun {
			target = &ast.CallExpr{Fun: value}
		}
	}
	if target == call && !c.siblingCalls {
		return
	}
	fn, ok := typeutil.Callee(c.TypesInfo, target).(*types.Func)
	if !ok || fn.Pkg() == nil || (len(c.siblingPackages) > 0 && !slices.Contains(c.siblingPackages, fn.Pkg().Path())) {
		return
	}
	sig := fn.Type().(*types.Signature)
	if takesContext(sig) {
		return
	}
	recv := receiverAt(c.Pass, target)
	if sig.Recv() != nil && recv.typ != nil {
		// Resolved through the receiver as written, a method of a generic type
		// comes back instantiated, the same as the sibling lookup returns it.
		obj, _, _ := types.LookupFieldOrMethod(recv.typ, true, fn.Pkg(), fn.Name())
		if self, ok := obj.(*types.Func); ok {
			sig = self.Type().(*types.Signature)
		}
	}
	sibling := findSibling(fn, sig, recv)
	if sibling == nil {
		return
	}
	c.Reportf(call.Lparen, siblingMessage+"%s", displayName(c.Pass, fn), sibling.Name(), c.hint(call.Lparen))
}

// findSibling returns the FContext or FWithContext that fn's package or
// receiver declares beside it, when it is fn with a context.Context
// prepended and nothing else changed. A sibling whose remaining parameters
// or results differ is a different operation that happens to share a
// prefix, such as signal.Notify and signal.NotifyContext, and is not one fn
// could be swapped for.
func findSibling(fn *types.Func, sig *types.Signature, recv receiver) *types.Func {
	for _, suffix := range contextSuffixes {
		candidate := lookup(fn, sig, recv, fn.Name()+suffix)
		if candidate == nil {
			continue
		}
		candidateSig := instantiateLike(sig, candidate.Type().(*types.Signature))
		if candidateSig != nil && isContextVariant(sig, candidateSig) {
			return candidate
		}
	}
	return nil
}

// receiver is the operand a method is called on, as the call site has it.
type receiver struct {
	typ         types.Type
	addressable bool
}

// receiverAt returns the receiver of call as written, so that a sibling is
// only suggested when it could be called on that same operand: a
// pointer-receiver LoadContext is no replacement for Load on a value that is
// not addressable, such as the result of a call.
func receiverAt(pass *analysis.Pass, call *ast.CallExpr) receiver {
	fun := ast.Unparen(call.Fun)
	switch index := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(index.X)
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return receiver{}
	}
	selection, ok := pass.TypesInfo.Selections[sel]
	if !ok {
		return receiver{}
	}
	return receiver{
		typ:         selection.Recv(),
		addressable: selection.Kind() == types.MethodVal && pass.TypesInfo.Types[sel.X].Addressable(),
	}
}

// lookup returns the function or method named name beside fn. A method is
// only accepted when it is declared on fn's own receiver type, so that a
// method promoted from an embedded field is never offered as the sibling of
// one the outer type declares itself.
func lookup(fn *types.Func, sig *types.Signature, recv receiver, name string) *types.Func {
	if sig.Recv() == nil {
		candidate, _ := fn.Pkg().Scope().Lookup(name).(*types.Func)
		return candidate
	}
	if recv.typ == nil {
		return nil
	}
	obj, _, _ := types.LookupFieldOrMethod(recv.typ, recv.addressable, fn.Pkg(), name)
	candidate, ok := obj.(*types.Func)
	if !ok || !types.Identical(receiverBase(fn), receiverBase(candidate)) {
		return nil
	}
	return candidate
}

func receiverBase(fn *types.Func) types.Type {
	t := fn.Type().(*types.Signature).Recv().Type()
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return named.Origin()
	}
	return t
}

// instantiateLike returns candidate with its type parameters replaced by
// sig's, so that a generic F and FContext compare equal when they are the
// same shape. Each declares its own type parameters, which are never
// identical to one another as they stand. It returns nil when the two do not
// declare the same number of them.
func instantiateLike(sig, candidate *types.Signature) *types.Signature {
	tparams := sig.TypeParams()
	if tparams.Len() != candidate.TypeParams().Len() {
		return nil
	}
	if tparams.Len() == 0 {
		return candidate
	}
	args := make([]types.Type, 0, tparams.Len())
	for tparam := range tparams.TypeParams() {
		args = append(args, tparam)
	}
	instance, err := types.Instantiate(nil, candidate, args, false)
	if err != nil {
		return nil
	}
	return instance.(*types.Signature)
}

func isContextVariant(sig, candidate *types.Signature) bool {
	params, candidateParams := sig.Params(), candidate.Params()
	if candidateParams.Len() != params.Len()+1 || !isContext(candidateParams.At(0).Type()) {
		return false
	}
	if sig.Variadic() != candidate.Variadic() {
		return false
	}
	for i := range params.Len() {
		if !types.Identical(params.At(i).Type(), candidateParams.At(i+1).Type()) {
			return false
		}
	}
	return types.Identical(sig.Results(), candidate.Results())
}

func takesContext(sig *types.Signature) bool {
	for param := range sig.Params().Variables() {
		if isContext(param.Type()) {
			return true
		}
	}
	return false
}

func isContext(t types.Type) bool {
	return isNamed(t, contextPackage, "Context")
}

func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// displayName spells fn the way the reader's own code would, package
// qualified for a function and receiver qualified for a method, so the
// diagnostic reads as slog.Info or (*slog.Logger).Info.
func displayName(pass *analysis.Pass, fn *types.Func) string {
	qualifier := func(p *types.Package) string {
		if p == pass.Pkg {
			return ""
		}
		return p.Name()
	}
	sig := fn.Type().(*types.Signature)
	if recv := sig.Recv(); recv != nil {
		return "(" + types.TypeString(recv.Type(), qualifier) + ")." + fn.Name()
	}
	if prefix := qualifier(fn.Pkg()); prefix != "" {
		return prefix + "." + fn.Name()
	}
	return fn.Name()
}
