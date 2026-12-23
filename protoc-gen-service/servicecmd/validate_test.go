// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import "testing"

// TestValidModule: a Rust module path is identifiers joined by "::", an
// identifier starting with a letter or "_" and going on with those and digits.
func TestValidModule(t *testing.T) {
	for s, want := range map[string]bool{
		"crate::pb":      true,
		"grpc::servicex": true,
		"a":              true,
		"_a1::B_2":       true,
		"":               false,
		"a::":            false,
		"::a":            false,
		"a::::b":         false,
		"1a":             false,
		"a::2b":          false,
		"a-b":            false,
		"a b":            false,
		"a.b":            false,
		"é":              false,
	} {
		if got := validModule(s); got != want {
			t.Errorf("validModule(%q) = %v, want %v", s, got, want)
		}
	}
}
