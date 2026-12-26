// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// extras.go renders a package's feeds, error reasons and store adapters.

import (
	"path"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// extras renders a package's feeds, error reasons and store adapters, in the
// order of the old generator.
func (g *generator) extras(pkg *spec.Package, sources []string) error {
	if len(sources) == 0 {
		sources = []string{pkg.ProtoPackage}
	}
	if !g.Store {
		// Feeds and adapters read and write through protoc-gen-store's
		// repositories: a handler-model run has none to give them.
		for _, r := range pkg.Feeds {
			warn("%s declares (service.v1.event); its change feed is generated with store=true only", r.Message.FullName)
		}
		for _, a := range pkg.Adapters {
			warn("%s declares (service.v1.adapter); its store adapter is generated with store=true only", a.Resource.Message.FullName)
		}
		pkg = &spec.Package{ProtoPackage: pkg.ProtoPackage, Dir: pkg.Dir, GoPackage: pkg.GoPackage, Services: pkg.Services, Errors: pkg.Errors}
	}
	// Not checked until SEAM(P4): the feeds and the adapters (store=true only).
	feeds, err := g.feedsFileView(pkg)
	if err != nil {
		return err
	}
	if feeds != nil {
		feeds.Banner = g.banner(sources, "Change feeds of package "+pkg.ProtoPackage+"'s resources, for runtime-go/events.")
		if err := g.render(path.Join(pkg.Dir, "feeds.svc.go"), "feeds.go.tmpl", feeds); err != nil {
			return err
		}
	}
	errs, err := g.errorsFileView(pkg)
	if err != nil {
		return err
	}
	if errs != nil {
		errs.Banner = g.banner(sources, "Error reasons of package "+pkg.ProtoPackage+" (AIP-193).")
		if err := g.render(path.Join(pkg.Dir, "errors.svc.go"), "errors.go.tmpl", errs); err != nil {
			return err
		}
		if err := g.renderText(path.Join(pkg.Dir, "errors.svc.md"), "errors.md.tmpl", errs); err != nil {
			return err
		}
	}
	ad, warnings, err := g.adaptersFileView(pkg)
	if err != nil {
		return err
	}
	for _, w := range warnings {
		warn("%s", w)
	}
	if ad != nil {
		ad.Banner = g.banner(sources, "runtime-go store adapters over package "+pkg.ProtoPackage+"'s repositories.")
		if err := g.render(path.Join(pkg.Dir, "adapters.svc.go"), "adapters.go.tmpl", ad); err != nil {
			return err
		}
	}
	return nil
}
