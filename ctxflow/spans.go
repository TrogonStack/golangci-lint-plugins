package ctxflow

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

func checkSpans(pass *analysis.Pass, file *ast.File) {
	for node := range ast.Preorder(file) {
		var statements []ast.Stmt
		switch block := node.(type) {
		case *ast.BlockStmt:
			statements = block.List
		case *ast.CaseClause:
			statements = block.Body
		case *ast.CommClause:
			statements = block.Body
		}
		for i, statement := range statements {
			start, ok := statement.(*ast.AssignStmt)
			if !ok || len(start.Lhs) != 2 || len(start.Rhs) != 1 {
				continue
			}
			blank, ok := ast.Unparen(start.Lhs[0]).(*ast.Ident)
			if !ok || blank.Name != "_" {
				continue
			}
			span := spanVariable(pass.TypesInfo, start.Lhs[1])
			parent := spanParent(pass.TypesInfo, start.Rhs[0])
			if span != nil && parent != nil && logsWithParent(pass.TypesInfo, statements[i+1:], parent, span) {
				pass.Reportf(blank.Pos(), "discarded the span context but logged with its parent %s; pass the context returned by Tracer.Start to slog", parent.Name())
			}
		}
	}
}

func spanVariable(info *types.Info, expr ast.Expr) *types.Var {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	variable, _ := info.ObjectOf(id).(*types.Var)
	return variable
}

func spanParent(info *types.Info, expr ast.Expr) *types.Var {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil
	}
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Start" {
		return nil
	}
	method := info.Selections[selector]
	if method == nil || method.Kind() != types.MethodVal {
		return nil
	}
	signature := method.Obj().(*types.Func).Signature()
	if signature.Results().Len() != 2 || !isNamed(signature.Results().At(1).Type(), "go.opentelemetry.io/otel/trace", "Span") {
		return nil
	}
	trace := types.Unalias(signature.Results().At(1).Type()).(*types.Named).Obj().Pkg()
	tracer := trace.Scope().Lookup("Tracer")
	if tracer == nil {
		return nil
	}
	start, _, _ := types.LookupFieldOrMethod(tracer.Type(), false, nil, "Start")
	if start == nil || !types.Identical(signature, start.Type()) {
		return nil
	}
	return spanVariable(info, call.Args[0])
}

// A span may just measure elapsed time. Require a synchronous log in the
// same block before the span ends or either variable can change.
func logsWithParent(info *types.Info, statements []ast.Stmt, parent, span *types.Var) bool {
	tracked := func(expr ast.Expr) bool {
		v := spanVariable(info, expr)
		return v == parent || v == span
	}
	for _, statement := range statements {
		var logged, stopped bool
		ast.Inspect(statement, func(node ast.Node) bool {
			if logged || stopped {
				return false
			}
			switch n := node.(type) {
			case *ast.DeferStmt, *ast.GoStmt:
				return false
			case *ast.FuncLit:
				// A closure can end the span or replace the parent before the next log.
				for child := range ast.Preorder(n.Body) {
					if id, ok := child.(*ast.Ident); ok && tracked(id) {
						stopped = true
						break
					}
				}
				return false
			case *ast.AssignStmt:
				for _, target := range n.Lhs {
					if tracked(target) {
						stopped = true
					}
				}
			case *ast.RangeStmt:
				stopped = tracked(n.Key) || tracked(n.Value)
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					stopped = tracked(n.X)
				}
			case *ast.SelectorExpr:
				stopped = n.Sel.Name == "End" && spanVariable(info, n.X) == span
			case *ast.CallExpr:
				if len(n.Args) == 0 || spanVariable(info, n.Args[0]) != parent {
					break
				}
				fn, ok := typeutil.Callee(info, n).(*types.Func)
				if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "log/slog" {
					break
				}
				switch fn.Name() {
				case "DebugContext", "InfoContext", "WarnContext", "ErrorContext", "Log", "LogAttrs":
					logged = true
				}
			}
			return !logged && !stopped
		})
		if stopped || logged {
			return logged
		}
	}
	return false
}
