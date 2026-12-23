// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/config"
)

func write(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "service.yaml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestNoConfig: an empty path is no config, and a nil config is empty.
func TestNoConfig(t *testing.T) {
	c, err := config.Load("")
	if c != nil || err != nil {
		t.Fatalf("Load(\"\") = %v, %v", c, err)
	}
	if _, ok := c.Rule("a.b"); ok || c.Layout() != nil {
		t.Error("a nil config is not empty")
	}
}

// TestRefusals: the texts of the old plugin for a file it cannot read or parse.
func TestRefusals(t *testing.T) {
	_, err := config.Load("nosuch.yaml")
	if err == nil || err.Error() != "service: read config nosuch.yaml: open nosuch.yaml: no such file or directory" {
		t.Errorf("a missing file: %v", err)
	}
	p := write(t, "bindings:\n  - match: a\n    nope: 1\n")
	if _, err := config.Load(p); err == nil || !strings.HasPrefix(err.Error(), "service: parse config "+p+": ") {
		t.Errorf("an unknown key of a binding: %v", err)
	}
	if _, err := config.Load(write(t, "")); err == nil || !strings.HasSuffix(err.Error(), ": EOF") {
		t.Errorf("an empty file: %v", err)
	}
}

// TestBindingsAndLayout: the bindings are decoded, first match wins, and the
// other keys are the layout's.
func TestBindingsAndLayout(t *testing.T) {
	c, err := config.Load(write(t, `strip_version: true
datasources:
  - match: "acme.**"
    database: acme
bindings:
  - match: "acme.booking.v1"
    grpc_package: "x/{package}"
  - match: "acme.**"
    grpc_package: "y/{package}"
    mcp_package: "z"
`))
	if err != nil {
		t.Fatal(err)
	}
	for pkg, want := range map[string]string{"acme.booking.v1": "x/{package}", "acme.calendar.v1": "y/{package}", "acme": "y/{package}", "acmeco.v1": ""} {
		if r, _ := c.Rule(pkg); r.GrpcPackage != want {
			t.Errorf("Rule(%s).GrpcPackage = %q, want %q", pkg, r.GrpcPackage, want)
		}
	}
	p := c.Layout()
	if p == nil || !p.StripVersion || len(p.Datasources) != 1 || p.Datasources[0].Database != "acme" || p.Datasources[0].Match != "acme.**" {
		t.Errorf("Layout = %+v", p)
	}
}

// TestNoLayout: a file of bindings only has an empty layout.
func TestNoLayout(t *testing.T) {
	c, err := config.Load(write(t, "bindings:\n  - match: a\n"))
	if err != nil || c.Layout() == nil || c.Layout().StripVersion || len(c.Layout().Datasources) != 0 {
		t.Errorf("Load = %v, %v", c, err)
	}
}

// TestLayoutRefusals: the layout keys are read strictly, as the old plugin and
// protoc-gen-store read them (testdata/_baseline/refusals.txt, "a layout file
// that does not parse"). The text of a key that is not known differs in the
// name of the Go type yaml prints: "generator.Config" before, "config.Config"
// now.
func TestLayoutRefusals(t *testing.T) {
	dir := "../../testdata/_baseline/refusals"
	for _, c := range []struct{ file, want string }{
		{"layout_badyaml", "yaml: line 1: did not find expected node content"},
		{"layout_unknownkey", "yaml: unmarshal errors:\n  line 1: field strip_versions not found in type config.Config"},
	} {
		p := filepath.Join(dir, c.file, "layout.yaml")
		_, err := config.Load(p)
		if want := "service: parse config " + p + ": " + c.want; err == nil || err.Error() != want {
			t.Errorf("%s: error %v, want %q", c.file, err, want)
		}
	}
	p := write(t, "datasources:\n  - match: a\n    schemas: b\n")
	if _, err := config.Load(p); err == nil || !strings.Contains(err.Error(), "field schemas not found in type layout.DatasourceRule") {
		t.Errorf("an unknown key of a rule: %v", err)
	}
}
