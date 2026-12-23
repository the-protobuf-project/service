// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// TestModuleOf: the last module= wins, as in protoc-gen-go's flag set.
func TestModuleOf(t *testing.T) {
	for param, want := range map[string]string{
		"":                           "",
		goOK:                         "",
		goOK + ",module=a/b":         "a/b",
		"module=a,module=b":          "b",
		"module=,paths=import":       "",
		"module=a/b,Mx.proto=m;name": "a/b",
	} {
		if got := moduleOf(param); got != want {
			t.Errorf("moduleOf(%q) = %q, want %q", param, got, want)
		}
	}
}

// TestModuleRefusal: a generated file outside module= is refused, as the old
// plugin refused it, naming the first file in the order they are generated in.
func TestModuleRefusal(t *testing.T) {
	all := serveRequest(t, plugintest.Request(t, "testdata/options_all/proto", goOK))
	want := all.GetFile()[0].GetName() + `: generated file does not match prefix "some/other/prefix"`
	if got := serve(t, goOK+",module=some/other/prefix"); got != want {
		t.Errorf("error %q, want %q", got, want)
	}
}

// TestModuleMatching: files that all start with module= are written, and
// there is no refusal. An empty module= is no module.
func TestModuleMatching(t *testing.T) {
	req := plugintest.Request(t, "testdata/options_all/proto", goOK)
	all := serveRequest(t, req)
	if all.GetError() != "" || len(all.GetFile()) == 0 {
		t.Fatalf("without module=: %q, %d files", all.GetError(), len(all.GetFile()))
	}
	dir := all.GetFile()[0].GetName()
	dir = dir[:strings.Index(dir, "/")]
	for _, param := range []string{goOK + ",module=" + dir, goOK + ",module="} {
		resp := serveRequest(t, plugintest.Request(t, "testdata/options_all/proto", param))
		if resp.GetError() != "" || len(resp.GetFile()) != len(all.GetFile()) {
			t.Errorf("%q: %q, %d files", param, resp.GetError(), len(resp.GetFile()))
		}
	}
}
