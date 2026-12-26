// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph_test

import (
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// unverified is what the IR says of every field of the protos of
// testdata/_features, by field: kiln#70. The files differ in syntax and
// edition, and the answer follows the element, not the file.
var unverified = map[string]map[string]bool{
	// An edition 2023 file with no file-level feature: UTF-8 is verified, and
	// one field says otherwise.
	"edition2023.proto": {
		"feat.v1.M.plain":      false,
		"feat.v1.M.unverified": true,
		"feat.v1.M.implicit":   false,
		"feat.v1.M.expanded":   false,
		"feat.v1.M.delimited":  false,
	},
	// features.utf8_validation = NONE on the file; one field verifies again.
	// A map is true when its keys or its values are unchecked strings.
	"edition2023_none.proto": {
		"feat.v1.N.name":    true,
		"feat.v1.N.checked": false,
		"feat.v1.N.tags":    true,
		"feat.v1.N.count":   false,
		"feat.v1.N.labels":  true,
		"feat.v1.N.counts":  true,
		"feat.v1.N.by_id":   true,
	},
	// proto2: every string, whether optional, required, repeated or in a map.
	"proto2.proto": {
		"feat.v1.P2.name":   true,
		"feat.v1.P2.code":   true,
		"feat.v1.P2.tags":   true,
		"feat.v1.P2.count":  false,
		"feat.v1.P2.labels": true,
	},
	// proto3: strings are verified.
	"proto3.proto": {
		"feat.v1.P3.name":   false,
		"feat.v1.P3.note":   false,
		"feat.v1.P3.tags":   false,
		"feat.v1.P3.count":  false,
		"feat.v1.P3.labels": false,
		"feat.v1.P3.counts": false,
	},
}

// TestUnverified: graph.Unverified answers from the IR for every field of the
// four files, and the table above names each field of the IR, no more.
func TestUnverified(t *testing.T) {
	req := plugintest.Request(t, "../../testdata/_features", "")
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		for file, want := range unverified {
			f, err := gr.File(file)
			if err != nil || f == nil {
				t.Errorf("File(%s) = %v, %v", file, f, err)
				continue
			}
			seen := 0
			for _, m := range f.Messages {
				for i := range m.Fields {
					fld := &m.Fields[i]
					w, ok := want[fld.Name]
					if !ok {
						t.Errorf("%s: field %s is not in the table", file, fld.Name)
						continue
					}
					seen++
					if got := graph.Unverified(fld); got != w {
						t.Errorf("%s: Unverified(%s: %s/%s) = %v, want %v", file, fld.Name, fld.Type, fld.Cardinality, got, w)
					}
				}
			}
			if seen != len(want) {
				t.Errorf("%s: the IR has %d of the %d fields of the table", file, seen, len(want))
			}
		}
		if graph.Unverified(nil) {
			t.Error("Unverified(nil) = true")
		}
		return nil
	})
}
