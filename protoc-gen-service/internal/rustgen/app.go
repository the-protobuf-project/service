// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

// app.go renders the Rust application shell app=<name> asks for, the twin of
// the Go one: the typed configuration loaded by runtime-rs's tpp-config (the
// embedded release defaults, the development profile, files, then
// <NAME>_ environment variables), every server assembled from the handlers
// the application registers, and runtime-rs's hybrid gRPC/REST/MCP server
// serving them. It provisions; the handlers are the application's.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// appService is one service the shell assembles.
type appService struct {
	field  string // Handlers/Servers field, "calendars"
	path   string // module path of its generated types
	svc    *spec.Service
	hookOf []appHook
}

// appHook is one resource's hooks slot of a service.
type appHook struct {
	field string // Hooks field, "calendars_calendar"
	res   string // resource ident, "calendar"
	typ   string // the resource's Rust type
}

// renderApp renders app/ for model.
func (t *Target) renderApp(model *spec.Model) error {
	name := t.Settings.App
	var services []appService
	count := map[string]int{}
	for _, pkg := range model.Packages {
		for _, svc := range pkg.Services {
			count[ident(svc.GoName)]++
		}
	}
	for _, pkg := range model.Packages {
		mod := t.Settings.ServiceModule
		for _, part := range strings.Split(pkg.ProtoPackage, ".") {
			mod += "::" + ident(part)
		}
		for _, svc := range pkg.Services {
			field := ident(svc.GoName)
			if count[field] > 1 {
				field = ident(leaf(pkg.ProtoPackage) + "_" + svc.GoName)
			}
			as := appService{field: field, path: mod, svc: svc}
			for _, r := range svc.Resources {
				res := ident(r.Message.Go.Name)
				as.hookOf = append(as.hookOf, appHook{field: field + "_" + strings.TrimPrefix(res, "r#"), res: res, typ: t.typ(r.Message)})
			}
			services = append(services, as)
		}
	}
	if len(services) == 0 {
		return fmt.Errorf("service: app=%s: the run declares no service to serve", name)
	}
	sources := modelSources(model)

	module := t.appModule(name, services)
	config, release, dev := appConfig(name), appRelease(name), appDev(name)
	if t.Settings.Store {
		module = t.appStore(module, services)
		config, release, dev = t.storeConfig(name, config, release, dev)
	}
	if t.Settings.CDN {
		module = appCDN(module)
		config, release = cdnConfig(name, config, release)
	}
	if err := t.emit("app/mod.rs", sources, "Application shell of "+name+": the servers assembled from their handlers, on the hybrid server.", module); err != nil {
		return err
	}
	if err := t.emit("app/config.rs", sources, "Application shell of "+name+": the typed configuration and its loader.", config); err != nil {
		return err
	}
	for _, f := range []struct{ file, note, body string }{
		{name + ".release.toml", "the release defaults, embedded in the binary", release},
		{name + ".dev.toml", "the development profile", dev},
	} {
		t.emitTOML("app/"+f.file, sources, "Application shell of "+name+": "+f.note+".", f.body)
	}
	return nil
}

// modelSources are the proto files that declare the services of every package,
// each once, sorted: the source line of the shell's headers.
func modelSources(model *spec.Model) []string {
	seen := map[string]bool{}
	var out []string
	for _, pkg := range model.Packages {
		for _, s := range pkg.Services {
			if f := s.Proto.File; !seen[f] {
				seen[f] = true
				out = append(out, f)
			}
		}
	}
	sort.Strings(out)
	return out
}

func leaf(protoPackage string) string {
	parts := strings.Split(protoPackage, ".")
	for i := len(parts) - 1; i >= 0; i-- {
		if p := parts[i]; !versionSegment(p) {
			return p
		}
	}
	return parts[len(parts)-1]
}

// versionSegment reports a proto package's version segment: "v1", "v2".
func versionSegment(p string) bool {
	return len(p) > 1 && p[0] == 'v' && strings.Trim(p[1:], "0123456789") == ""
}
