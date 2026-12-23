package main

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/schema"

	"github.com/the-protobuf-project/service/plugin/generator"
	"github.com/the-protobuf-project/service/plugin/spec"
)

const targetName = "specdump"

// settings are the old plugin's parameters that decide the model.
type settings struct {
	lang, grpc, gateway, mcp, config, suffix, repositoryModule, errorDomain string
	useGateway, useMCP, store                                               bool
}

// target is the old plugin's target, up to the model: it builds spec.Build's
// options as generator's and rustgen's GenerateIR do, and writes the dump of
// the Model where they would render it.
type target struct {
	s   *settings
	cfg *generator.Config
}

func registry(t *target) map[string]schema.Target { return map[string]schema.Target{targetName: t} }

func (*target) Name() string { return targetName }

func (*target) Generate(*protogen.Plugin, []*schema.Database) error {
	return fmt.Errorf("specdump needs the full IR")
}

// GenerateIR builds the model of the old plugin, with the options the old
// plugin gives spec.Build, for lang=go (generator.GenerateIR) and for
// lang=rust (rustgen.GenerateIR: the repository module "rust", no bindings,
// no gateway, no MCP).
func (t *target) GenerateIR(p *protogen.Plugin, ir *protokit.IR) error {
	s := t.s
	o := spec.Options{RepositoryModule: "rust", PackageSuffix: "svc", ErrorDomain: s.errorDomain}
	if s.lang != "rust" {
		suffix := s.suffix
		if suffix == "" {
			suffix = "svc"
		}
		o = spec.Options{
			RepositoryModule: s.repositoryModule,
			PackageSuffix:    suffix,
			BindingsFor:      t.bindingsFor(spec.Bindings{Grpc: s.grpc, Gateway: s.gateway, MCP: s.mcp}),
			Gateway:          s.useGateway,
			MCP:              s.useMCP,
			ErrorDomain:      s.errorDomain,
		}
	}
	model, err := spec.Build(p, ir, o)
	if err != nil {
		return err
	}
	_, err = p.NewGeneratedFile("spec.txt", "").Write([]byte(dump(model, s.store)))
	return err
}

// bindingsFor is generator.Config.bindingsFor, which is not exported.
func (t *target) bindingsFor(defaults spec.Bindings) func(string) spec.Bindings {
	return func(pkg string) spec.Bindings {
		out := defaults
		if t.cfg == nil {
			return out
		}
		for _, r := range t.cfg.Bindings {
			if !matches(r.Match, pkg) {
				continue
			}
			if r.GrpcPackage != "" {
				out.Grpc = r.GrpcPackage
			}
			if r.GatewayPackage != "" {
				out.Gateway = r.GatewayPackage
			}
			if r.MCPPackage != "" {
				out.MCP = r.MCPPackage
			}
			return out
		}
		return out
	}
}

func matches(pattern, pkg string) bool {
	if prefix, ok := strings.CutSuffix(pattern, ".**"); ok {
		return pkg == prefix || strings.HasPrefix(pkg, prefix+".")
	}
	return pattern == pkg
}
