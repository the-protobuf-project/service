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
//
// Not ported: the old plugin/rustgen/store.go, the repository-backed app
// shell of store=true (appStore, storeConfig and their wiring of the
// repositories and the cache). A run with store=true ends in internal/layout's
// error, SEAM(P4), before any generator runs. What of store=true is
// interleaved with the rest is ported as it was, and not checked until
// SEAM(P4): the <S>Repositories and handlers of service (store_handlers.go),
// and Settings.Store, which makes an application shell refuse to render.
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
	// database::repository::Repository (<S>Repositories). Not checked until
	// SEAM(P4); its application shell is not ported.
	Store bool
	// CDN has the app shell open a Cloudflare CDN purger from [cdn]
	// (app::open_cdn), over runtime-rs's cache::cdn. Opt-in, unlike Go's,
	// because tpp-cache's cdn feature links a network client.
	CDN bool
}

// Target is one run of the generator.
type Target struct {
	Settings Settings
	// Version is the plugin's version, for the header of every file.
	Version string
	g       *plugin.Gen
}
