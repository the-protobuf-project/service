// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// SEAM(go-identifiers), OPEN DECISION.
//
// The generated Go code names protoc-gen-go's identifiers and import paths:
// the Go package of each proto file (go_package, M<file>=<path>, module=,
// paths=), the name of the Go type of each message and enum, the directory
// each file is written to. kiln's graph has none of it, and the old plugin
// took it from protoc-gen-go's own library. How the kiln port gets it is not decided: it may be
// a small local rule set, or a fact kiln gains. The one rule of this package
// is that nothing outside this file knows how
// protoc-gen-go spells a name.
//
// So the parameters protoc-gen-go owns are accepted and kept raw (GoParams),
// and everything the generators need from them is asked through GoNamer. A
// later package implements GoNamer and sets newGoNamer; until then it is nil
// and no generator is registered that could call it.

// RawParam is one parameter of protoc-gen-go as it was given.
type RawParam struct {
	// Pos is the index of the parameter in the comma-separated string, so a
	// later package can report the first bad parameter of the whole string, as
	// the old plugin did.
	Pos   int
	Name  string
	Value string
}

// GoParams are the parameters protoc-gen-go owns, in the order given: module,
// paths, annotate_code, default_api_level, M<file>, apilevelM<file>. Nothing
// here is checked yet: protoc-gen-go's texts ("unknown path type", "cannot use
// module= with paths=source_relative", and the rest) belong to the
// implementation of GoNamer.
type GoParams struct {
	Raw []RawParam
}

// isGoParam reports whether name is one protoc-gen-go owns.
func isGoParam(name string) bool {
	switch name {
	case "module", "paths", "annotate_code", "default_api_level":
		return true
	}
	return strings.HasPrefix(name, "M") || strings.HasPrefix(name, "apilevelM")
}

// GoNamer answers what the generators need of protoc-gen-go's naming.
type GoNamer interface {
	// ImportPath is the Go import path of the package protoc-gen-go writes
	// for the proto file at path, and its package name. It fails with
	// protoc-gen-go's text when there is none ("unable to determine Go import
	// path for ...").
	ImportPath(file string) (path, name string, err error)
	// Ident is the Go name of the message or enum with the proto full name
	// full, and the import path of its package.
	Ident(full string) (importPath, name string, err error)
	// OutputPath is the path, relative to the output directory, protoc-gen-go
	// writes the Go file of the proto file at path to (paths=, module=).
	OutputPath(file string) (string, error)
}

// newGoNamer builds the GoNamer of a run. SEAM(go-identifiers): nil until a
// later package sets it.
var newGoNamer func(raw GoParams, g *plugin.Gen) (GoNamer, error)
