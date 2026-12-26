// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package servicecmd is the program protoc-gen-service, as a package: what
// both of its main packages run, so `go install` works at
// github.com/the-protobuf-project/service/protoc-gen-service and at the old
// path .../plugin/cmd/protoc-gen-service. A main package cannot be imported;
// each is a shim that calls [Main].
//
// It is not an API: it exists for those two shims, and may change with any
// release.
//
// The plugin is a kiln plugin, an ordinary protoc plugin, so kiln, protoc and
// buf all run it:
//
//	kiln --emit=service=gen -C service.go_module=example.com/gen/service
//	protoc --service_out=gen --service_opt=go_module=example.com/gen/service api.proto
//
// It generates the AIP standard-method service layer over protoc-gen-store's
// generated repositories: one gRPC server per service, a hooks interface for
// the business logic around each standard method, the registration of every
// server with runtime-go's HybridServer, and the CloudEvents types resources
// declare, in Go and in Rust.
//
// Under kiln the API graph and the facts come with the request. Under protoc
// and buf the plugin runs kiln to get them, so kiln must be installed.
package servicecmd

import (
	"fmt"
	"os"

	"github.com/the-protobuf-project/kiln/abi/go/header"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// credit is the last line of the header of every generated file.
const credit = "service — https://github.com/the-protobuf-project/service"

// options are the editions the plugin supports. The zero value is proto2 to
// edition 2024.
var options = plugin.Options{}

// init sets up the header of the generated files. It runs in tests too, where
// the program is the test binary, so the header names the plugin.
func init() {
	header.SetTool("protoc-gen-service")
	header.SetProject(credit)
}

// Main runs the plugin: it answers -version and --version, and otherwise
// serves the request kiln, protoc or buf sends. v is the main package's
// version, which a release sets with -ldflags "-X main.version=..." (empty
// when none was set).
func Main(v string) {
	version = v
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Printf("protoc-gen-service %s\n", resolveVersion())
		return
	}
	options.Run(generate)
}
