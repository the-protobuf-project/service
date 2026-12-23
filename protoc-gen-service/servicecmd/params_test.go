// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"os"
	"strings"
	"testing"
)

const goOK = "go_module=example.com/gen/service,repository_module=example.com/gen/repository"

// refusal parses and validates param and returns the error text, "" for none.
func refusal(param string) string {
	p, err := parseParams(param)
	if err == nil {
		err = p.validate()
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestDefaults: with the parameters of a Go run and nothing else, every
// parameter has the value it had in the old plugin.
func TestDefaults(t *testing.T) {
	p, err := parseParams(goOK)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	for name, ok := range map[string]bool{
		"lang":                 p.lang == "go",
		"rust_proto_module":    p.rustProtoModule == "crate::pb",
		"rust_service_module":  p.rustServiceModule == "crate::service",
		"rust_servicex_module": p.rustServicexModule == "grpc::servicex",
		"package_suffix":       p.packageSuffix == "svc",
		"grpc_package":         p.grpcPackage == "{import_path}",
		"gateway_package":      p.gatewayPackage == "{import_path}",
		"mcp_package":          p.mcpPackage == "{import_path}",
		"gateway":              p.gateway,
		"mcp":                  p.mcp,
		"error_domain":         p.errorDomain == "",
		"app":                  p.app == "",
		"store":                !p.store,
		"cache":                !p.cache,
		"cache_module":         p.cacheModule == "",
		"config":               p.config == "",
		"rust_repository":      p.rustRepositoryModule == "crate::repository",
		"rust_database":        p.rustDatabase == "postgres",
		"rust_cdn":             !p.rustCDN,
	} {
		if !ok {
			t.Errorf("default of %s is wrong: %+v", name, p)
		}
	}
	// An empty package_suffix takes the default; an empty Rust module too.
	if p, _ := parseParams(goOK + ",package_suffix="); p == nil || p.validate() != nil || p.packageSuffix != "svc" {
		t.Errorf("empty package_suffix: %+v", p)
	}
	if p, _ := parseParams("lang=rust,rust_database=,rust_proto_module="); p == nil || p.validate() != nil ||
		p.rustDatabase != "postgres" || p.rustProtoModule != "crate::pb" {
		t.Errorf("empty Rust parameters: %+v", p)
	}
}

// TestRefusals: each refusal of testdata/_baseline/refusals.txt that needs no
// graph, with its exact text, and the order they come in.
func TestRefusals(t *testing.T) {
	baseline, err := os.ReadFile("testdata/_baseline/refusals.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, param, want string }{
		{"cache without store (go)", goOK + ",cache=true", "service: cache=true requires store=true: the generated cache wiring wraps protoc-gen-store's repositories, which only store=true servers persist through; a handler-model server (the default) reads through whatever its handlers call, so cache there, or add store=true"},
		{"cache without store (rust)", "lang=rust,cache=true", "service: cache=true requires store=true: the generated cache wiring wraps protoc-gen-store's repositories, which only store=true servers persist through; a handler-model server (the default) reads through whatever its handlers call, so cache there, or add store=true"},
		{"lang c", goOK + ",lang=c", `service: unsupported lang "c" (use go or rust)`},
		{"app without store", goOK + ",app=acme", "service: app=acme needs store=true for Go: the Go application shell opens the database and builds every server over protoc-gen-store's repositories; add store=true, or build the handler-model servers (New<S>Server over <S>Handlers) into a process of your own"},
		{"store without repository_module", "go_module=example.com/gen/service,store=true", "service: the repository_module opt is required: the Go import path of protoc-gen-store's repository output (its go_module opt, e.g. repository_module=github.com/me/gen/repository); store=true servers persist through the repositories under it"},
		{"no go_module", "", "service: the go_module opt is required: the Go import path of this plugin's out directory (e.g. go_module=github.com/me/gen/service), which the generated servers import servicex by"},
		{"unknown parameter", goOK + ",bogus=1", "no such flag -bogus"},
		{"rust_database", "lang=rust,store=true,rust_database=oracle", "service: rust_database=oracle: want postgres, mysql, sqlite or d1"},
	} {
		if got := refusal(c.param); got != c.want {
			t.Errorf("%s: %q gives\n  %q\nwant\n  %q", c.name, c.param, got, c.want)
		}
		if !strings.Contains(string(baseline), "--service_out: "+c.want+"\n") {
			t.Errorf("%s: the text is not in _baseline/refusals.txt", c.name)
		}
	}
}

// TestOrder: the first refusal is the one the old plugin gave.
func TestOrder(t *testing.T) {
	for _, c := range []struct{ param, want string }{
		// The config is read before everything else that validate checks.
		{"config=nosuch.yaml,lang=c,cache=true", "service: read config nosuch.yaml: open nosuch.yaml: no such file or directory"},
		// The cache check comes before the language, and the language before Go's.
		{"lang=c,cache=true", "service: cache=true requires"},
		{"lang=c", "service: unsupported lang"},
		{"app=acme", "service: app=acme needs store=true"},
		{"cache=true,store=true", "service: cache=true needs the cache_module opt"},
		{"cache=true,store=true,cache_module=x/y", "service: the go_module opt is required"},
		// An unknown parameter is refused as it is read, before any validation.
		{"lang=c,bogus=1", "no such flag -bogus"},
		{"bogus=1,other=2", "no such flag -bogus"},
		// A boolean that is not one is flag's "parse error"; a bare one too.
		{goOK + ",gateway=maybe", "parse error"},
		{goOK + ",store", "parse error"},
		// Rust: the database, then the module paths.
		{"lang=rust,store=true,rust_database=x,rust_proto_module=a::", "service: rust_database=x"},
		{"lang=rust,rust_proto_module=a::", `service: invalid Rust module path "a::"`},
	} {
		if got := refusal(c.param); !strings.HasPrefix(got, c.want) {
			t.Errorf("%q gives %q, want it to start with %q", c.param, got, c.want)
		}
	}
}

// TestEmptyName: a parameter with no name is skipped, as the old plugin's parameter
// reader skipped it ("=x" and ","), so it never reaches the flag set.
func TestEmptyName(t *testing.T) {
	if got := refusal(goOK + ",=x,,=,=lang=c"); got != "" {
		t.Errorf("empty names refused: %q", got)
	}
}

// TestAccepted: what is parsed and kept, or accepted with no effect yet.
func TestAccepted(t *testing.T) {
	// strict= with no value is accepted (TestStrictRefused has the rest).
	// protoc-gen-go's parameters never reach the flag set: gonames
	// reads and checks them (internal/goseam), so even a bad paths= is
	// accepted here. config= is read by validate, so it names a file here.
	p, err := parseParams(goOK + ",strict=,config=testdata/_baseline/refusals.txt,paths=bogus,Mx.proto=a.b/c,module=m,,apilevelMx.proto=API_OPEN")
	if err != nil {
		t.Fatal(err)
	}
	// A text file is no YAML of the config: the refusal is the old plugin's.
	if err := p.validate(); err == nil || !strings.HasPrefix(err.Error(), "service: parse config testdata/_baseline/refusals.txt: ") {
		t.Fatalf("a config that is not YAML: %v", err)
	}
	p.config, p.cfg = "", nil
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
}

// TestStrictRefused: any non-empty strict= is refused with one text, the
// first bad parameter being the one reported; an empty one is accepted.
func TestStrictRefused(t *testing.T) {
	for _, v := range []string{"ref:error", "nonsense:what", "x"} {
		want := "service: strict=" + v + ": the schema rules of strict= are not available in the kiln port yet; remove the strict parameter"
		if got := refusal(goOK + ",strict=" + v); got != want {
			t.Errorf("strict=%s: %q", v, got)
		}
	}
	if got := refusal(goOK + ",strict=,bogus=1"); got != "no such flag -bogus" {
		t.Errorf("empty strict, then a bad one: %q", got)
	}
	// The same refusal reaches the response of a run.
	if got := serve(t, goOK+",strict=x"); !strings.HasPrefix(got, "service: strict=x: the schema rules") {
		t.Errorf("served: %q", got)
	}
	if got := refusal("strict=x,bogus=1"); !strings.Contains(got, "strict=x") {
		t.Errorf("strict first: %q", got)
	}
}
