// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"bytes"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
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
//   - a case of a language with no registered generator must end with the
//     registry's error (registry.go);
//   - any other case (store=true and app=acme ones too) is generated twice in
//     process, both runs must be the same, and the files written must be the
//     files of golden/, each the same below its header.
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
			if _, registered := generators[p.lang]; !registered {
				got := serveRequest(t, req).GetError()
				if want := "no generator for lang=" + p.lang + " yet"; !strings.Contains(got, want) {
					t.Errorf("error %q, want it to say %q", got, want)
				}
				return
			}
			for _, d := range goldenDiffs(t, c.Golden, req) {
				t.Error(d)
			}
		})
	}
}

// goldenDiffs generates twice, requires the runs to be the same, and lists
// how the files differ from the golden tree: none when they do not.
func goldenDiffs(t *testing.T, golden string, req []byte) []string {
	t.Helper()
	first, second := serveRequest(t, req), serveRequest(t, req)
	if first.GetError() != "" {
		return []string{"the plugin failed: " + first.GetError()}
	}
	if !proto.Equal(first, second) {
		return []string{"the second run is not the same as the first"}
	}
	var diffs []string
	got := map[string]string{}
	for _, f := range first.GetFile() {
		got[f.GetName()] = f.GetContent()
	}
	want := goldenFiles(t, golden)
	for name := range want {
		if _, ok := got[name]; !ok {
			diffs = append(diffs, "MISSING "+name+" is in golden/ but not written")
		}
	}
	for name, content := range got {
		w, ok := want[name]
		if !ok {
			diffs = append(diffs, "EXTRA "+name+" is written but not in golden/")
			continue
		}
		if a, b := belowHeader(w), belowHeader(content); a != b {
			diffs = append(diffs, "DIFF "+name+" below the header:\n"+firstDifference(a, b))
		}
	}
	sort.Strings(diffs)
	return diffs
}
