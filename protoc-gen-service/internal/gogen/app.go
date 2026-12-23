// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// app.go renders the application shell app=<name> asks for: the
// configuration, telemetry, database and server packages, and the command
// that runs them. It is the plumbing every service built over the generated
// layer otherwise writes by hand -- loading TOML, opening the database,
// building each server, registering it on the hybrid server, starting the
// background work -- so that a project starts with only its business logic
// to write, and that logic is provisioned, never generated: hooks, Logic
// implementations, server overrides and Extensions, handed in through one
// Provision.

import (
	"sort"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/banner"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// standardReasons are servicex's reasons, for its error reference fragment.
var standardReasons = []*spec.ErrorReason{
	{Name: "NOT_FOUND", CodeName: "NOT_FOUND", Description: "The resource named does not exist, or is deleted.", Fix: "Check the name; list what exists."},
	{Name: "ALREADY_EXISTS", CodeName: "ALREADY_EXISTS", Description: "A create's id is taken, or an Undelete names something not deleted.", Fix: "Choose another id, or leave it empty; read the existing one."},
	{Name: "CONCURRENT_MODIFICATION", CodeName: "ABORTED", Description: "The etag sent is no longer current, or another writer won the race for the same record.", Fix: "Read the resource again, reapply the change, retry with the new etag.", Retryable: true},
	{Name: "REQUIRED_FIELD", CodeName: "INVALID_ARGUMENT", Description: "A field the call needs is empty.", Fix: "Set it."},
	{Name: "INVALID_ID", CodeName: "INVALID_ARGUMENT", Description: "A `*_id` is not a valid id: lower-case letters, digits and hyphens, starting with a letter, at most 63 characters (AIP-122).", Fix: "Fix it, or leave it empty to have one assigned."},
	{Name: "MALFORMED_NAME", CodeName: "INVALID_ARGUMENT", Description: "A resource name is not shaped like the collection it should be in.", Fix: "Send the full name the create call returned."},
	{Name: "NOTHING_TO_UPDATE", CodeName: "INVALID_ARGUMENT", Description: "An update sets no field and names none in `update_mask`.", Fix: "Set the fields to change and name them in `update_mask`."},
	{Name: "UNKNOWN_MASK_PATH", CodeName: "INVALID_ARGUMENT", Description: "`update_mask` names a field the resource does not have.", Fix: "Name fields by their proto names."},
	{Name: "IMMUTABLE_FIELD", CodeName: "INVALID_ARGUMENT", Description: "An update changes a field that cannot change once set (AIP-203 IMMUTABLE).", Fix: "Leave it out of `update_mask`, or create a new resource."},
	{Name: "INVALID_ARGUMENT", CodeName: "INVALID_ARGUMENT", Description: "The request is wrong in a way no more specific reason names (a bad filter, a bad page token).", Fix: "Read the message."},
	{Name: "INVALID_STATE", CodeName: "FAILED_PRECONDITION", Description: "The resource's state forbids the call, in a way no more specific reason names.", Fix: "Read the message."},
}

// app renders the shell of the model under g.GoModule.
func (g *generator) app() error {
	v, err := g.appFileView()
	if err != nil {
		return err
	}
	v.StandardReasons = standardReasons
	for _, pkg := range g.Model.Packages {
		doc, err := g.errorsFileView(pkg)
		if err != nil {
			return err
		}
		if doc != nil {
			v.ErrorDocs = append(v.ErrorDocs, doc)
		}
	}
	files := append(g.baseFiles(), g.serverFiles(v)...)
	sources := g.modelSources()
	for _, f := range files {
		fv := *v
		note := "Application shell of " + g.App + ": " + appNotes[f.tmpl] + "."
		if f.text {
			fv.Banner = banner.Render(banner.TOML, g.Version, sources, note)
			if err := g.renderText(f.path, f.tmpl, &fv); err != nil {
				return err
			}
			continue
		}
		fv.Banner = g.banner(sources, note)
		im := g.newImports()
		f.imports(&fv, im)
		lines, err := im.lines(f.path)
		if err != nil {
			return err
		}
		fv.Imports = lines
		if err := g.render(f.path, f.tmpl, &fv); err != nil {
			return err
		}
	}
	return nil
}

// modelSources returns the sorted source files of every package.
func (g *generator) modelSources() []string {
	seen := map[string]bool{}
	var out []string
	for _, pkg := range g.Model.Packages {
		for _, f := range packageSources(pkg) {
			if !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	sort.Strings(out)
	return out
}

func (g *generator) pkgOf(sv *appService) *spec.Package {
	for _, pkg := range g.Model.Packages {
		if pkg.GoPackage == sv.Pkg {
			return pkg
		}
	}
	return nil
}

func (g *generator) pkgDir(goPkg string) string {
	for _, pkg := range g.Model.Packages {
		if pkg.GoPackage == goPkg {
			return pkg.Dir
		}
	}
	return ""
}

func (g *generator) serviceOf(sv *appService) *spec.Service {
	for _, svc := range g.pkgOf(sv).Services {
		if svc.FullName == sv.FullName {
			return svc
		}
	}
	return nil
}
