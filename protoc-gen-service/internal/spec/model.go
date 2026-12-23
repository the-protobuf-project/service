// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package spec decides what protoc-gen-service generates. It classifies every
// method of every service as one of the AIP standard methods it can serve over
// a generated repository, or as custom; it resolves each resource; and it
// collects the event declarations, the error reasons and the store adapters.
// The generators render what this package decided and decide nothing
// themselves.
//
// The model is built from kiln's graph and facts (internal/graph), the
// service.v1 options of the nodes (internal/opts) and the Go names of
// protoc-gen-go (internal/goseam). It holds elements of the request as
// Message, Field, Enum and EnumValue (elements.go), where the old model held
// protogen's. What the store's layout decides (the repositories of the
// resources) is filled in only when Options.Layout is set; see internal/layout.
//
// Dump writes the model as canonical text.
package spec

// Kind is the AIP standard method a method is, or Custom.
type Kind int

// The method kinds.
const (
	Custom   Kind = iota
	Get           // AIP-131
	List          // AIP-132
	Create        // AIP-133
	Update        // AIP-134
	Delete        // AIP-135
	Undelete      // AIP-164
	Purge         // AIP-164 (single-resource purge)
)

var kindNames = map[Kind]string{
	Custom: "Custom", Get: "Get", List: "List", Create: "Create",
	Update: "Update", Delete: "Delete", Undelete: "Undelete", Purge: "Purge",
}

func (k Kind) String() string { return kindNames[k] }

// Model is everything one plugin run generates.
type Model struct {
	// Packages are the proto packages with something to generate, sorted by
	// proto package.
	Packages []*Package
	// Repositories are every repository package protoc-gen-store wrote for
	// the run, by import path: what an application opens on one connection,
	// whether or not a generated server persists through it. Empty without
	// Options.Layout.
	Repositories []GoPkg
	// Warnings are methods that look standard but could not be generated,
	// with the reason; the plugin prints them and leaves those methods to
	// the consumer.
	Warnings []string
}

// Package is one proto package: one generated Go package of servers.
type Package struct {
	// Feeds are the resources of the package opted into the change feed;
	// Errors its error_domain enums; Adapters its store records.
	Feeds    []*Resource
	Errors   []*ErrorEnum
	Adapters []*Adapter

	ProtoPackage string // "protobuf.rfc4519.organization.v1"
	// Dir is the output directory, relative to the plugin's out:
	// the proto package as a path plus the Go package name, like
	// protoc-gen-mcp's package_suffix layout.
	Dir       string
	GoPackage string // "organizationv1svc"
	Services  []*Service
}

// Service is one generated server.
type Service struct {
	Proto  *ServiceDecl
	GoName string // "Organizations"
	// FullName is the gRPC service name ("protobuf.rfc4519.organization.v1.Organizations").
	FullName string
	// Grpc, Gateway and MCP are where the service's bindings live.
	Grpc    GoPkg
	Gateway *GoPkg // nil when the service has no HTTP rules or gateway=false
	MCP     *GoPkg // nil when mcp=false
	// Domain is the default google.rpc.ErrorInfo domain.
	Domain string
	// EventSource is the default CloudEvents source.
	EventSource string

	Resources []*Resource
	Methods   []*Method
}

// Standard reports whether s generates any standard method.
func (s *Service) Standard() bool {
	for _, m := range s.Methods {
		if m.Kind != Custom {
			return true
		}
	}
	return false
}

// Has reports whether s serves kind k for r.
func (s *Service) Has(r *Resource, k Kind) bool {
	for _, m := range s.Methods {
		if m.Kind == k && m.Resource == r {
			return true
		}
	}
	return false
}

// GoPkg is a Go package the generated code imports.
type GoPkg struct {
	Path string
	Name string
}

// Bindings are the Go package path templates of a proto package's gRPC,
// gateway and MCP bindings. A template may use {import_path} (the messages'
// Go import path), {package} (their Go package name) and {proto_dir} (the
// directory of the proto file declaring the service).
type Bindings struct {
	Grpc    string
	Gateway string
	MCP     string
}
