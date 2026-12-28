package ctxflow

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Reassignment or taking an address anywhere in the file invalidates a
// binding, including writes from a closure. Never infer package-level values.
type locals struct {
	values   map[types.Object]ast.Expr
	modified map[types.Object]bool
}

func inspectLocals(info *types.Info, file *ast.File) locals {
	l := locals{values: make(map[types.Object]ast.Expr), modified: make(map[types.Object]bool)}
	invalidate := func(target ast.Expr) {
		if id, ok := ast.Unparen(target).(*ast.Ident); ok {
			if obj := info.Uses[id]; obj != nil {
				delete(l.values, obj)
				if variable, ok := obj.(*types.Var); ok && variable.Kind() == types.ParamVar {
					l.modified[obj] = true
				}
			}
		}
	}
	declare := func(id *ast.Ident, rhs []ast.Expr, count, index int) {
		v, ok := info.Defs[id].(*types.Var)
		if !ok || v.Name() == "_" || v.Parent() == v.Pkg().Scope() {
			return
		}
		_, callable := v.Type().Underlying().(*types.Signature)
		if !callable && !isContext(v.Type()) {
			return
		}
		switch len(rhs) {
		case 0:
			l.values[v] = nil
		case count:
			l.values[v] = rhs[index]
		}
	}
	for node := range ast.Preorder(file) {
		switch n := node.(type) {
		case *ast.ValueSpec:
			for i, id := range n.Names {
				declare(id, n.Values, len(n.Names), i)
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				if id, ok := target.(*ast.Ident); ok && info.Defs[id] != nil {
					declare(id, n.Rhs, len(n.Lhs), i)
				} else {
					invalidate(target)
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				invalidate(n.Key)
				invalidate(n.Value)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				invalidate(n.X)
			}
		}
	}
	return l
}

// A nil result denotes a zero-value declaration. Each link refers to an
// earlier local binding, since a variable's scope starts after its declaration.
func (c *checker) resolve(expr ast.Expr) ast.Expr {
	for {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		if !ok {
			return expr
		}
		value, known := c.values[c.TypesInfo.Uses[id]]
		if !known {
			return expr
		}
		expr = value
	}
}
