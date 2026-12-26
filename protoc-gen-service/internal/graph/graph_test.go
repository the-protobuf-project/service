// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

const (
	optionsAll = "../../testdata/options_all"
	descriptor = "google/protobuf/descriptor.proto"
	timestamp  = "google/protobuf/timestamp.proto"
	tenant     = "tenancy/v1/tenant.proto"
)

// run runs f on the request kiln makes for the case dir (its proto
// directory, with its params), as a plugin run. kiln must be installed.
func run(t *testing.T, dir string, f func(*plugin.Gen) error) {
	t.Helper()
	param, _ := os.ReadFile(filepath.Join(dir, "params"))
	req := plugintest.Request(t, filepath.Join(dir, "proto"), string(param))
	plugintest.Generate(t, plugin.Options{}, req, f)
}

// TestFileMatchesWhole: what the graph decodes of every file of the request,
// imported ones too, is what g.IR() and g.Facts() decode of the whole of it.
func TestFileMatchesWhole(t *testing.T) {
	run(t, optionsAll, func(g *plugin.Gen) error {
		whole, err := g.IR()
		if err != nil {
			return err
		}
		facts, err := g.Facts()
		if err != nil {
			return err
		}
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		for _, fd := range g.Request.GetProtoFile() {
			path := fd.GetName()
			one, err := gr.File(path)
			if err != nil {
				return err
			}
			if !reflect.DeepEqual(one, whole.File(path)) {
				t.Errorf("%s: File differs from IR", path)
			}
			fs, err := gr.Facts(path)
			if err != nil {
				return err
			}
			var want []factsv1.Node
			for _, n := range facts.Nodes {
				if n.File == path {
					want = append(want, n)
				}
			}
			if !reflect.DeepEqual(fs.Nodes, want) && len(fs.Nodes)+len(want) > 0 {
				t.Errorf("%s: Facts has %d nodes, the whole facts %d", path, len(fs.Nodes), len(want))
			}
		}
		return nil
	})
}

// TestLookupFollowsTypeIntoFile: a type declared in another file is found by
// its full name, and only the file that declares it is decoded.
func TestLookupFollowsTypeIntoFile(t *testing.T) {
	run(t, optionsAll, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		if d := gr.Decoded(); len(d) != 0 {
			t.Errorf("New decoded %v", d)
		}
		m, ok, err := gr.Message("google.protobuf.Timestamp")
		if err != nil || !ok || m.File != timestamp || m.Node.Name != "google.protobuf.Timestamp" {
			t.Errorf("Message(Timestamp) = %+v, %v, %v", m, ok, err)
		}
		if d := gr.Decoded(); !slices.Equal(d, []string{timestamp}) {
			t.Errorf("after one lookup, decoded %v, want only %s", d, timestamp)
		}
		// A nested enum, a message of another generated file, and a name no
		// file declares.
		e, ok, err := gr.Enum("service.v1.AdapterOptions.Role")
		if err != nil || !ok || e.File != "service/v1/service.proto" {
			t.Errorf("Enum(AdapterOptions.Role) = %+v, %v, %v", e, ok, err)
		}
		if _, ok, err := gr.Message("no.such.Message"); ok || err != nil {
			t.Errorf("Message(no.such.Message) = %v, %v", ok, err)
		}
		if d := gr.Decoded(); slices.Contains(d, descriptor) {
			t.Errorf("%s was decoded: %v", descriptor, d)
		}
		return nil
	})
}
