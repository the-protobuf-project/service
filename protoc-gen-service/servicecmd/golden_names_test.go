// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// TestGoldenNamesAgreeWithSeam is the proof against the baseline: every
// import path, package name and identifier that the committed goldens of the
// old plugin take from a proto file of their request is one the seam gives for
// it. It reads the goldens and never writes them.
//
// The goldens are parsed with go/parser. For each (case, file):
//   - an import path that is the Go package of a file of the request must be
//     imported unaliased, and the package name the seam gives it must be the
//     one the file selects from;
//   - every pkg.Name selected from such a package must be a message, enum,
//     enum value (or alias), extension, oneof wrapper or file descriptor the
//     seam names, or derived from a service or method name by one of the
//     serviceRules (golden_names_rules_test.go);
//   - every key of a composite literal of a message or oneof wrapper, and
//     every field or GetXxx selected on a variable attributed to a message
//     (golden_names_vars_test.go), must be a field the seam names.
func TestGoldenNamesAgreeWithSeam(t *testing.T) {
	total := &stats{why: map[string]int{}}
	cases, mechanisms := 0, map[string][]string{}
	for _, c := range plugintest.Cases(t, "testdata") {
		goldens := goGoldens(t, c.Golden)
		if len(goldens) == 0 {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			cat := buildCatalog(t, c)
			cases++
			used := map[string]bool{}
			for _, path := range goldens {
				src, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				for _, p := range checkGolden(t, cat, total, strings.TrimPrefix(path, c.Golden+"/"), src) {
					for _, f := range cat.pathFiles[p] {
						used[mechanismOf(c.Param, f)] = true
					}
				}
			}
			for _, m := range sortedKeys(used) {
				mechanisms[m] = append(mechanisms[m], c.Name)
			}
		})
	}
	t.Logf("%d cases, %d golden Go files, %d imports of a request's packages, %d identifiers selected, %d literal keys and field selections, %d getters, %d GetXxx selectors left unattributed (most are not on messages: os.Getenv, cache.Get)",
		cases, total.files, total.imports, total.selectors, total.literalKeys, total.getters, total.unattributed)
	t.Logf("explained by: %v", sortedCounts(total.why))
	for _, m := range sortedKeys(mechanisms) {
		t.Logf("%s: %d cases: %s", m, len(mechanisms[m]), strings.Join(mechanisms[m], " "))
	}
	if n := len(mechanisms["M<file>=path"]); n != 11 {
		t.Errorf("%d cases with M<file>= parameters have Go goldens, want 11", n)
	}
	if len(mechanisms["go_package"]) == 0 || cases == 0 {
		t.Errorf("no case takes a package from go_package: %v", mechanisms)
	}
}

// goGoldens lists the .go files of a golden directory.
func goGoldens(t *testing.T, dir string) []string {
	var out []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
			out = append(out, path)
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return out
}

// mechanismOf names how the Go package of the proto file is said in the
// parameter: an M<file>= parameter, which takes precedence, or else the
// file's go_package. (No case of testdata gives module= or paths=: the unit
// tests of seam_go_paths_test.go do.)
func mechanismOf(param, file string) string {
	for _, p := range strings.Split(param, ",") {
		if strings.HasPrefix(p, "M"+file+"=") {
			return "M<file>=path"
		}
	}
	return "go_package"
}

func sortedKeys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedCounts(m map[string]int) string {
	var out []string
	for _, k := range sortedKeys(m) {
		out = append(out, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return strings.Join(out, "; ")
}
