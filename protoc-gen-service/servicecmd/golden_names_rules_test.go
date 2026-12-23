// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

// serviceRule derives a name from a service's Go name (the seam's Service).
// The plugins that write them put their code in the package of the proto file
// (grpc_package, gateway_package and mcp_package default to {import_path}), so
// a generated file selects them from the same import as the messages. Only
// the rules the goldens use are here; the test fails on a name that none of
// these and none of the seam's methods explains.
type serviceRule struct {
	label string
	name  func(service string) string
}

var serviceRules = []serviceRule{
	{"protoc-gen-go-grpc: <S>Server", func(s string) string { return s + "Server" }},
	{"protoc-gen-go-grpc: Unimplemented<S>Server", func(s string) string { return "Unimplemented" + s + "Server" }},
	{"protoc-gen-go-grpc: Register<S>Server", func(s string) string { return "Register" + s + "Server" }},
	{"protoc-gen-grpc-gateway: Register<S>HandlerFromEndpoint", func(s string) string { return "Register" + s + "HandlerFromEndpoint" }},
	{"protoc-gen-mcp: Serve<S>MCP", func(s string) string { return "Serve" + s + "MCP" }},
}
