// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import "strings"

// app_files_base.go lists the shell files of the configuration, telemetry and
// database packages, with the imports each needs.

// appFile is one shell file: its output path, template, and imports.
type appFile struct {
	path, tmpl string
	imports    func(v *appView, im *imports)
	text       bool // not Go: written as it renders
}

const runtimeGo = "github.com/the-protobuf-project/runtime-go/"

func stdOnly(paths ...string) func(*appView, *imports) {
	return func(_ *appView, im *imports) {
		for _, p := range paths {
			if name, rest, ok := strings.Cut(p, " "); ok {
				im.byPath[rest] = name // a blank import: "_ embed"
				continue
			}
			im.std(p)
		}
	}
}

// baseFiles are the configuration, telemetry and database files.
func (g *generator) baseFiles() []appFile {
	return []appFile{
		{path: "app/config/config.go", tmpl: "app_config.go.tmpl", imports: stdOnly("cmp", "embed", "fmt", "net", "net/url", "strconv", "time", runtimeGo+"grpc/options")},
		{path: "app/config/load.go", tmpl: "app_load.go.tmpl", imports: stdOnly("errors", "fmt", "os", "slices", "strings", "sync",
			"github.com/knadh/koanf/parsers/toml", "github.com/knadh/koanf/providers/env/v2", "github.com/knadh/koanf/providers/rawbytes", "github.com/knadh/koanf/v2",
			runtimeGo+"grpc/options")},
		{path: "app/config/options.go", tmpl: "app_options.go.tmpl", imports: stdOnly(runtimeGo + "grpc/options")},
		{path: "app/config/" + g.App + ".release.toml", tmpl: "app_release.toml.tmpl", text: true},
		{path: "app/config/" + g.App + ".dev.toml", tmpl: "app_dev.toml.tmpl", text: true},
		{path: "app/telemetry/telemetry.go", tmpl: "app_telemetry.go.tmpl", imports: stdOnly("_ embed", "fmt", "net", "os", "strconv", "sync",
			"github.com/knadh/koanf/parsers/toml", "github.com/knadh/koanf/providers/rawbytes", "github.com/knadh/koanf/v2",
			runtimeGo+"observability", "github.com/the-protobuf-project/telemetry/telemetry-go",
			"github.com/the-protobuf-project/telemetry/telemetry-go/options")},
		{path: "app/telemetry/meter.go", tmpl: "app_meter.go.tmpl", imports: stdOnly(runtimeGo + "telemetry")},
		{path: "app/telemetry/telemetry.toml", tmpl: "app_telemetry.toml.tmpl", text: true},
		{path: "app/database/connection.go", tmpl: "app_connection.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "sync")
			im.use(v.Config, "config")
			im.use(repoxImport, "repox")
			im.use(runtimeGo+"cache", "cache")
			im.use(runtimeGo+"cache/cdn", "cdn")
			im.use("gorm.io/gorm", "gorm")
		}},
		{path: "app/database/open.go", tmpl: "app_open.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "fmt")
			im.use(v.Config, "config")
			im.use("gorm.io/gorm", "gorm")
		}},
		{path: "app/database/translate.go", tmpl: "app_translate.go.tmpl", imports: stdOnly("errors", "fmt",
			"github.com/jackc/pgx/v5/pgconn", "gorm.io/driver/postgres", "gorm.io/gorm", "gorm.io/gorm/logger")},
		{path: "app/database/logger.go", tmpl: "app_logger.go.tmpl", imports: stdOnly("context", "errors", "time",
			"github.com/jackc/pgx/v5/pgconn", "gorm.io/gorm", "gorm.io/gorm/logger")},
		{path: "app/database/pool.go", tmpl: "app_pool.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "database/sql", "time")
			im.use(v.Telemetry, "telemetry")
		}},
		{path: "app/database/cache.go", tmpl: "app_cache.go.tmpl", imports: func(v *appView, im *imports) {
			im.std("context", "fmt")
			im.use(v.Config, "config")
			im.use(v.Telemetry, "telemetry")
			im.use(runtimeGo+"cache", "cache")
			im.use(runtimeGo+"cache/cdn", "cdn")
			im.use(runtimeGo+"cache/redis", "redis")
			im.use(runtimeGo+"cache/workerskv", "workerskv")
			im.use("github.com/cloudflare/cloudflare-go/v7", "cloudflare")
			im.use("github.com/cloudflare/cloudflare-go/v7/option", "option")
		}},
	}
}
