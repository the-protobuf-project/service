// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/config"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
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

	// config is the path of service.yaml, as given, and cfg what validate
	// loaded from it: nil without one.
	config string
	cfg    *config.Config

	// strict, the per-rule severity of schema problems, has no field: the
	// old engine's schema rules are not in the kiln port yet, so a value is
	// refused (errStrict) and an empty one is the same as none.
}

// errStrict is the refusal of strict=VALUE, under kiln and under protoc alike.
const errStrict = "service: strict=%s: the schema rules of strict= are not available in the kiln port yet; remove the strict parameter"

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
	flags.String("strict", "", "per-rule severity for schema problems (refused with a value: not in the kiln port yet)")
	flags.StringVar(&p.app, "app", "", "also generate the application shell of this name: configuration, assembly and registration on the hybrid server (Go: plus telemetry, database and cmd/<app>, and needs store=true; Rust: under app/)")
	flags.BoolVar(&p.store, "store", false, "generate repository-backed servers that persist through protoc-gen-store's repositories (Go: <S>Repositories over repox; Rust: runtime-rs database::repository::Repository); default is the handler model, a handler per RPC")
	flags.BoolVar(&p.cache, "cache", false, "with store=true, also wire protoc-gen-cache's caches from cache.v1 annotations (Go: list caches, cache_module; Rust: cache_repositories in the app shell)")
	flags.StringVar(&p.cacheModule, "cache_module", "", "Go import path of protoc-gen-cache's output, for cache=true")
	flags.StringVar(&p.rustRepositoryModule, "rust_repository_module", "crate::repository", "Rust module containing protoc-gen-store's lang=rust repositories (per proto package: Repositories, repositories, and with cache=true protoc-gen-cache's cache::cache_repositories beside them)")
	flags.StringVar(&p.rustDatabase, "rust_database", "postgres", "the database the Rust app shell opens with store=true: postgres, mysql, sqlite or d1 (Cloudflare D1)")
	flags.BoolVar(&p.rustCDN, "rust_cdn", false, "with app=<name>, Rust: also open a Cloudflare CDN purger from [cdn] (app::open_cdn; needs tpp-cache's cdn feature)")

	for _, one := range strings.Split(param, ",") {
		name, value, _ := strings.Cut(one, "=")
		switch {
		case name == "":
			// Ignored, as the old plugin ignored it.
		case goseam.IsParam(name):
			// protoc-gen-go's: gonames reads them from the request (internal/goseam).
		default:
			if err := flags.Set(name, value); err != nil {
				return nil, err
			}
			if name == "strict" && value != "" {
				return nil, fmt.Errorf(errStrict, value)
			}
		}
	}
	return p, nil
}
