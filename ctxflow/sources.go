package ctxflow

import (
	"go/token"
	"go/types"
)

func (c *checker) contextSource(pos token.Pos) string {
	inner := c.Pkg.Scope().Innermost(pos)
	for scope := inner; scope != nil && scope.Parent() != c.Pkg.Scope(); scope = scope.Parent() {
		var source string
		for _, name := range scope.Names() {
			parameter, ok := scope.Lookup(name).(*types.Var)
			if !ok || parameter.Kind() != types.ParamVar || c.modified[parameter] {
				continue
			}
			if _, visible := inner.LookupParent(name, pos); visible != parameter {
				continue
			}
			candidate := parameterSource(parameter)
			if candidate == "" {
				continue
			}
			if source != "" {
				return ""
			}
			source = candidate
		}
		if source != "" {
			return source
		}
	}
	return ""
}

func parameterSource(parameter *types.Var) string {
	if isContext(parameter.Type()) {
		return parameter.Name()
	}
	pointer, ok := types.Unalias(parameter.Type()).(*types.Pointer)
	if !ok {
		return ""
	}
	element := pointer.Elem()
	if isNamed(element, "net/http", "Request") ||
		isNamed(element, "crypto/tls", "ClientHelloInfo") || isNamed(element, "crypto/tls", "CertificateRequestInfo") ||
		isNamed(element, "testing", "T") || isNamed(element, "testing", "B") || isNamed(element, "testing", "F") {
		return parameter.Name() + ".Context()"
	}
	return ""
}
