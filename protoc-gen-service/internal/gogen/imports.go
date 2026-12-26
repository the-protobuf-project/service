// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// imports.go manages the imports of one generated file. Imports are never
// aliased: each is referred to by the package name it declares, and two
// imports declaring the same name are refused with a pointer to the layout
// setting that separates them.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

var funcs = template.FuncMap{
	"quote":      strconv.Quote,
	"lowerFirst": naming.LowerFirst,
	"dict": func(kv ...any) map[string]any {
		m := make(map[string]any, len(kv)/2)
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	},
}

// imports collects one file's imports.
type imports struct {
	byPath   map[string]string // path -> declared package name
	pkgNames map[string]string // Go import path of a proto file -> its package name
}

func (g *generator) newImports() *imports {
	return &imports{byPath: map[string]string{}, pkgNames: g.pkgNames}
}

// use records path, declaring name, and returns the qualifier to write.
func (im *imports) use(path, name string) string {
	im.byPath[path] = name
	return name
}

func (im *imports) std(paths ...string) {
	for _, p := range paths {
		im.byPath[p] = declaredName(p)
	}
}

// declaredName is the package name an import path conventionally declares:
// its last element, less a major version ("github.com/knadh/koanf/v2" is
// koanf) and a "-go" suffix ("telemetry/telemetry-go" is telemetry).
func declaredName(p string) string {
	parts := strings.Split(p, "/")
	name := parts[len(parts)-1]
	if len(parts) > 1 && len(name) > 1 && name[0] == 'v' && strings.Trim(name[1:], "0123456789") == "" {
		name = parts[len(parts)-2]
	}
	return strings.TrimSuffix(name, "-go")
}

// lines renders the import block, standard library first, refusing two
// imports that declare one name.
func (im *imports) lines(file string) ([]string, error) {
	byName := map[string]string{}
	var std, other []string
	for p, n := range im.byPath {
		if n == "_" {
			// A blank import declares no name.
			std = append(std, "_ "+strconv.Quote(p))
			continue
		}
		if prev, ok := byName[n]; ok {
			return nil, fmt.Errorf("service: %s would import two packages both named %s (%s and %s), which only an "+
				"import alias could resolve, and generated code never aliases. Give one of them another name: a "+
				"datasources: rule naming the repository schema, or a bindings: template naming the gRPC, gateway or "+
				"MCP package", file, n, prev, p)
		}
		byName[n] = p
		if strings.Contains(strings.SplitN(p, "/", 2)[0], ".") {
			other = append(other, strconv.Quote(p))
		} else {
			std = append(std, strconv.Quote(p))
		}
	}
	sort.Slice(std, func(i, j int) bool { return strings.TrimPrefix(std[i], "_ ") < strings.TrimPrefix(std[j], "_ ") })
	sort.Strings(other)
	if len(std) > 0 && len(other) > 0 {
		std = append(std, "")
	}
	return append(std, other...), nil
}

// qualify names a message's Go type from the file's point of view.
func (im *imports) qualify(m *spec.Message) string {
	return im.use(m.Go.ImportPath, im.pkgNames[m.Go.ImportPath]) + "." + m.Go.Name
}

// value names an enum value's Go constant, "" for none.
func (im *imports) value(v *spec.EnumValue) string {
	if v == nil {
		return ""
	}
	return im.use(v.Go.ImportPath, im.pkgNames[v.Go.ImportPath]) + "." + v.Go.Name
}

func goList(xs []string) string {
	if len(xs) == 0 {
		return "[]string(nil)"
	}
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = strconv.Quote(x)
	}
	return "[]string{" + strings.Join(q, ", ") + "}"
}

// getter is the call of f's getter, "" when the request lacks the field.
func getter(f *spec.Field) string {
	if f == nil {
		return ""
	}
	return f.Getter + "()"
}

func snake(s string) string { return naming.Snake(s) }
