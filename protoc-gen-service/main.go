// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Command protoc-gen-service is a kiln plugin. It is an ordinary protoc
// plugin, so kiln, protoc and buf all run it:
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
package main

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

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Printf("protoc-gen-service %s\n", resolveVersion())
		return
	}
	options.Run(generate)
}
