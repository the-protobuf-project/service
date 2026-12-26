// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// run is what a generator gets: the validated parameters, the graph read a
// file at a time, and the run itself for what it writes.
type run struct {
	params *params
	graph  *graph.Graph
	gen    *plugin.Gen
	// goNames are protoc-gen-go's names (internal/goseam). For lang=rust the
	// import paths are synthetic: a Rust generator asks for names only.
	goNames *goseam.Names
	// model is what the generators render: the classification of every
	// service, resource, event, error and adapter (internal/spec).
	model *spec.Model
	// out writes the files, and holds the refusal of module= (module.go).
	out *writer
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
