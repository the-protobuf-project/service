// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package banner writes the header of a generated file, through kiln's
// abi/go/header, in the smallest form that is the same under kiln, protoc and
// buf: the tool, the plugin's version, the compiler as "kiln", the source
// files and one note. It carries nothing that differs between them, such as
// kiln's own version or protoc's.
//
// The wording of the header is not decided: this is the one place to change
// it. A test compares the bytes of generated files below it only.
package banner

import (
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/header"
)

// Style is the comment syntax of a file.
type Style string

// The comment styles of the files the plugin generates.
const (
	Go   Style = "//" // Go sources
	Rust Style = "//" // Rust sources
	TOML Style = "#"  // TOML files
)

// Render is the header of one generated file: sources are the proto files it
// comes from, version the plugin's, note one line about the file. The result
// has no final newline. The tool is the one header.SetTool names.
func Render(style Style, version string, sources []string, note string) string {
	in := header.Info{
		PluginVersion: version,
		Compiler:      "kiln",
		Source:        strings.Join(sources, ", "),
	}
	if note != "" {
		in.Notes = []string{note}
	}
	return header.Render(string(style), in)
}
