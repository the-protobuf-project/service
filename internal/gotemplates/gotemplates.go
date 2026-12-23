// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package gotemplates holds the templates of the Go files protoc-gen-service
// generates. The old plugin (plugin/generator) and the kiln port
// (protoc-gen-service/internal/gogen) both render from it, so one copy of
// every template is the specification of both.
package gotemplates

import "embed"

// FS holds every template, at the root: "server.go.tmpl", "errors.md.tmpl".
//
//go:embed *.tmpl
var FS embed.FS
