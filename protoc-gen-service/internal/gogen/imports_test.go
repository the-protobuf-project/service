// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import (
	"slices"
	"strings"
	"testing"
)

// TestDeclaredName: the package name an import path declares by convention.
func TestDeclaredName(t *testing.T) {
	for path, want := range map[string]string{
		"context":                                  "context",
		"github.com/knadh/koanf/v2":                "koanf",
		"github.com/acme/telemetry/telemetry-go":   "telemetry",
		"github.com/the-protobuf-project/x/vendor": "vendor",
		"example.com/v":                            "v",
	} {
		if got := declaredName(path); got != want {
			t.Errorf("declaredName(%q) = %q, want %q", path, got, want)
		}
	}
}

// TestImportLines: the standard library first, a blank line, then the rest,
// each sorted; a blank import has no name; two imports declaring one name are
// refused.
func TestImportLines(t *testing.T) {
	im := &imports{byPath: map[string]string{}}
	im.std("context", "errors")
	im.use("google.golang.org/grpc", "grpc")
	im.use("example.com/a/b", "b")
	im.use("example.com/side/effect", "_")
	got, err := im.lines("f.go")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"\"context\"", "\"errors\"", "_ \"example.com/side/effect\"", "", "\"example.com/a/b\"", "\"google.golang.org/grpc\""}
	if !slices.Equal(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
	im.use("example.com/other/b", "b")
	if _, err := im.lines("f.go"); err == nil || !strings.Contains(err.Error(), "both named b") {
		t.Errorf("two imports named b: %v", err)
	}
}

// TestGoList: a Go literal of strings, nil-typed when empty.
func TestGoList(t *testing.T) {
	if got := goList(nil); got != "[]string(nil)" {
		t.Errorf("empty: %q", got)
	}
	if got := goList([]string{"a", "b\"c"}); got != `[]string{"a", "b\"c"}` {
		t.Errorf("two: %q", got)
	}
}

// TestHandlerSig: the function type of a handler follows the streaming shape.
func TestHandlerSig(t *testing.T) {
	for stream, want := range map[string]string{
		"":       "func(ctx context.Context, req *A) (*B, error)",
		"server": "func(req *A, stream grpc.ServerStreamingServer[B]) error",
		"client": "func(stream grpc.ClientStreamingServer[A, B]) error",
		"bidi":   "func(stream grpc.BidiStreamingServer[A, B]) error",
	} {
		if got := handlerSig(logicView{Req: "A", Resp: "B", Stream: stream}); got != want {
			t.Errorf("%q: %q, want %q", stream, got, want)
		}
	}
}

// TestNotPorted: the application shell and the cache wiring are refused.
func TestNotPorted(t *testing.T) {
	for _, in := range []Input{{App: "acme"}, {Cache: true}} {
		if err := Generate(in); err != ErrNotPorted {
			t.Errorf("Generate(%+v) = %v, want ErrNotPorted", in, err)
		}
	}
}
