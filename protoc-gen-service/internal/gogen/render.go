// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// render.go renders and writes the files, and the small facts about a
// package that every file shares.

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"sort"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// packageSources returns the sorted source files contributing to a package.
func packageSources(pkg *spec.Package) []string {
	seen := map[string]bool{}
	var out []string
	add := func(f string) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, s := range pkg.Services {
		add(s.Proto.File)
	}
	for _, r := range pkg.Feeds {
		add(r.Message.File)
	}
	for _, a := range pkg.Adapters {
		add(a.Resource.Message.File)
	}
	for _, e := range pkg.Errors {
		add(e.Enum.File)
	}
	sort.Strings(out)
	return out
}

// render renders a Go file from template tpl, formats it and writes it.
func (g *generator) render(name, tpl string, view any) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, tpl, view); err != nil {
		return fmt.Errorf("service: render %s: %w", name, err)
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("service: %s: generated code does not parse: %w\n\n%s", name, err, buf.String())
	}
	g.write(name, src)
	return nil
}

// write adds a file to the response, through Input.Write when there is one.
func (g *generator) write(name string, content []byte) {
	if g.Write != nil {
		g.Write(name, content)
		return
	}
	g.Gen.Write(name, content)
}

// renderText renders a file that is not Go.
func (g *generator) renderText(name, tpl string, view any) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, tpl, view); err != nil {
		return fmt.Errorf("service: render %s: %w", name, err)
	}
	g.write(name, buf.Bytes())
	return nil
}

// warn prints a warning of the plugin.
func warn(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "protoc-gen-service: warning: "+format+"\n", args...)
}

// hasLogic reports whether svc has a custom method, unary or streaming,
// which its generated server delegates to a Logic.
func hasLogic(svc *spec.Service) bool {
	for _, m := range svc.Methods {
		if m.Kind == spec.Custom {
			return true
		}
	}
	return false
}
