// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// app_model.go builds the data of the application shell from the model.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// appFileView builds the shell's data from the model.
func (g *generator) appFileView() (*appView, error) {
	model := g.Model
	root := g.GoModule + "/app"
	v := &appView{
		Name:      g.App,
		Env:       strings.ToUpper(naming.Snake(g.App)) + "_",
		Title:     naming.GoName(g.App),
		Config:    root + "/config",
		Telemetry: root + "/telemetry",
		Database:  root + "/database",
		Server:    root + "/server",
		App:       root,
	}
	repoField := map[string]string{}
	for _, r := range model.Repositories {
		f := naming.GoName(r.Name)
		repoField[r.Path] = f
		v.Repos = append(v.Repos, appRepo{Field: f, Pkg: r.Name})
	}
	repoExpr := func(r *spec.Resource) string {
		return "r." + repoField[r.Repository.Path] + "." + resourceField(r)
	}

	// Services keep their name unless two packages share it.
	count := map[string]int{}
	for _, pkg := range model.Packages {
		for _, svc := range pkg.Services {
			count[svc.GoName]++
		}
	}
	seenRes := map[*spec.Resource]bool{}
	var resources []*spec.Resource
	addRes := func(r *spec.Resource) {
		if !seenRes[r] {
			seenRes[r] = true
			resources = append(resources, r)
		}
	}
	for _, pkg := range model.Packages {
		ap := &appPackage{Pkg: pkg.GoPackage}
		for _, svc := range pkg.Services {
			field := svc.GoName
			if count[svc.GoName] > 1 {
				field = naming.GoName(protoLeaf(pkg.ProtoPackage)) + svc.GoName
			}
			as := &appService{
				Field: field, GoName: svc.GoName, FullName: svc.FullName, Pkg: pkg.GoPackage,
				Grpc: svc.Grpc.Name, Generated: svc.Standard() || hasLogic(svc), Hooks: svc.Standard(), Domain: svc.Domain,
			}
			for _, m := range svc.Methods {
				if m.Kind == spec.Custom {
					as.Logic = append(as.Logic, m.Proto.GoName)
				}
			}
			var fields []string
			for _, r := range svc.Resources {
				addRes(r)
				fields = append(fields, resourceField(r)+": "+repoExpr(r))
			}
			as.Repos = pkg.GoPackage + "." + svc.GoName + "Repositories{" + strings.Join(fields, ", ") + "}"
			if g.Cache {
				for _, c := range cachedServices(pkg) {
					as.Cached = as.Cached || c == svc
				}
			}
			if v.Domain == "" {
				v.Domain, v.EventSource = svc.Domain, svc.EventSource
			}
			v.Services = append(v.Services, as)
			ap.Services = append(ap.Services, as)
		}
		if len(ap.Services) > 0 {
			v.Packages = append(v.Packages, ap)
		}
		if len(pkg.Errors) > 0 {
			v.Errors = append(v.Errors, pkg.GoPackage)
		}
		for _, r := range pkg.Feeds {
			addRes(r)
			v.Feeds = append(v.Feeds, pkg.GoPackage+"."+r.Message.Go.Name+"Feed("+repoExpr(r)+")")
		}
		roles := map[string]*spec.Adapter{}
		for _, a := range pkg.Adapters {
			addRes(a.Resource)
			roles[a.Role] = a
		}
		if w, d, c := roles["Webhook"], roles["Delivery"], roles["FeedCursor"]; w != nil && d != nil && c != nil && v.Webhooks == nil {
			v.Webhooks = &appWebhooks{Store: fmt.Sprintf("&%s.EventStore{Webhooks: %s, Deliveries: %s, Cursors: %s}",
				pkg.GoPackage, repoExpr(w.Resource), repoExpr(d.Resource), repoExpr(c.Resource))}
		}
		if k := roles["IdempotencyKey"]; k != nil && v.Idem == nil {
			v.Idem = &appIdem{Store: fmt.Sprintf("&%s.IdempotencyStore{Keys: %s}", pkg.GoPackage, repoExpr(k.Resource))}
		}
	}
	if len(v.Services) == 0 {
		return nil, fmt.Errorf("service: app=%s: the run declares no service to serve", g.App)
	}
	if v.Webhooks != nil && len(v.Feeds) == 0 {
		v.Webhooks = nil // a dispatcher with nothing to send
	}
	sort.Slice(resources, func(i, j int) bool { return resources[i].Type < resources[j].Type })
	for _, r := range resources {
		if !r.SoftDelete {
			continue
		}
		parent := ""
		if r.Parented {
			var parts []string
			for _, c := range r.ParentCollections() {
				parts = append(parts, c, "-")
			}
			parent = fmt.Sprintf("%q, ", strings.Join(parts, "/"))
		}
		v.Purge = append(v.Purge, appPurge{Kind: r.Singular, Repo: repoExpr(r), List: repoExpr(r) + ".List(ctx, " + parent + "in)"})
	}
	return v, nil
}

func protoLeaf(pkg string) string {
	parts := strings.Split(pkg, ".")
	for i := len(parts) - 1; i >= 0; i-- {
		if !versionSegment(parts[i]) {
			return parts[i]
		}
	}
	return parts[len(parts)-1]
}

func versionSegment(s string) bool {
	return len(s) > 1 && s[0] == 'v' && s[1] >= '0' && s[1] <= '9'
}
