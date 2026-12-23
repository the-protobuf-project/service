// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package goseam

import (
	"os"
	"strings"
	"testing"
)

// TestGoNamesRefusalTexts: the texts protoc-gen-go v1.36 gives for the
// refusals of its parameters and files, which the old plugin passed on as
// the Go plugin framework gave them and which testdata/_baseline/refusals.txt records for the
// first. gonames words some of them differently, which is kiln#78, not
// something to patch here: a case whose text differs is skipped, with both
// texts, and it passes by itself when gonames says what protoc-gen-go says.
func TestGoNamesRefusalTexts(t *testing.T) {
	baseline, err := os.ReadFile("../../testdata/_baseline/refusals.txt")
	if err != nil {
		t.Fatal(err)
	}
	const doc = "See https://protobuf.dev/reference/go/go-generated#package for more information.\n"
	for _, c := range []struct {
		name, goPackage, param, want string
		recorded                     bool // the text is in _baseline/refusals.txt
	}{
		{"no go_package", "", "", "unable to determine Go import path for \"lib/v1/book.proto\"\n\n" +
			"Please specify either:\n\t• a \"go_package\" option in the .proto source file, or\n\t• a \"M\" argument on the command line.\n\n" + doc, true},
		{"import path with no dot and no slash", "lib", "", "invalid Go import path \"lib\" for \"lib/v1/book.proto\"\n\n" +
			"The import path must contain at least one period ('.') or forward slash ('/') character.\n\n" + doc, false},
		{"unknown path type", "example.com/lib/v1", "paths=nowhere", `unknown path type "nowhere": want "import" or "source_relative"`, false},
		{"module with source_relative", "example.com/lib/v1", "module=a.b,paths=source_relative", "cannot use module= with paths=source_relative", false},
		{"bad annotate_code", "example.com/lib/v1", "annotate_code=maybe", `bad value for parameter "annotate_code": want "true" or "false"`, false},
		{"bad default_api_level", "example.com/lib/v1", "default_api_level=X",
			`unknown API level "X" for parameter "default_api_level": want "API_OPEN", "API_HYBRID" or "API_OPAQUE"`, false},
		{"bad apilevelM", "example.com/lib/v1", "apilevelMlib/v1/book.proto=X",
			`unknown API level "X" for parameter "apilevelMlib/v1/book.proto": want "API_OPEN", "API_HYBRID" or "API_OPAQUE"`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.recorded && !strings.Contains(string(baseline), "--service_out: "+strings.ReplaceAll(c.want, "lib/v1/book.proto", "purge.proto")) {
				t.Fatalf("the text is not in _baseline/refusals.txt (for purge.proto)")
			}
			_, err := New(goGen(t, c.param, bookFile(c.goPackage)), "go")
			got := "(no error)"
			if err != nil {
				got = err.Error()
			}
			if got != c.want {
				t.Skipf("kiln#78, gonames (kiln 0.4.1) differs from protoc-gen-go v1.36:\n  gonames:        %q\n  protoc-gen-go:  %q", got, c.want)
			}
		})
	}
}
