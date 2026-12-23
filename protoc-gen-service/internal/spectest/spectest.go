// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package spectest is the proof that the model of this plugin is the model of
// the old one: it builds the model of every case of testdata, under kiln,
// and compares its dump (spec.Dump) with the one the old plugin's model made
// (testdata/_baseline/spec/CASE.txt, made by testdata/_baseline/specdump).
//
// A case without store=true is compared whole. A case with it is compared
// without its section "repositories", which is the layout of protoc-gen-store
// (internal/layout) and the oracle of P4: it is checked to be in the committed
// dump, and to be the only thing left out. With SPECTEST_OUT=DIR in the
// environment, the dump of each case is also written to DIR/CASE.txt.
package spectest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// Build builds the model of one run of the plugin, as the plugin does, and
// says whether the run has store=true. It builds it without a layout.
type Build func(g *plugin.Gen) (m *spec.Model, store bool, err error)

// Run checks every case of the testdata directory testdata, a path from the
// test's directory.
func Run(t *testing.T, testdata string, build Build) {
	cases := plugintest.Cases(t, testdata)
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(testdata, "_baseline", "spec", c.Name+".txt"))
			if err != nil {
				t.Fatalf("no dump of the old model: %v", err)
			}
			// A config= path is relative to the plugin's directory, which
			// holds testdata.
			param := strings.ReplaceAll(c.Param, "config=testdata/", "config="+testdata+"/")
			req := plugintest.Request(t, c.Protos, param, c.Imports)
			var got string
			var store bool
			plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
				m, s, err := build(g)
				if err != nil {
					return err
				}
				got, store = spec.Dump(m, false), s
				return nil
			})
			if dir := os.Getenv("SPECTEST_OUT"); dir != "" {
				if err := os.WriteFile(filepath.Join(dir, c.Name+".txt"), []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			has := strings.Contains(string(want), "\nrepositories: ")
			if has != store {
				t.Fatalf("store=%v, and the old dump has a repositories section: %v", store, has)
			}
			if diff := firstDiff(spec.WithoutRepositories(string(want)), got); diff != "" {
				t.Errorf("the model differs from the old one:\n%s", diff)
			}
		})
	}
	t.Logf("%d cases", len(cases))
}

// firstDiff describes the first lines where a and b differ, "" when equal.
func firstDiff(want, got string) string {
	if want == got {
		return ""
	}
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var a, b string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			b = g[i]
		}
		if a != b {
			return fmt.Sprintf("line %d:\n  old: %q\n  new: %q", i+1, a, b)
		}
	}
	return "differs"
}
