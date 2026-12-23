// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
)

// serveRequest runs the plugin in process on an encoded request, as kiln
// does: the Context comes with the request.
func serveRequest(t *testing.T, req []byte) *pluginpb.CodeGeneratorResponse {
	t.Helper()
	var out bytes.Buffer
	if err := options.Serve(bytes.NewReader(req), &out, generate); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// TestGolden holds the plugin to the golden tree of every case of testdata,
// below the header of each file (see belowHeader). The goldens are those of
// the old plugin and are never written by this test:
//
//   - a case with store=true must end with the error of internal/layout,
//     SEAM(P4), before any generator runs;
//   - a case of a language with no registered generator must end with the
//     registry's error (registry.go);
//   - any other case is generated twice in process, both runs must be the
//     same, and the files written must be the files of golden/, each the
//     same below its header.
//
// It covers a language the day its generator is registered, with no edit.
func TestGolden(t *testing.T) {
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			p, err := parseParams(c.Param)
			if err != nil {
				t.Fatal(err)
			}
			req := plugintest.Request(t, c.Protos, c.Param, c.Imports)
			_, registered := generators[p.lang]
			switch {
			case p.store:
				got := serveRequest(t, req).GetError()
				if !strings.Contains(got, layout.ErrSeam.Error()) {
					t.Errorf("error %q, want the error of internal/layout", got)
				}
			case !registered:
				got := serveRequest(t, req).GetError()
				if want := "no generator for lang=" + p.lang + " yet"; !strings.Contains(got, want) {
					t.Errorf("error %q, want it to say %q", got, want)
				}
			default:
				compareGolden(t, c.Golden, req)
			}
		})
	}
}

// compareGolden generates twice, requires the runs to be the same, and
// compares the files with the golden tree.
func compareGolden(t *testing.T, golden string, req []byte) {
	t.Helper()
	first, second := serveRequest(t, req), serveRequest(t, req)
	if first.GetError() != "" {
		t.Fatalf("the plugin failed: %s", first.GetError())
	}
	if !proto.Equal(first, second) {
		t.Fatal("the second run is not the same as the first")
	}
	got := map[string]string{}
	for _, f := range first.GetFile() {
		got[f.GetName()] = f.GetContent()
	}
	want := goldenFiles(t, golden)
	for name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("MISSING %s is in golden/ but not written", name)
		}
	}
	for name, content := range got {
		w, ok := want[name]
		if !ok {
			t.Errorf("EXTRA %s is written but not in golden/", name)
			continue
		}
		if a, b := belowHeader(w), belowHeader(content); a != b {
			t.Errorf("DIFF %s below the header:\n%s", name, firstDifference(a, b))
		}
	}
}
