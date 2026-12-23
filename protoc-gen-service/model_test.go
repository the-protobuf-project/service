// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spectest"
)

// modelOf is the model of a run without a layout: the request g with its
// parameters, validated and given their options as generate gives them.
func modelOf(g *plugin.Gen) (*spec.Model, bool, error) {
	p, err := parseParams(g.Param())
	if err != nil {
		return nil, false, err
	}
	names, err := goseam.New(g, p.lang)
	if err != nil {
		return nil, false, err
	}
	if err := p.validate(); err != nil {
		return nil, false, err
	}
	gr, err := graph.New(g)
	if err != nil {
		return nil, false, err
	}
	m, err := spec.Build(g, gr, names, p.modelOptions())
	return m, p.store, err
}

// TestModelIsTheOldModel: with the parameters of the plugin, the model of
// every case is the one the old plugin built (see spectest).
func TestModelIsTheOldModel(t *testing.T) {
	spectest.Run(t, "testdata", modelOf)
}
