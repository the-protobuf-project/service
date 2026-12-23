// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Command protoc-gen-service is a kiln plugin that generates the AIP
// standard-method service layer over protoc-gen-store's generated
// repositories. This is the old install path of protoc-gen-service/, kept so
// `go install` keeps working there; both run the same code.
package main

import "github.com/the-protobuf-project/service/protoc-gen-service/servicecmd"

// version is set by -ldflags "-X main.version=..." at release.
var version = ""

func main() { servicecmd.Main(version) }
