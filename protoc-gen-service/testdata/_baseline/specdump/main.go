// Command specdump runs the old protoc-gen-service (origin/main f7f270e, as
// plugin/cmd/protoc-gen-service/main.go runs it) up to the model, and writes a
// canonical text dump of the plugin/spec Model as the file spec.txt.
//
// It is a protoc plugin, run like the old plugin:
//
//	protoc ... --plugin=protoc-gen-specdump=specdump --specdump_opt=PARAMS --specdump_out=DIR FILE.proto...
//
// PARAMS are the old plugin's parameters, read by the same flag set, in the
// same way. dump.go and target.go are the rest. Build it against the old
// plugin/spec of this repository: go.mod replaces the service module with
// the repository.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/protokit"

	"github.com/the-protobuf-project/service/plugin/generator"
	"github.com/the-protobuf-project/service/plugin/rustgen"
)

func main() {
	var flags flag.FlagSet
	s := &settings{}
	flags.StringVar(&s.lang, "lang", "go", "")
	flags.StringVar(&s.grpc, "grpc_package", "{import_path}", "")
	flags.StringVar(&s.gateway, "gateway_package", "{import_path}", "")
	flags.StringVar(&s.mcp, "mcp_package", "{import_path}", "")
	flags.StringVar(&s.config, "config", "", "")
	flags.StringVar(&s.suffix, "package_suffix", "svc", "")
	flags.StringVar(&s.repositoryModule, "repository_module", "", "")
	flags.StringVar(&s.errorDomain, "error_domain", "", "")
	flags.BoolVar(&s.useGateway, "gateway", true, "")
	flags.BoolVar(&s.useMCP, "mcp", true, "")
	flags.BoolVar(&s.store, "store", false, "")
	// The parameters that only the generators read are accepted and ignored.
	for _, n := range []string{"rust_proto_module", "rust_service_module", "rust_servicex_module", "go_module",
		"strict", "app", "cache_module", "rust_repository_module", "rust_database"} {
		flags.String(n, "", "")
	}
	for _, n := range []string{"cache", "rust_cdn"} {
		flags.Bool(n, false, "")
	}
	run(protogen.Options{ParamFunc: flags.Set}, func(p *protogen.Plugin) error {
		p.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)
		cfg, err := generator.LoadConfig(s.config)
		if err != nil {
			return err
		}
		// The old plugin's readers and layout, from the config; only the
		// target is replaced.
		pl := generator.Plugin(generator.Settings{}, cfg, generator.Versions{})
		pl.Registry = registry(&target{s: s, cfg: cfg})
		return protokit.RunPlugin(p, protokit.Options{Target: targetName}, pl)
	})
}

// run is the old main's run: it reads the request before protogen resolves Go
// imports, which Rust schemas need not declare.
func run(opts protogen.Options, generate func(*protogen.Plugin) error) {
	request := new(pluginpb.CodeGeneratorRequest)
	data, err := io.ReadAll(os.Stdin)
	if err == nil {
		err = proto.Unmarshal(data, request)
	}
	response := new(pluginpb.CodeGeneratorResponse)
	if err == nil {
		lang := "go"
		for _, parameter := range strings.Split(request.GetParameter(), ",") {
			if value, ok := strings.CutPrefix(parameter, "lang="); ok {
				lang = value
			}
		}
		if lang == "rust" {
			rustgen.PrepareRequest(request)
		}
		var p *protogen.Plugin
		p, err = opts.New(request)
		if err == nil {
			if e := generate(p); e != nil {
				p.Error(e)
			}
			response = p.Response()
		}
	}
	if err != nil {
		response.Error = proto.String(err.Error())
	}
	data, err = proto.Marshal(response)
	if err == nil {
		_, err = os.Stdout.Write(data)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
