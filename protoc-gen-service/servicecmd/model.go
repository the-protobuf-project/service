// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"os"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// modelOptions are the options of the model for the parameters of a run, as
// the old plugin gave them: the Go run reads the bindings and the repository
// module of its parameters, the Rust run has none of them (its repositories
// are the module "rust", and its services have no gateway and no MCP
// registration). The layout is not here: see buildModel.
func (p *params) modelOptions() spec.Options {
	if p.lang == "rust" {
		return spec.Options{RepositoryModule: "rust", PackageSuffix: "svc", ErrorDomain: p.errorDomain}
	}
	defaults := spec.Bindings{Grpc: p.grpcPackage, Gateway: p.gatewayPackage, MCP: p.mcpPackage}
	return spec.Options{
		RepositoryModule: p.repositoryModule,
		PackageSuffix:    p.packageSuffix,
		BindingsFor: func(pkg string) spec.Bindings {
			rule, ok := p.cfg.Rule(pkg)
			if !ok {
				return defaults
			}
			out := defaults
			for _, b := range []struct {
				to   *string
				from string
			}{
				{&out.Grpc, rule.GrpcPackage}, {&out.Gateway, rule.GatewayPackage}, {&out.MCP, rule.MCPPackage},
			} {
				if b.from != "" {
					*b.to = b.from
				}
			}
			return out
		},
		Gateway:     p.gateway,
		MCP:         p.mcp,
		ErrorDomain: p.errorDomain,
	}
}

// buildModel builds the model of the run, after the parameters were validated.
// Every run opens the layout of protoc-gen-store first, as the old plugin built
// the IR of the store first: a message it builds no repository for is no
// resource a server serves, whether or not the run persists through it. A
// layout it cannot build ends the run. The warnings of the model are printed,
// as the old plugin printed them.
func buildModel(r *run) (*spec.Model, error) {
	o := r.params.modelOptions()
	l, err := layout.Open(r.params.cfg.Layout(), r.graph)
	if err != nil {
		return nil, err
	}
	o.Layout = l
	m, err := spec.Build(r.gen, r.graph, r.goNames, o)
	if err != nil {
		return nil, err
	}
	for _, w := range m.Warnings {
		fmt.Fprintln(os.Stderr, "protoc-gen-service: warning:", w)
	}
	return m, nil
}
