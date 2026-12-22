// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"io"
	"strings"
)

// params are the plugin's parameters: the ones of the plugin before the kiln port,
// with the same names and defaults, and the same texts for a parameter it
// refuses. They are read from the parameter string in order, as the old
// flag set read them, so the first bad parameter is the one reported.
type params struct {
	lang                 string
	rustProtoModule      string
	rustServiceModule    string
	rustServicexModule   string
	goModule             string
	repositoryModule     string
	packageSuffix        string
	grpcPackage          string
	gatewayPackage       string
	mcpPackage           string
	gateway              bool
	mcp                  bool
	errorDomain          string
	app                  string
	store                bool
	cache                bool
	cacheModule          string
	rustRepositoryModule string
	rustDatabase         string
	rustCDN              bool

	// config is the path of service.yaml, as given.
	//
	// SEAM(config): the path is only kept. Loading and checking service.yaml
	// (the "service: read config" and "service: parse config" refusals, which
	// come first in validate's order) belongs to a later package.
	config string

	// strict is the per-rule severity of schema problems, as protoc-gen-store
	// takes it.
	//
	// SEAM(strict), OPEN DECISION: parsed and accepted exactly as the
	// old plugin did (any value, even an unknown one, is accepted) and read by
	// nothing. The rules were the old engine's schema checks; whether
	// the kiln port keeps them, and in what form, is not decided.
	strict string

	// goParams are protoc-gen-go's parameters, kept raw. See GoParams.
	goParams GoParams
}

// parseParams reads the parameter string. A name it does not know is an
// error, as it was for the old flag set.
func parseParams(param string) (*params, error) {
	p := &params{}
	var flags flag.FlagSet
	flags.SetOutput(io.Discard)
	flags.StringVar(&p.lang, "lang", "go", "output language: go or rust")
	flags.StringVar(&p.rustProtoModule, "rust_proto_module", "crate::pb", "Rust module containing prost/tonic packages")
	flags.StringVar(&p.rustServiceModule, "rust_service_module", "crate::service", "Rust module containing the generated mod.rs")
	flags.StringVar(&p.rustServicexModule, "rust_servicex_module", "grpc::servicex", "Rust module of the servicex runtime the generated services build on (runtime-rs tpp-grpc)")
	flags.StringVar(&p.goModule, "go_module", "", "Go import path of this plugin's out directory (servicex lives under it)")
	flags.StringVar(&p.repositoryModule, "repository_module", "", "Go import path of protoc-gen-store's repository output (its go_module opt)")
	flags.StringVar(&p.config, "config", "", "path to service.yaml: the store's datasources layout and per-package bindings")
	flags.StringVar(&p.packageSuffix, "package_suffix", "svc", "suffix of each generated package's name: <go package><suffix>")
	flags.StringVar(&p.grpcPackage, "grpc_package", "{import_path}", "template of the gRPC stubs' package: {import_path}, {package}, {proto_dir}")
	flags.StringVar(&p.gatewayPackage, "gateway_package", "{import_path}", "template of the grpc-gateway package")
	flags.StringVar(&p.mcpPackage, "mcp_package", "{import_path}", "template of the protoc-gen-mcp package")
	flags.BoolVar(&p.gateway, "gateway", true, "register REST gateway handlers for services with google.api.http rules")
	flags.BoolVar(&p.mcp, "mcp", true, "register protoc-gen-mcp's Serve<Service>MCP for each service")
	flags.StringVar(&p.errorDomain, "error_domain", "", "google.rpc.ErrorInfo domain; default each service's google.api.default_host")
	flags.StringVar(&p.strict, "strict", "", "per-rule severity for schema problems, as protoc-gen-store takes it")
	flags.StringVar(&p.app, "app", "", "also generate the application shell of this name: configuration, assembly and registration on the hybrid server (Go: plus telemetry, database and cmd/<app>, and needs store=true; Rust: under app/)")
	flags.BoolVar(&p.store, "store", false, "generate repository-backed servers that persist through protoc-gen-store's repositories (Go: <S>Repositories over repox; Rust: runtime-rs database::repository::Repository); default is the handler model, a handler per RPC")
	flags.BoolVar(&p.cache, "cache", false, "with store=true, also wire protoc-gen-cache's caches from cache.v1 annotations (Go: list caches, cache_module; Rust: cache_repositories in the app shell)")
	flags.StringVar(&p.cacheModule, "cache_module", "", "Go import path of protoc-gen-cache's output, for cache=true")
	flags.StringVar(&p.rustRepositoryModule, "rust_repository_module", "crate::repository", "Rust module containing protoc-gen-store's lang=rust repositories (per proto package: Repositories, repositories, and with cache=true protoc-gen-cache's cache::cache_repositories beside them)")
	flags.StringVar(&p.rustDatabase, "rust_database", "postgres", "the database the Rust app shell opens with store=true: postgres, mysql, sqlite or d1 (Cloudflare D1)")
	flags.BoolVar(&p.rustCDN, "rust_cdn", false, "with app=<name>, Rust: also open a Cloudflare CDN purger from [cdn] (app::open_cdn; needs tpp-cache's cdn feature)")

	for i, one := range strings.Split(param, ",") {
		name, value, _ := strings.Cut(one, "=")
		switch {
		case name == "":
			// Ignored, as the old plugin ignored it.
		case isGoParam(name):
			p.goParams.Raw = append(p.goParams.Raw, RawParam{Pos: i, Name: name, Value: value})
		default:
			if err := flags.Set(name, value); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}
