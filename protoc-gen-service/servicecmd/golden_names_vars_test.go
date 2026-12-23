// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
)

// function attributes the getters and fields a function selects on a
// variable, without a type checker, by this heuristic: a variable name is
// attributed to a message type of the request when each place in the function
// that declares it (a parameter, a receiver, a result, var x T, x := &T{},
// x := T{}, x := new(T), x := y.(*T)) gives it that one type. A name that is
// also declared any other way (x := f(), a range variable, a type switch, a
// second type) is left alone, as is a selector on anything but a plain name
// (a.GetB().GetC()). The selectors left alone are only counted.
func (ck *checker) function(fn *ast.FuncDecl) {
	vars, unknown := map[string]gonames.Ident{}, map[string]bool{}
	note := func(name string, typ ast.Expr) {
		id, ok := ck.qualified(typ)
		if !ok {
			unknown[name] = true
			return
		}
		if was, seen := vars[name]; seen && was != id {
			unknown[name] = true
		}
		vars[name] = id
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.Field:
			for _, name := range e.Names {
				note(name.Name, e.Type)
			}
		case *ast.ValueSpec:
			for i, name := range e.Names {
				if e.Type != nil {
					note(name.Name, e.Type)
				} else if i < len(e.Values) {
					note(name.Name, ck.typeOfValue(e.Values[i]))
				} else {
					unknown[name.Name] = true
				}
			}
		case *ast.AssignStmt:
			if e.Tok != token.DEFINE {
				break
			}
			for i, l := range e.Lhs {
				if name, ok := l.(*ast.Ident); ok && name.Name != "_" {
					if len(e.Lhs) == len(e.Rhs) {
						note(name.Name, ck.typeOfValue(e.Rhs[i]))
					} else {
						unknown[name.Name] = true
					}
				}
			}
		case *ast.RangeStmt:
			for _, x := range []ast.Expr{e.Key, e.Value} {
				if name, ok := x.(*ast.Ident); ok {
					unknown[name.Name] = true
				}
			}
		}
		return true
	})
	ast.Inspect(fn, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			ck.selected(sel, vars, unknown)
		}
		return true
	})
}

// typeOfValue is the type expression a declaration's value has, when it says
// one: &T{}, T{}, new(T), y.(*T). Anything else is nil.
func (ck *checker) typeOfValue(v ast.Expr) ast.Expr {
	switch e := v.(type) {
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return ck.typeOfValue(e.X)
		}
	case *ast.CompositeLit:
		return e.Type
	case *ast.CallExpr:
		if f, ok := e.Fun.(*ast.Ident); ok && f.Name == "new" && len(e.Args) == 1 {
			return e.Args[0]
		}
	case *ast.TypeAssertExpr:
		return e.Type
	}
	return nil
}

// selected checks x.Name when x is a variable attributed to a message.
func (ck *checker) selected(sel *ast.SelectorExpr, vars map[string]gonames.Ident, unknown map[string]bool) {
	x, ok := sel.X.(*ast.Ident)
	getter := strings.HasPrefix(sel.Sel.Name, "Get")
	if !ok || unknown[x.Name] || ck.cat.msgs[vars[x.Name]] == nil {
		if getter {
			ck.st.unattributed++
		}
		return
	}
	m, name := ck.cat.msgs[vars[x.Name]], sel.Sel.Name
	switch {
	case m.getters[name]:
		ck.st.getters++
	case m.fields[name]:
		ck.st.literalKeys++
	default:
		ck.errorf(sel, "%s.%s: %s has no field, getter or method %s in the names the seam gives", x.Name, name, vars[x.Name].Name, name)
	}
}
