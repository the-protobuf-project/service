// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// app_files_server.go lists the shell files of the server package, the
// application and the command, with the imports each needs.

import (
	"path"
	"strings"
)

// serverFiles are the server package, the application, the command and the
// error reference. The purger is there when a resource is soft-deletable.
func (g *generator) serverFiles(v *appView) []appFile {
	model := g.Model
	files := []appFile{
		{path: "app/server/repositories.go", tmpl: "app_repositories.go.tmpl", imports: func(v *appView, im *imports) {
			im.use(repoxImport, "repox")
			for _, r := range model.Repositories {
				im.use(r.Path, r.Name)
			}
		}},
		{path: "app/server/translator.go", tmpl: "app_translator.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context")
			im.use(servicexImport, "servicex")
			im.use(repoxImport, "repox")
			im.use(v.Telemetry, "telemetry")
			im.use(runtimeGo+"grpc", "grpc")
			im.use(runtimeGo+"grpc/problem", "problem")
			for _, pkg := range model.Packages {
				if len(pkg.Errors) > 0 {
					im.use(path.Join(g.GoModule, pkg.Dir), pkg.GoPackage)
				}
			}
		}},
		{path: "app/server/provision.go", tmpl: "app_provision.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "errors", "fmt", "strings")
			im.use(v.Config, "config")
			im.use(v.Database, "database")
			im.use(v.Telemetry, "telemetry")
			im.use(servicexImport, "servicex")
			im.use(runtimeGo+"grpc", "grpc")
			for _, sv := range v.Services {
				if sv.Generated {
					im.use(path.Join(g.GoModule, g.pkgOf(sv).Dir), sv.Pkg)
				}
				im.use(g.serviceOf(sv).Grpc.Path, sv.Grpc)
			}
		}},
		{path: "app/server/assembly.go", tmpl: "app_assembly.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "errors")
			im.use(v.Config, "config")
			im.use(v.Database, "database")
			im.use(v.Telemetry, "telemetry")
			for _, sv := range v.Services {
				if sv.Generated {
					im.use(path.Join(g.GoModule, g.pkgOf(sv).Dir), sv.Pkg)
				}
			}
			if v.Webhooks != nil {
				im.std("fmt", "strings")
				im.use(runtimeGo+"events", "events")
				for _, pkg := range model.Packages {
					if len(pkg.Feeds) > 0 || strings.HasPrefix(v.Webhooks.Store, "&"+pkg.GoPackage+".") {
						im.use(path.Join(g.GoModule, pkg.Dir), pkg.GoPackage)
					}
				}
			}
		}},
		{path: "app/server/interceptors.go", tmpl: "app_interceptors.go.tmpl", imports: func(v *appView, im *imports) {
			im.use(runtimeGo+"grpc/hints", "hints")
			im.use("google.golang.org/grpc", "grpc")
			if v.Idem != nil {
				im.use(repoxImport, "repox")
				im.use(runtimeGo+"grpc/idempotency", "idempotency")
				for _, pkg := range model.Packages {
					if strings.HasPrefix(v.Idem.Store, "&"+pkg.GoPackage+".") {
						im.use(path.Join(g.GoModule, pkg.Dir), pkg.GoPackage)
					}
				}
			}
		}},
		{path: "app/server/register.go", tmpl: "app_register.go.tmpl", imports: func(v *appView, im *imports) {
			im.use(runtimeGo+"grpc", "grpc")
			for _, pkg := range v.Packages {
				im.use(path.Join(g.GoModule, g.pkgDir(pkg.Pkg)), pkg.Pkg)
			}
		}},
		{path: "app/server/server.go", tmpl: "app_server.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "crypto/tls", "fmt", "os/signal", "syscall", "time")
			im.use(v.Config, "config")
			im.use(v.Database, "database")
			im.use(v.Telemetry, "telemetry")
			im.use(runtimeGo+"grpc", "grpc")
			im.use(runtimeGo+"grpc/options", "options")
		}},
		{path: "app/server/cors.go", tmpl: "app_cors.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("fmt")
			im.use(v.Config, "config")
			im.use(runtimeGo+"grpc", "grpc")
		}},
		{path: "app/app.go", tmpl: "app_app.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("fmt", "os")
			im.use(v.Config, "config")
			im.use(v.Server, "server")
			im.use(v.Telemetry, "telemetry")
			im.use(runtimeGo+"grpc", "grpc")
		}},
		{path: "app/build.go", tmpl: "app_build.go.tmpl", imports: stdOnly("fmt", "runtime/debug")},
		{path: path.Join("cmd", g.App, "main.go"), tmpl: "app_main.go.tmpl", imports: func(v *appView, im *imports) {
			im.byPath["time/tzdata"] = "_"
			im.use(v.App, "app")
			im.use(v.Server, "server")
		}},
		{path: "errors.md", tmpl: "app_errors.md.tmpl", text: true},
	}
	if len(v.Purge) > 0 {
		files = append(files, appFile{path: "app/server/purge.go", tmpl: "app_purge.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "errors", "fmt", "time")
			im.use(repoxImport, "repox")
			im.use(runtimeGo+"telemetry", "telemetry")
			im.use("google.golang.org/protobuf/types/known/timestamppb", "timestamppb")
		}})
	}
	return files
}
