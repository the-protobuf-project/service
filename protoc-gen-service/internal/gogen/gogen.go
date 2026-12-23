// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package gogen renders the Go files of protoc-gen-service from the model of
// package spec: per service its server (the handler model's <S>Handlers, or
// with store=true the repository-backed server), the per-package registration,
// the change feeds, the error reasons (Go and a Markdown fragment) and the
// runtime-go store adapters. It decides nothing: classification is spec's.
//
// The templates are internal/gotemplates, the ones the old plugin parses too;
// the files, their order, the import management and the formatting are the old
// generator's (plugin/generator), so the output is the same below the header.
// The header of every file goes through internal/banner.
//
// Not ported: the Go application shell (plugin/generator/app.go, app=NAME) and
// the cache wiring (plugin/generator/cache.go, cache=true). Both exist only
// with store=true and cannot be checked before the layout of protoc-gen-store
// exists (SEAM(P4)); Generate refuses them. The code of the other files that
// runs only with store=true is ported mechanically and marked "not checked
// until SEAM(P4)".
package gogen

import (
	"fmt"
	"path"
	"text/template"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/internal/gotemplates"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/banner"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// servicexImport is the runtime the generated servers build on: runtime-go's
// grpc/servicex.
const servicexImport = "github.com/the-protobuf-project/runtime-go/grpc/servicex"

// repoxImport is the runtime the generated repositories build on: runtime-go's
// database/repox.
const repoxImport = "github.com/the-protobuf-project/runtime-go/database/repox"

var tmpl = template.Must(template.New("service").Funcs(funcs).ParseFS(gotemplates.FS, "*.tmpl"))

// Input is what a Go run is given.
type Input struct {
	// Gen is the run: the files it writes, and the descriptors of the request.
	Gen *plugin.Gen
	// Names are protoc-gen-go's names (internal/goseam).
	Names *goseam.Names
	// Model is what to render.
	Model *spec.Model
	// Version is the plugin's version, for the header.
	Version string
	// Store, Cache and App are the store, cache and app parameters.
	Store, Cache bool
	App          string
}

// generator is one run: the input and the Go package name of every Go import
// path of the request.
type generator struct {
	Input
	pkgNames map[string]string
}

// ErrNotPorted refuses what is not ported to the kiln generator yet.
var ErrNotPorted = fmt.Errorf("service: the Go application shell (app=) and the cache wiring (cache=true) are " +
	"not ported to the kiln generator yet: they exist only with store=true (SEAM(P4))")

// Generate writes the Go files of the model, package by package, in the
// order of the old generator.
func Generate(in Input) error {
	if in.Cache || in.App != "" {
		return ErrNotPorted
	}
	g := &generator{Input: in, pkgNames: map[string]string{}}
	if err := g.indexPackages(); err != nil {
		return err
	}
	for _, pkg := range in.Model.Packages {
		if err := g.pkg(pkg); err != nil {
			return err
		}
	}
	return nil
}

// indexPackages maps the Go import path of every file of the request to the
// Go package name it declares.
func (g *generator) indexPackages() error {
	var err error
	g.Gen.Files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		var f gonames.File
		if f, err = g.Names.File(fd.Path()); err != nil {
			return false
		}
		g.pkgNames[f.ImportPath] = f.PackageName
		return true
	})
	return err
}

// pkg writes one proto package's files.
func (g *generator) pkg(pkg *spec.Package) error {
	sources := packageSources(pkg)
	for _, svc := range pkg.Services {
		if !svc.Standard() && !hasLogic(svc) {
			// Nothing to generate: the service has no method at all.
			continue
		}
		view, err := g.serviceFileView(pkg, svc)
		if err != nil {
			return err
		}
		view.Banner = g.banner([]string{svc.Proto.File}, "AIP standard-method server for "+svc.FullName+".")
		tpl := "server.go.tmpl"
		if !g.Store {
			tpl = "handlers.go.tmpl"
		}
		if err := g.render(path.Join(pkg.Dir, snake(svc.GoName)+".svc.go"), tpl, view); err != nil {
			return err
		}
	}
	if len(pkg.Services) > 0 {
		reg, err := g.registerFileView(pkg)
		if err != nil {
			return err
		}
		reg.Banner = g.banner(sources, "Registration of package "+pkg.ProtoPackage+"'s servers with runtime-go's HybridServer.")
		if err := g.render(path.Join(pkg.Dir, "register.svc.go"), "register.go.tmpl", reg); err != nil {
			return err
		}
	}
	return g.extras(pkg, sources)
}

// banner is the header of a Go file.
func (g *generator) banner(sources []string, note string) string {
	return banner.Render(banner.Go, g.Version, sources, note)
}
