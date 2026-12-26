// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import "testing"

func TestQ(t *testing.T) {
	for in, want := range map[string]string{
		"plain":   `"plain"`,
		"a\"b\\c": `"a\"b\\c"`,
		"l1\nl2":  `"l1\nl2"`,
		"\x01":    `"\u{1}"`,
	} {
		if got := q(in); got != want {
			t.Errorf("q(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestIdent(t *testing.T) {
	for in, want := range map[string]string{
		"BookAuthor": "book_author",
		"type":       "r#type",
		"Self":       "self_",
		"super":      "super_",
		"gen":        "r#gen",
		"v1":         "v1",
	} {
		if got := ident(in); got != want {
			t.Errorf("ident(%q) = %s, want %s", in, got, want)
		}
	}
}
