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
	if _, ok := c.Rule("a.b"); ok || c.LayoutYAML() != nil {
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
// other keys are kept, undecoded, for the layout.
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
	got := string(c.LayoutYAML())
	if !strings.Contains(got, "strip_version: true") || !strings.Contains(got, "database: acme") || strings.Contains(got, "bindings") {
		t.Errorf("LayoutYAML = %q", got)
	}
}

// TestNoLayout: a file of bindings only has no layout.
func TestNoLayout(t *testing.T) {
	c, err := config.Load(write(t, "bindings:\n  - match: a\n"))
	if err != nil || c.LayoutYAML() != nil {
		t.Errorf("Load = %v, %v", c, err)
	}
}
