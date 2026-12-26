// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"errors"
	"strings"
	"testing"
)

// TestRegisterGenerator: a generator registered for a language is the one
// generateLang runs, with the run it was given, and an unregistered language
// is refused. The registry is put back as it was.
func TestRegisterGenerator(t *testing.T) {
	saved := generators
	generators = map[string]func(*run) error{}
	t.Cleanup(func() { generators = saved })

	r := &run{params: &params{lang: "made-up"}}
	if err := generateLang(r); err == nil || !strings.Contains(err.Error(), "lang=made-up") {
		t.Fatalf("before registering: %v, want a refusal naming lang=made-up", err)
	}
	var got *run
	boom := errors.New("boom")
	registerGenerator("made-up", func(r *run) error { got = r; return boom })
	if err := generateLang(r); err != boom || got != r {
		t.Errorf("generateLang = %v with run %p, want boom with %p", err, got, r)
	}
	// Another language still has no generator.
	if err := generateLang(&run{params: &params{lang: "other"}}); err == nil || !strings.Contains(err.Error(), "lang=other") {
		t.Errorf("other language: %v", err)
	}
}
