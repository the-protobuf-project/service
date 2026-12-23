// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

// Options steer a build.
type Options struct {
	// RepositoryModule is the import path of protoc-gen-store's repository
	// output; a resource's repository is <RepositoryModule>/<database>/<schema>.
	// It is read only with Layout.
	RepositoryModule string
	// PackageSuffix names each generated package: <Go package name><suffix>.
	PackageSuffix string
	// BindingsFor returns the binding templates for a proto package.
	BindingsFor func(protoPackage string) Bindings
	// Gateway and MCP enable the REST and MCP registrations.
	Gateway, MCP bool
	// ErrorDomain overrides every service's default ErrorInfo domain.
	ErrorDomain string
	// Layout is the layout of protoc-gen-store (internal/layout), for a run
	// that persists through its repositories (store=true). Without it the
	// repositories of the model are empty, and a resource has a repository
	// when it is a top-level message: SEAM(P4), the store builds no table from a
	// nested one. With it, the store's answer decides.
	Layout layout.Layout
}

// builder holds what one build has decoded.
type builder struct {
	g     *plugin.Gen
	gr    *graph.Graph
	names *goseam.Names
	opts  Options
	model *Model

	messages  map[string]*Message
	enums     map[string]*Enum
	resources map[string]*Resource
}

// Build classifies every service of every file to generate. It reads the
// graph a file at a time: the files to generate, and an imported file when a
// type leads into it.
//
// The errors and their order are the old plugin's: the first service.v1 option
// that is wrong, in the order of the files, their services, and then their
// messages and enums.
func Build(g *plugin.Gen, gr *graph.Graph, names *goseam.Names, o Options) (*Model, error) {
	b := &builder{
		g: g, gr: gr, names: names, opts: o, model: &Model{},
		messages: map[string]*Message{}, enums: map[string]*Enum{}, resources: map[string]*Resource{},
	}
	pkgs := map[string]*Package{}
	pkgFor := func(f *irv1.File) (*Package, error) {
		pkg := pkgs[f.Package]
		if pkg == nil {
			gf, err := names.File(f.Name)
			if err != nil {
				return nil, err
			}
			goPkg := gf.PackageName + o.PackageSuffix
			pkg = &Package{
				ProtoPackage: f.Package,
				Dir:          path.Join(strings.ReplaceAll(f.Package, ".", "/"), goPkg),
				GoPackage:    goPkg,
			}
			pkgs[f.Package] = pkg
		}
		return pkg, nil
	}
	files, err := gr.Generate()
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		for i := range f.Services {
			svc := &f.Services[i]
			if so, err := opts.Service(svc.Node); err != nil {
				return nil, err
			} else if so.GetSkip() {
				continue
			}
			s, err := b.service(f, svc)
			if err != nil {
				return nil, err
			}
			pkg, err := pkgFor(f)
			if err != nil {
				return nil, err
			}
			pkg.Services = append(pkg.Services, s)
		}
		if err := b.extras(f, pkgFor); err != nil {
			return nil, err
		}
	}
	for _, pkg := range pkgs {
		sort.Slice(pkg.Services, func(i, j int) bool { return pkg.Services[i].GoName < pkg.Services[j].GoName })
		b.model.Packages = append(b.model.Packages, pkg)
	}
	sort.Slice(b.model.Packages, func(i, j int) bool {
		return b.model.Packages[i].ProtoPackage < b.model.Packages[j].ProtoPackage
	})
	if err := b.repositories(); err != nil {
		return nil, err
	}
	return b.model, nil
}

func (b *builder) warn(format string, args ...any) {
	b.model.Warnings = append(b.model.Warnings, fmt.Sprintf(format, args...))
}
