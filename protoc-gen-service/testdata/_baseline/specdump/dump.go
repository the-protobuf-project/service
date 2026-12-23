package main

import (
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/service/plugin/spec"
)

// The dump is line-oriented: a section, then its lines indented by two
// spaces a level. The new model's dump (protoc-gen-service/internal/spec,
// dump.go) writes the same lines; the two must stay the same, and the test
// of that package compares them.

type out struct{ b strings.Builder }

func (o *out) line(depth int, format string, args ...any) {
	o.b.WriteString(strings.Repeat("  ", depth))
	fmt.Fprintf(&o.b, format, args...)
	o.b.WriteByte('\n')
}

func list(ss []string) string {
	if len(ss) == 0 {
		return "-"
	}
	return strings.Join(ss, ", ")
}

func gopkg(p *spec.GoPkg) string {
	if p == nil {
		return "-"
	}
	return p.Path + " " + p.Name
}

func msgName(m *protogen.Message) string {
	if m == nil {
		return "-"
	}
	return string(m.Desc.FullName())
}

func fieldName(f *protogen.Field) string {
	if f == nil {
		return "-"
	}
	return string(f.Desc.Name())
}

// dump is the canonical text of m. The section "repositories", which is
// what the layout of protoc-gen-store decides, is written only when store is
// set: a run without store=true does not use it.
func dump(m *spec.Model, store bool) string {
	o := &out{}
	o.line(0, "spec dump v1")
	o.line(0, "warnings: %d", len(m.Warnings))
	for _, w := range m.Warnings {
		o.line(1, "warning: %q", w)
	}
	o.line(0, "packages: %d", len(m.Packages))
	resources := map[string]*spec.Resource{}
	add := func(r *spec.Resource) {
		if r != nil {
			resources[msgName(r.Message)] = r
		}
	}
	for _, p := range m.Packages {
		dumpPackage(o, p)
		for _, s := range p.Services {
			for _, r := range s.Resources {
				add(r)
			}
		}
		for _, r := range p.Feeds {
			add(r)
		}
		for _, a := range p.Adapters {
			add(a.Resource)
		}
	}
	names := make([]string, 0, len(resources))
	for n := range resources {
		names = append(names, n)
	}
	sort.Strings(names)
	o.line(0, "resources: %d", len(names))
	for _, n := range names {
		dumpResource(o, resources[n])
	}
	if store {
		o.line(0, "repositories: %d", len(m.Repositories))
		for _, r := range m.Repositories {
			o.line(1, "repository: %s %s", r.Path, r.Name)
		}
		for _, n := range names {
			r := resources[n]
			o.line(1, "resource %s: %s %s %s", n, r.Repository.Path, r.Repository.Name, r.RepoInterface)
		}
	}
	return o.b.String()
}
