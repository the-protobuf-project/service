// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
)

// stats counts what the proof checked.
type stats struct {
	files, imports, selectors, literalKeys, getters, unattributed int
	why                                                           map[string]int
}

// checkGolden parses one golden Go file and explains each name it takes from
// a package of the request's proto files, and returns the import paths of
// those; where is the file's name for messages.
func checkGolden(t *testing.T, cat *catalog, st *stats, where string, src []byte) (imported []string) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, where, src, 0)
	if err != nil {
		t.Errorf("%s: %v", where, err)
		return nil
	}
	st.files++
	// pkgs: the local name of each import of a request's package, to its path.
	pkgs, used := map[string]string{}, map[string]bool{}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		name, ok := cat.pkgs[path]
		if !ok {
			continue
		}
		st.imports++
		imported = append(imported, path)
		if imp.Name != nil {
			t.Errorf("%s: %q is imported as %s, and generated code never aliases", where, path, imp.Name.Name)
		}
		pkgs[name] = path
	}
	ck := &checker{t: t, cat: cat, st: st, where: where, fset: fset, pkgs: pkgs, used: used}
	ast.Inspect(f, ck.visit)
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			ck.function(fn)
		}
	}
	for name, path := range pkgs {
		if !used[name] {
			t.Errorf("%s: imports %q and never selects from %s, the package name the seam gives it", where, path, name)
		}
	}
	return imported
}

type checker struct {
	t     *testing.T
	cat   *catalog
	st    *stats
	where string
	fset  *token.FileSet
	pkgs  map[string]string
	used  map[string]bool
}

func (ck *checker) errorf(n ast.Node, format string, args ...any) {
	ck.t.Helper()
	ck.t.Errorf("%s:%d: "+format, append([]any{ck.where, ck.fset.Position(n.Pos()).Line}, args...)...)
}

// qualified returns the identifier x names, when it is pkg.Name of a package
// of the request, with * and parentheses taken off.
func (ck *checker) qualified(x ast.Expr) (gonames.Ident, bool) {
	for {
		switch e := x.(type) {
		case *ast.StarExpr:
			x = e.X
			continue
		case *ast.ParenExpr:
			x = e.X
			continue
		case *ast.SelectorExpr:
			if p, ok := e.X.(*ast.Ident); ok && ck.pkgs[p.Name] != "" {
				return gonames.Ident{ImportPath: ck.pkgs[p.Name], Name: e.Sel.Name}, true
			}
		}
		return gonames.Ident{}, false
	}
}

// visit explains every pkg.Name of a package of the request, and the keys of
// a composite literal of one of its messages or oneof wrappers.
func (ck *checker) visit(n ast.Node) bool {
	switch e := n.(type) {
	case *ast.SelectorExpr:
		if p, ok := e.X.(*ast.Ident); ok && ck.pkgs[p.Name] != "" {
			ck.used[p.Name] = true
			ck.explain(e, ck.pkgs[p.Name], e.Sel.Name)
		}
	case *ast.CompositeLit:
		if id, ok := ck.qualified(e.Type); ok {
			ck.literal(e, id)
		}
	}
	return true
}

// explain checks that name is one the seam gives for the package at path.
func (ck *checker) explain(n ast.Node, path, name string) {
	ck.st.selectors++
	if why, ok := ck.cat.idents[path][name]; ok {
		ck.st.why[why]++
	} else {
		ck.errorf(n, "%s.%s is not a name the seam gives for %q (package %s)", ck.cat.pkgs[path], name, path, ck.cat.pkgs[path])
	}
}

// literal checks the keys of the literal of the message or oneof wrapper id.
func (ck *checker) literal(lit *ast.CompositeLit, id gonames.Ident) {
	want := map[string]bool{}
	if m := ck.cat.msgs[id]; m != nil {
		want = m.fields
	} else if f, ok := ck.cat.wrappers[id]; ok {
		want[f] = true
	} else {
		return
	}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if k, ok := kv.Key.(*ast.Ident); ok {
			ck.st.literalKeys++
			if !want[k.Name] {
				ck.errorf(kv, "%s{%s: ...}: %s is not a field name the seam gives", id.Name, k.Name, k.Name)
			}
		}
	}
}
