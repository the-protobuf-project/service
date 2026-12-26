// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package goseam

import (
	"testing"
)

// TestGoNamesPaths: the import path, the package and the output file of
// lib/v1/book.proto under each way protoc-gen-go has of saying them
// (https://protobuf.dev/reference/go/go-generated): the go_package option, the
// M<file>= parameter that takes precedence over it, paths=import (the
// default) and paths=source_relative, and module=.
func TestGoNamesPaths(t *testing.T) {
	const book = "lib/v1/book.proto"
	for _, c := range []struct {
		name, goPackage, param string
		importPath, pkg, out   string // out is "" when it is the same as paths=import's
	}{
		{"go_package with a name", "example.com/lib/v1;libv1", "", "example.com/lib/v1", "libv1", "example.com/lib/v1/book.pb.go"},
		{"go_package, the name is the last element", "example.com/lib/v1", "", "example.com/lib/v1", "v1", "example.com/lib/v1/book.pb.go"},
		{"go_package, a name that is not an identifier", "example.com/my-lib", "", "example.com/my-lib", "my_lib", "example.com/my-lib/book.pb.go"},
		{"paths=import", "example.com/lib/v1;libv1", "paths=import", "example.com/lib/v1", "libv1", "example.com/lib/v1/book.pb.go"},
		{"paths=source_relative", "example.com/lib/v1;libv1", "paths=source_relative", "example.com/lib/v1", "libv1", "lib/v1/book.pb.go"},
		{"module= takes the module off", "example.com/lib/v1;libv1", "module=example.com", "example.com/lib/v1", "libv1", "lib/v1/book.pb.go"},
		{"module= and paths=import", "example.com/lib/v1;libv1", "module=example.com,paths=import", "example.com/lib/v1", "libv1", "lib/v1/book.pb.go"},
		{"M takes a path and a name", "example.com/lib/v1;libv1", "M" + book + "=other.example/x;xpkg", "other.example/x", "xpkg", "other.example/x/book.pb.go"},
		{"M beats go_package and keeps its name", "example.com/lib/v1;libv1", "M" + book + "=other.example/x", "other.example/x", "libv1", "other.example/x/book.pb.go"},
		{"M beats go_package, no name anywhere", "example.com/lib/v1", "M" + book + "=other.example/x", "other.example/x", "v1", "other.example/x/book.pb.go"},
		{"M for a file with no go_package", "", "M" + book + "=other.example/x;xpkg", "other.example/x", "xpkg", "other.example/x/book.pb.go"},
		{"M of another file changes nothing", "example.com/lib/v1", "Mother.proto=a.example/b", "example.com/lib/v1", "v1", "example.com/lib/v1/book.pb.go"},
		{"M with source_relative", "", "paths=source_relative,M" + book + "=other.example/x", "other.example/x", "x", "lib/v1/book.pb.go"},
		{"the plugin's own parameters are skipped", "example.com/lib/v1", "go_module=a.b/c,store=true,lang=go", "example.com/lib/v1", "v1", "example.com/lib/v1/book.pb.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			n, err := New(goGen(t, c.param, bookFile(c.goPackage)), "go")
			if err != nil {
				t.Fatal(err)
			}
			f, err := n.File(book)
			if err != nil {
				t.Fatal(err)
			}
			if f.ImportPath != c.importPath || f.PackageName != c.pkg {
				t.Errorf("File = %q package %q, want %q package %q", f.ImportPath, f.PackageName, c.importPath, c.pkg)
			}
			if out, err := n.Output(book, ".pb.go"); err != nil || out != c.out {
				t.Errorf("Output = %q, %v, want %q", out, err, c.out)
			}
			if m, err := n.Message("lib.v1.Book"); err != nil || m.ImportPath != c.importPath {
				t.Errorf("Message import path = %q, %v, want %q", m.ImportPath, err, c.importPath)
			}
		})
	}
}

// TestGoNamesRefused: what protoc-gen-go refuses is refused, and the text is
// gonames' (see TestGoNamesRefusalTexts for how it compares with the old
// plugin's).
func TestGoNamesRefused(t *testing.T) {
	for _, c := range []struct{ name, goPackage, param string }{
		{"no go_package, no M", "", ""},
		{"an import path with no dot and no slash", "lib", ""},
		{"M with no dot and no slash", "example.com/lib/v1", "Mlib/v1/book.proto=lib"},
		{"an unknown path type", "example.com/lib/v1", "paths=nowhere"},
		{"module= with source_relative", "example.com/lib/v1", "module=example.com,paths=source_relative"},
		{"a file outside the module", "example.com/lib/v1", "module=example.org"},
	} {
		t.Run(c.name, func(t *testing.T) {
			n, err := New(goGen(t, c.param, bookFile(c.goPackage)), "go")
			if err == nil && c.name == "a file outside the module" {
				_, err = n.Output("lib/v1/book.proto", ".pb.go")
			}
			if err == nil {
				t.Fatal("no error")
			}
		})
	}
}

// TestGoNamesRust: lang=rust needs no go_package (the old plugin gave each
// file a synthetic one, which the names have), and still has its paths= and
// module= checked.
func TestGoNamesRust(t *testing.T) {
	n, err := New(goGen(t, "lang=rust", bookFile("")), "rust")
	if err != nil || n == nil {
		t.Fatalf("a file with no go_package: %v, %v, want names and no error", n, err)
	}
	f, err := n.File("lib/v1/book.proto")
	if err != nil || f.ImportPath != "service.invalid/proto/lib/v1" || f.PackageName != "v1" {
		t.Errorf("File = %+v, %v, want the synthetic import path and its package", f, err)
	}
	if m, err := n.Message("lib.v1.Book.Chapter"); err != nil || m.Name != "Book_Chapter" {
		t.Errorf("Message = %v, %v, want the Go name of a nested message", m, err)
	}
	for _, param := range []string{"lang=rust,paths=nowhere", "lang=rust,module=a.b,paths=source_relative"} {
		if _, err := New(goGen(t, param, bookFile("")), "rust"); err == nil {
			t.Errorf("%q: no error", param)
		}
	}
	// The same file is refused for Go, and for any other language, as the old
	// plugin ran the Go plugin framework on it before it looked at lang.
	for _, lang := range []string{"go", "c"} {
		if _, err := New(goGen(t, "", bookFile("")), lang); err == nil {
			t.Errorf("lang=%s: a file with no Go import path is accepted", lang)
		}
	}
}
