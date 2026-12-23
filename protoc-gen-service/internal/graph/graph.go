// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package graph reads kiln's API graph and facts for protoc-gen-service, a
// file at a time.
//
// kiln sends the graph and the facts of every file of the request, most of
// them dependencies that the output never reads. Decoding all of it (g.IR(),
// g.Facts()) would cost every run the whole request, so a Graph decodes the
// files to generate when asked, and a file that is only imported the first
// time a lookup follows a type into it, once. Files are looked up through the
// request's descriptors, which are already in memory, and are never decoded
// to find where a name lives.
package graph

import (
	"fmt"
	"sort"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// Graph is kiln's graph of one request, decoded as it is read.
type Graph struct {
	g *plugin.Gen
	// files holds the graph of each file decoded so far, nil for a file kiln
	// has no graph of.
	files map[string]*irv1.File
	// facts is the facts of each file decoded so far, factIndex the same
	// nodes by name, built once per file.
	facts     map[string]*factsv1.Document
	factIndex map[string]map[factsv1.Name]*factsv1.Node
	// messages, enums and services are those of the decoded files, by full
	// name, with the file that declares them.
	messages map[string]Ref[irv1.Message]
	enums    map[string]Ref[irv1.Enum]
	services map[string]Ref[irv1.Service]
	// resources are those of the decoded files, by type (the first declared
	// wins) and by file and type.
	resources map[string]Ref[irv1.Resource]
	byFile    map[resourceKey]Ref[irv1.Resource]
	// declaredBy is the message that declares each resource of a message.
	declaredBy map[*irv1.Resource]Ref[irv1.Message]
}

// Ref is a node of the graph and the file that declares it.
type Ref[T any] struct {
	Node *T
	File string
}

// New returns the Graph of the request g, after checking that kiln sent the
// graph and the facts in the formats this plugin reads. It decodes nothing.
func New(g *plugin.Gen) (*Graph, error) {
	if err := checkVersions(g); err != nil {
		return nil, err
	}
	return &Graph{
		g: g, files: map[string]*irv1.File{}, facts: map[string]*factsv1.Document{},
		factIndex: map[string]map[factsv1.Name]*factsv1.Node{},
		messages:  map[string]Ref[irv1.Message]{}, enums: map[string]Ref[irv1.Enum]{},
		services: map[string]Ref[irv1.Service]{}, resources: map[string]Ref[irv1.Resource]{},
		byFile: map[resourceKey]Ref[irv1.Resource]{}, declaredBy: map[*irv1.Resource]Ref[irv1.Message]{},
	}, nil
}

// File is the graph of the file at path, decoded the first time it is asked
// for. It is nil when kiln has none.
func (gr *Graph) File(path string) (*irv1.File, error) {
	if f, ok := gr.files[path]; ok {
		return f, nil
	}
	f, err := gr.g.IRFile(path)
	if err != nil {
		return nil, err
	}
	gr.files[path] = f
	if f != nil {
		gr.index(f)
	}
	return f, nil
}

// Generate is the graph of each file to generate, in the request's order.
func (gr *Graph) Generate() ([]*irv1.File, error) {
	var out []*irv1.File
	for _, fd := range gr.g.Generate {
		f, err := gr.File(fd.Path())
		if err != nil {
			return nil, err
		}
		if f == nil {
			return nil, fmt.Errorf("kiln sent no graph of %s", fd.Path())
		}
		out = append(out, f)
	}
	return out, nil
}

// Decoded lists the paths of the files whose graph has been decoded, sorted.
func (gr *Graph) Decoded() []string {
	var out []string
	for p := range gr.files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
