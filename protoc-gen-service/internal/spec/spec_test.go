// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec_test

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/config"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spectest"
)

// run holds the parameters that decide the model, read as the plugin reads
// them (protoc-gen-service/params.go), the others being ignored.
type run struct {
	lang, grpc, gateway, mcp, config, suffix, repositoryModule, errorDomain string
	useGateway, useMCP, store                                               bool
}

func parse(param string) (*run, error) {
	r := &run{}
	var f flag.FlagSet
	f.SetOutput(io.Discard)
	f.StringVar(&r.lang, "lang", "go", "")
	f.StringVar(&r.grpc, "grpc_package", "{import_path}", "")
	f.StringVar(&r.gateway, "gateway_package", "{import_path}", "")
	f.StringVar(&r.mcp, "mcp_package", "{import_path}", "")
	f.StringVar(&r.config, "config", "", "")
	f.StringVar(&r.suffix, "package_suffix", "svc", "")
	f.StringVar(&r.repositoryModule, "repository_module", "", "")
	f.StringVar(&r.errorDomain, "error_domain", "", "")
	f.BoolVar(&r.useGateway, "gateway", true, "")
	f.BoolVar(&r.useMCP, "mcp", true, "")
	f.BoolVar(&r.store, "store", false, "")
	for _, n := range []string{"rust_proto_module", "rust_service_module", "rust_servicex_module", "go_module", "strict",
		"app", "cache_module", "rust_repository_module", "rust_database"} {
		f.String(n, "", "")
	}
	f.Bool("cache", false, "")
	f.Bool("rust_cdn", false, "")
	for _, p := range strings.Split(param, ",") {
		name, value, _ := strings.Cut(p, "=")
		if name == "" || goseam.IsParam(name) {
			continue
		}
		if err := f.Set(name, value); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// build is the model of a run, with the options the plugin gives Build.
func build(g *plugin.Gen) (*spec.Model, bool, error) { return buildWith(g, nil) }

// buildWith is build, with change applied to the options when it is not nil.
func buildWith(g *plugin.Gen, change func(*spec.Options)) (*spec.Model, bool, error) {
	r, err := parse(g.Param())
	if err != nil {
		return nil, false, err
	}
	names, err := goseam.New(g, r.lang)
	if err != nil {
		return nil, false, err
	}
	gr, err := graph.New(g)
	if err != nil {
		return nil, false, err
	}
	cfg, err := config.Load(r.config)
	if err != nil {
		return nil, false, err
	}
	o := spec.Options{RepositoryModule: "rust", PackageSuffix: "svc", ErrorDomain: r.errorDomain}
	if r.lang != "rust" {
		o = spec.Options{
			RepositoryModule: r.repositoryModule, PackageSuffix: r.suffix, Gateway: r.useGateway, MCP: r.useMCP,
			ErrorDomain: r.errorDomain,
			BindingsFor: func(pkg string) spec.Bindings {
				b := spec.Bindings{Grpc: r.grpc, Gateway: r.gateway, MCP: r.mcp}
				if rule, ok := cfg.Rule(pkg); ok {
					b = spec.Bindings{Grpc: orElse(rule.GrpcPackage, b.Grpc), Gateway: orElse(rule.GatewayPackage, b.Gateway), MCP: orElse(rule.MCPPackage, b.MCP)}
				}
				return b
			},
		}
	}
	// As the plugin does, every run opens the layout of the store.
	l, err := layout.Open(cfg.Layout(), gr)
	if err != nil {
		return nil, r.store, err
	}
	o.Layout = l
	if change != nil {
		change(&o)
	}
	m, err := spec.Build(g, gr, names, o)
	return m, r.store, err
}

func orElse(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// TestModelIsTheOldModel: the model of every case, from kiln's graph, has the
// dump of the model the old plugin built from the Go plugin framework and the store engine.
func TestModelIsTheOldModel(t *testing.T) {
	spectest.Run(t, "../../testdata", build)
}
