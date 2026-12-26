// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// generate validates the parameters and the graph kiln sent, and runs the
// generator of the language (registry.go).
//
// The graph and the facts are read a file at a time (internal/graph): the
// files to generate, and a file that is only imported when a type leads into
// it. g.IR() and g.Facts() would decode every dependency.
func generate(g *plugin.Gen) error {
	p, err := parseParams(g.Param())
	if err != nil {
		return err
	}
	if err := checkKiln(g); err != nil {
		return err
	}
	// The Go names come first, as the Go plugin framework's did: its refusals (a file with no
	// Go import path, a bad paths=) came before any of validate's.
	names, err := goseam.New(g, p.lang)
	if err != nil {
		return err
	}
	if err := p.validate(); err != nil {
		return err
	}
	gr, err := graph.New(g)
	if err != nil {
		return err
	}
	r := &run{params: p, graph: gr, gen: g, goNames: names, out: newWriter(g)}
	// The model comes before the language, as the old plugin built it before
	// it rendered anything: an error of a service.v1 option is the error of
	// the run, whichever generator there is.
	if r.model, err = buildModel(r); err != nil {
		return err
	}
	if err := generateLang(r); err != nil {
		return err
	}
	return r.out.check()
}
