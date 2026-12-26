// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package goseam is the one place that asks kiln's gonames for the names of
// protoc-gen-go: the Go package of each proto file, and the Go name of each
// message, enum, enum value, field, oneof, extension, service and method.
// Nothing else of this plugin knows how protoc-gen-go spells a name.
//
// Elements are asked for by their proto full names, as kiln's graph has them.
package goseam

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// The generated Go code names protoc-gen-go's identifiers and import paths:
// the Go package of each proto file (go_package, M<file>=<path>, module=,
// paths=), the Go name of each message, enum, field and service, the file each
// is written to. kiln's graph has none of it. The names come from kiln's
// gonames package (kiln#69), which gives those of protoc-gen-go v1.36.
//
// Generators name things by their proto full names, as the graph does
// ("acme.library.v1.Book", "acme.library.v1.Book.title"); every method
// fails when the request holds no such element.

// IsParam reports whether name is a parameter protoc-gen-go owns: module,
// paths, annotate_code, default_api_level, M<file> and apilevelM<file>. The
// plugin's flag set never sees them.
func IsParam(name string) bool {
	switch name {
	case "module", "paths", "annotate_code", "default_api_level":
		return true
	}
	return strings.HasPrefix(name, "M") || strings.HasPrefix(name, "apilevelM")
}

// Names answers what the generators need of protoc-gen-go's naming, for one
// run. For lang=rust the Go import path of a file with no go_package is a
// synthetic one (service.invalid/proto/<package path>), as the old plugin gave
// it: a Rust generator reads the Go names of services, methods and messages,
// and never the import path.
type Names struct {
	names *gonames.Names
	files *protoregistry.Files
}

// New builds the names of a run, once, and fails where protoc-gen-go fails: a
// file with no Go import path, a bad paths= or module=. The old plugin let
// the Go plugin framework do that for both languages before it read anything else, so this
// runs before validation. A Rust run needs no Go import path (the old plugin
// gave every file with no go_package a synthetic one), and its parameters are
// checked all the same.
func New(g *plugin.Gen, lang string) (*Names, error) {
	req := g.Request
	if lang == "rust" {
		req = withSyntheticGoPackages(req)
	}
	names, err := gonames.New(req)
	if err != nil {
		return nil, err
	}
	return &Names{names: names, files: g.Files}, nil
}

// withSyntheticGoPackages is a copy of req in which each file with no
// go_package has the one the old plugin gave it for lang=rust, so that the
// names of a Rust run can be checked. The files it does not change are shared.
func withSyntheticGoPackages(req *pluginpb.CodeGeneratorRequest) *pluginpb.CodeGeneratorRequest {
	out := &pluginpb.CodeGeneratorRequest{
		Parameter:      req.Parameter,
		FileToGenerate: req.FileToGenerate,
		ProtoFile:      make([]*descriptorpb.FileDescriptorProto, len(req.ProtoFile)),
	}
	for i, f := range req.ProtoFile {
		out.ProtoFile[i] = f
		if f.GetOptions().GetGoPackage() != "" {
			continue
		}
		f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
		if f.Options == nil {
			f.Options = &descriptorpb.FileOptions{}
		}
		pkg := strings.ReplaceAll(f.GetPackage(), ".", "/")
		if pkg == "" {
			pkg = "root"
		}
		f.Options.GoPackage = proto.String("service.invalid/proto/" + pkg)
		out.ProtoFile[i] = f
	}
	return out
}

// File is the import path and package name of the Go package of the proto
// file at path, and the name of its generated files.
func (n *Names) File(path string) (gonames.File, error) {
	f, ok := n.names.File(path)
	if !ok {
		return gonames.File{}, fmt.Errorf("service: the request holds no file %q", path)
	}
	return f, nil
}

// Output is the name protoc-gen-go writes the Go file of the proto file at
// path to, with ending ".pb.go" for its own: paths= and module= applied.
func (n *Names) Output(path, ending string) (string, error) {
	f, err := n.File(path)
	if err != nil {
		return "", err
	}
	return n.names.Output(f.FilenamePrefix + ending)
}
