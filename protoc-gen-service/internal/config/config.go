// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package config reads service.yaml, the file the config= parameter names.
//
// It holds two things. The bindings: the Go packages of the gRPC, gateway and
// MCP stubs of the proto packages that match, which the model reads. And the
// layout, protoc-gen-store's naming policy (strip_version, datasources, ...),
// which service repeats so that it names the repository packages as the
// store did. The layout is only kept here, undecoded, for internal/layout:
// what its keys mean is the store's.
//
//	strip_version: true
//	datasources:
//	  - match: "protobuf.**"
//	    database: rfc
//	    schema: "{leaf}"
//	bindings:
//	  - match: "protobuf.**"
//	    grpc_package: "buf.build/gen/go/acme/rfc/grpc/go/{proto_dir}/{package}grpc"
//	    gateway_package: "example.com/gen/rfc/{proto_dir}/{package}gw"
//	    mcp_package: "example.com/gen/rfc/{proto_dir}/{package}mcp"
package config

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is a loaded service.yaml.
type Config struct {
	// Bindings place the gRPC, gateway and MCP packages of matching proto
	// packages, first match wins; an unset template falls back to the plugin
	// parameter of the same name.
	Bindings []BindingRule

	// Layout is every other key of the file, as YAML, for internal/layout to
	// decode. It is nil when the file has no other key. Whether a key is
	// known is the layout's to say: this package does not check them.
	Layout []byte
}

// BindingRule is one bindings: entry.
type BindingRule struct {
	// Match is a proto package, or a prefix ending in ".**".
	Match          string `yaml:"match"`
	GrpcPackage    string `yaml:"grpc_package"`
	GatewayPackage string `yaml:"gateway_package"`
	MCPPackage     string `yaml:"mcp_package"`
}

// file is the shape of service.yaml: the keys this package knows, and the
// rest.
type file struct {
	Bindings []BindingRule        `yaml:"bindings"`
	Rest     map[string]yaml.Node `yaml:",inline"`
}

// Load reads the file at path. An empty path is no config: it returns nil and
// no error, and a nil *Config answers every method as an empty config does.
//
// The errors are the old plugin's: "service: read config PATH: ..." for a file
// that cannot be read, "service: parse config PATH: ..." for one that is not
// YAML of this shape (a key a binding does not have, for one).
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("service: read config %s: %w", path, err)
	}
	var f file
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("service: parse config %s: %w", path, err)
	}
	c := &Config{Bindings: f.Bindings}
	if len(f.Rest) > 0 {
		if c.Layout, err = yaml.Marshal(f.Rest); err != nil {
			return nil, fmt.Errorf("service: parse config %s: %w", path, err)
		}
	}
	return c, nil
}

// Rule is the first binding rule that matches the proto package pkg, and
// false when none does.
func (c *Config) Rule(pkg string) (BindingRule, bool) {
	if c == nil {
		return BindingRule{}, false
	}
	for _, r := range c.Bindings {
		if matches(r.Match, pkg) {
			return r, true
		}
	}
	return BindingRule{}, false
}

// LayoutYAML is the layout part of the file, nil without a config or a layout.
func (c *Config) LayoutYAML() []byte {
	if c == nil {
		return nil
	}
	return c.Layout
}

func matches(pattern, pkg string) bool {
	if prefix, ok := strings.CutSuffix(pattern, ".**"); ok {
		return pkg == prefix || strings.HasPrefix(pkg, prefix+".")
	}
	return pattern == pkg
}
