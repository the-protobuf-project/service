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

// TestModuleMatching: files that all start with module= are written without
// that prefix, as protoc-gen-go's framework wrote them, and there is no
// refusal. An empty module= is no module: the names stay whole.
func TestModuleMatching(t *testing.T) {
	req := plugintest.Request(t, "testdata/options_all/proto", goOK)
	all := serveRequest(t, req)
	if all.GetError() != "" || len(all.GetFile()) == 0 {
		t.Fatalf("without module=: %q, %d files", all.GetError(), len(all.GetFile()))
	}
	dir := all.GetFile()[0].GetName()
	dir = dir[:strings.Index(dir, "/")]
	for param, prefix := range map[string]string{goOK + ",module=" + dir: dir + "/", goOK + ",module=": ""} {
		resp := serveRequest(t, plugintest.Request(t, "testdata/options_all/proto", param))
		if resp.GetError() != "" || len(resp.GetFile()) != len(all.GetFile()) {
			t.Errorf("%q: %q, %d files", param, resp.GetError(), len(resp.GetFile()))
			continue
		}
		for i, f := range resp.GetFile() {
			if want := strings.TrimPrefix(all.GetFile()[i].GetName(), prefix); f.GetName() != want {
				t.Errorf("%q: file %d is %q, want %q", param, i, f.GetName(), want)
			}
		}
	}
}

// TestModuleRust: a lang=rust run always writes the root mod.rs, which no
// module= prefix covers, so the old plugin refused every module= for Rust,
// naming the first file outside it; so does this one.
func TestModuleRust(t *testing.T) {
	for module, bad := range map[string]string{"shapes/nested": "shapes/mod.rs", "shapes": "mod.rs"} {
		want := bad + `: generated file does not match prefix "` + module + `"`
		if got := serveRequest(t, plugintest.Request(t, "testdata/nested_rust/proto", "lang=rust,module="+module)); got.GetError() != want {
			t.Errorf("module=%s: error %q, want %q", module, got.GetError(), want)
		}
	}
}
