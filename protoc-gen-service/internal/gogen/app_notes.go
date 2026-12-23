// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// app_notes.go says what each shell file is, for its header.

var appNotes = map[string]string{
	"app_config.go.tmpl":       "the typed configuration and its sections",
	"app_load.go.tmpl":         "loading the release defaults, the development profile and the environment",
	"app_options.go.tmpl":      "the hybrid server's options, from the configuration",
	"app_release.toml.tmpl":    "the release defaults, embedded in the binary",
	"app_dev.toml.tmpl":        "the development profile",
	"app_telemetry.go.tmpl":    "the process's telemetry pipeline",
	"app_meter.go.tmpl":        "the pipeline's meter",
	"app_telemetry.toml.tmpl":  "the telemetry pipeline's embedded defaults",
	"app_connection.go.tmpl":   "the shared database connection",
	"app_open.go.tmpl":         "opening the configured database",
	"app_translate.go.tmpl":    "Postgres errors as GORM sentinels",
	"app_logger.go.tmpl":       "the GORM logger, quiet about outcomes the repositories expect",
	"app_pool.go.tmpl":         "the connection pool's health in telemetry",
	"app_cache.go.tmpl":        "the cache provider and the CDN purger",
	"app_repositories.go.tmpl": "every repository of the run, on one connection",
	"app_translator.go.tmpl":   "the error translator and tracer every server shares",
	"app_provision.go.tmpl":    "what an application provisions: hooks, logic, overrides and extensions",
	"app_assembly.go.tmpl":     "the servers, assembled on one connection, and their background work",
	"app_interceptors.go.tmpl": "the interceptor chain every surface runs",
	"app_register.go.tmpl":     "every server on gRPC, REST and MCP",
	"app_server.go.tmpl":       "the hybrid server and its lifecycle",
	"app_cors.go.tmpl":         "the HTTP port's CORS policy",
	"app_purge.go.tmpl":        "the purger, which ends soft deletes past their retention",
	"app_app.go.tmpl":          "the application and its entry point",
	"app_build.go.tmpl":        "the build's version and commit",
	"app_main.go.tmpl":         "the command",
	"app_errors.md.tmpl":       "the error reference of every package",
}
