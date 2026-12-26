// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
)

// Facts is the facts of the file at path, decoded the first time it is asked
// for. It is nil when kiln has none.
func (gr *Graph) Facts(path string) (*factsv1.Document, error) {
	if d, ok := gr.facts[path]; ok {
		return d, nil
	}
	d, err := gr.g.FactsFile(path)
	if err != nil {
		return nil, err
	}
	gr.facts[path] = d
	return d, nil
}

// nodes is the nodes of the file at path by name, indexed once per file.
func (gr *Graph) nodes(path string) (map[factsv1.Name]*factsv1.Node, error) {
	if idx, ok := gr.factIndex[path]; ok {
		return idx, nil
	}
	d, err := gr.Facts(path)
	if err != nil {
		return nil, err
	}
	var idx map[factsv1.Name]*factsv1.Node
	if d != nil {
		idx = d.Index()
	}
	gr.factIndex[path] = idx
	return idx, nil
}

// Fact decodes the fact key of the node (kind, name) of the file at path into
// v, and reports whether the node has it.
func (gr *Graph) Fact(path, kind, name, key string, v any) (bool, error) {
	idx, err := gr.nodes(path)
	if err != nil {
		return false, err
	}
	n := idx[factsv1.Name{Kind: kind, Name: name, File: path}]
	if n == nil {
		return false, nil
	}
	f, ok := n.Facts[key]
	if !ok {
		return false, nil
	}
	if err := f.Decode(v); err != nil {
		return false, fmt.Errorf("%s %s of %s: fact %s: %w", kind, name, path, key, err)
	}
	return true, nil
}
