// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// TestNamingAgreesWithOldPlugin: for every pair the old plugin's naming answered in
// the baseline (testdata/_baseline/naming.json: every name the old plugin
// derived on every case), abi/go/naming gives the same answer. The names of
// packages, files, types, tables and columns depend on it.
func TestNamingAgreesWithOldPlugin(t *testing.T) {
	data, err := os.ReadFile("testdata/_baseline/naming.json")
	if err != nil {
		t.Fatal(err)
	}
	var baseline map[string][][2]string
	if err := json.Unmarshal(data, &baseline); err != nil {
		t.Fatal(err)
	}
	// the old plugin's function, and abi/go/naming's answer to the same question.
	funcs := map[string]func(string) string{
		"SnakeCase":  naming.Snake,
		"PascalGo":   naming.GoName,
		"Pluralize":  naming.Plural,
		"CamelFirst": naming.LowerFirst,
		"GoPackage":  naming.GoPackage,
	}
	if len(baseline) != len(funcs) {
		t.Errorf("the baseline has %d functions, this test knows %d", len(baseline), len(funcs))
	}
	var differ []string
	for name, f := range funcs {
		pairs := baseline[name]
		if len(pairs) == 0 {
			t.Errorf("%s: no pair in the baseline", name)
		}
		for _, p := range pairs {
			if got := f(p[0]); got != p[1] {
				differ = append(differ, fmt.Sprintf("%s(%q) = %q, baseline %q", name, p[0], got, p[1]))
			}
		}
		t.Logf("%-10s %5d pairs, %d differ", name, len(pairs), countPrefix(differ, name+"("))
	}
	if len(differ) > 0 {
		t.Errorf("%d names differ:\n%s", len(differ), strings.Join(differ, "\n"))
	}
}

func countPrefix(list []string, prefix string) int {
	n := 0
	for _, s := range list {
		if strings.HasPrefix(s, prefix) {
			n++
		}
	}
	return n
}
