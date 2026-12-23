// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// view_feeds.go prepares the change feeds of a package's resources. Not
// checked until SEAM(P4): a feed is generated with store=true only.

import (
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

type feedsFile struct {
	Banner  string
	Package string
	Imports []string
	Feeds   []feedView
}

type feedView struct {
	GoName     string
	PB         string
	Repo       string
	ID         string
	Mask       string // Go literal
	Wildcard   string // List's parent, "" for a top-level resource
	Names      string // the names a Watch hears, "organizationalUnits/*/holds/*"
	Lifecycle  []spec.Lifecycle
	States     []typesState
	StateEnum  string
	StateGet   string
	CreateGet  string // "GetCreateTime()" or ""
	DeleteGet  string
	Scope      string // collection the scope is cut at
	HasCreated bool
}

type typesState struct {
	Const, Value, Type string
}

func (g *generator) feedsFileView(pkg *spec.Package) (*feedsFile, error) {
	if len(pkg.Feeds) == 0 {
		return nil, nil
	}
	im := g.newImports()
	im.std("context")
	im.use(repoxImport, "repox")
	im.use("github.com/the-protobuf-project/runtime-go/events", "events")
	im.use("google.golang.org/protobuf/encoding/protojson", "protojson")
	f := &feedsFile{Package: pkg.GoPackage}
	for _, r := range pkg.Feeds {
		e := r.Events
		fv := feedView{
			GoName:    r.Message.Go.Name,
			PB:        im.qualify(r.Message),
			Repo:      im.use(r.Repository.Path, r.Repository.Name) + "." + r.RepoInterface,
			ID:        e.ID,
			Mask:      goList(e.Feed),
			Lifecycle: e.Lifecycle,
			Scope:     e.ScopeCollection,
		}
		if r.Parented {
			var parts []string
			for _, c := range r.ParentCollections() {
				parts = append(parts, c, "-")
			}
			fv.Wildcard = strings.Join(parts, "/")
		}
		var names []string
		for _, c := range r.Collections() {
			names = append(names, c, "*")
		}
		fv.Names = strings.Join(names, "/")
		for _, fd := range r.Message.Fields {
			switch fd.Name {
			case "create_time":
				fv.CreateGet = getter(fd)
			case "delete_time":
				fv.DeleteGet = getter(fd)
			}
		}
		if e.State != nil {
			q := im.use(e.StateEnum.Go.ImportPath, g.pkgNames[e.StateEnum.Go.ImportPath])
			fv.StateEnum = q + "." + e.StateEnum.Go.Name
			fv.StateGet = getter(e.State)
			for _, st := range e.States {
				fv.States = append(fv.States, typesState{Const: fv.GoName + st.GoName + "Event", Value: q + "." + st.Value.Go.Name, Type: st.Type})
			}
		}
		f.Feeds = append(f.Feeds, fv)
	}
	lines, err := im.lines(pkg.Dir + "/feeds.svc.go")
	if err != nil {
		return nil, err
	}
	f.Imports = lines
	return f, nil
}
