// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package rustgen writes the Rust side of protoc-gen-service: for each proto
// package a module per service (its handlers and the server that runs the
// generated checks and hooks of every standard method around them), the error
// reasons, change feeds and store adapters of the package, the mod.rs files
// that export them, and with app=NAME the application shell under app/. Every
// file is formatted with rustfmt, called as the old generator called it.
//
// It renders the model of internal/spec and decides nothing itself.
package rustgen

import (
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// Settings controls where generated Rust modules resolve their dependencies.
// The plugin's parameters give them already validated and defaulted.
type Settings struct {
	// ProtoModule contains the prost messages and tonic bindings.
	ProtoModule string
	// ServiceModule contains this target's generated root mod.rs.
	ServiceModule string
	// ServicexModule is the runtime the generated services build on,
	// runtime-rs's grpc::servicex by default (tpp-grpc, depended on as grpc,
	// with default-features = false). The generated root re-exports it as
	// servicex, so crate::service::servicex paths keep working.
	ServicexModule string
	// App, when set, also renders the application shell of that name under
	// app/ (see app.go).
	App string
	// Store generates repository-backed servers: every standard method's
	// handler is filled from a per-service struct of runtime-rs
	// database::repository::Repository (<S>Repositories); with App, the shell
	// opens the database and builds the repositories (store.go).
	Store bool
	// Cache, with Store, wraps the repositories of cached resources in
	// protoc-gen-cache's cache_repositories (cache=true).
	Cache bool
	// RepositoryModule is the Rust module of protoc-gen-store's lang=rust
	// repositories, one module per proto package under it.
	RepositoryModule string
	// Database is the dialect the shell opens: postgres, mysql, sqlite or d1.
	Database string
	// CDN has the app shell open a Cloudflare CDN purger from [cdn]
	// (app::open_cdn), over runtime-rs's cache::cdn. Opt-in, unlike Go's,
	// because tpp-cache's cdn feature links a network client.
	CDN bool
	// Write adds a file to the response; nil means Gen.Write.
	Write func(name string, content []byte)
}

// Target is one run of the generator.
type Target struct {
	Settings Settings
	// Version is the plugin's version, for the header of every file.
	Version string
	g       *plugin.Gen
}
