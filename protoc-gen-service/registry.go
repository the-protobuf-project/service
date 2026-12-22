// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// run is what a generator gets: the validated parameters, the graph read a
// file at a time, and the run itself for what it writes.
type run struct {
	params *params
	graph  *graph.Graph
	gen    *plugin.Gen
	// goNames are protoc-gen-go's names (seam_go.go), nil for lang=rust. Only
	// the Go generator asks for them.
	goNames *goNames
}

// SEAM(generators): the generators of each language, registered by the
// package that writes them (registerGenerator, from an init function). There
// is none yet: the kiln port is the skeleton, and generate says so.
var generators = map[string]func(*run) error{}

// registerGenerator adds the generator of lang.
func registerGenerator(lang string, f func(*run) error) { generators[lang] = f }

// generateLang runs the generator of the language of the parameters.
func generateLang(r *run) error {
	f, ok := generators[r.params.lang]
	if !ok {
		return fmt.Errorf("service: the kiln port has no generator for lang=%s yet", r.params.lang)
	}
	return f(r)
}
