// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// mirrors are the cases the edition cases re-spell (testdata/_baseline/EDITIONS).
var mirrors = []string{"proto2", "proto2_rust", "options_all", "options_all_rust"}

// TestEditionsResolveAsTheirMirror: every element of an edition case resolves
// as its namesake in the mirror, for each answer of kiln's IR (not the syntax,
// the file's comment or the raw options), json_format as it resolves.
func TestEditionsResolveAsTheirMirror(t *testing.T) {
	cases := map[string]plugintest.Case{}
	for _, c := range plugintest.Cases(t, "testdata") {
		cases[c.Name] = c
	}
	for _, ed := range []string{"2023", "2024"} {
		for _, mirror := range mirrors {
			name := "editions" + ed + "_" + mirror
			t.Run(name, func(t *testing.T) {
				got, gotJSON := load(t, cases[name])
				want, wantJSON := load(t, cases[mirror])
				for _, f := range got.Files {
					if m := want.File(f.Name); f.Syntax == "editions" && (m == nil || m.Syntax == "editions") {
						t.Fatalf("%s: the mirror %s must be proto2 or proto3", f.Name, mirror)
					}
				}
				// kiln 0.4.3 and 0.4.4 resolve json_format of a proto3 file as
				// legacy_best_effort, not allow (kiln issue draft, not yet filed):
				// leave only that member out for a proto3 mirror. Delete the
				// condition when kiln is fixed. The check from the descriptors
				// (wantJSON) is independent of kiln and still runs.
				skip := leftOut(want, got)
				if len(skip) > 0 {
					t.Logf("json_format of the IR is not compared for the proto3 files %v of the mirror: kiln resolves it as legacy_best_effort", slices.Sorted(maps.Keys(skip)))
					//")
				}
				w, g := flatten(want, skip), flatten(got, skip)
				t.Logf("compared %d elements of the IR and %d json_format of the descriptors", len(w), len(wantJSON))
				compare(t, w, g)
				compare(t, wantJSON, gotJSON)
			})
		}
	}
}

// bare is a node without spans and raw options.
func bare(n irv1.Node) irv1.Node {
	return irv1.Node{Name: n.Name, Comment: n.Comment, SourceName: n.SourceName}
}

// leftOut names the files that are proto3 in the mirror and an edition in the
// edition case: of them json_format of the IR is not compared.
func leftOut(mirror, edition *irv1.Document) map[string]bool {
	out := map[string]bool{}
	for _, f := range edition.Files {
		if m := mirror.File(f.Name); f.Syntax == "editions" && m != nil && m.Syntax == "proto3" {
			out[f.Name] = true
		}
	}
	return out
}

// flatten lists each element of doc by kind and full name, without children.
func flatten(doc *irv1.Document, noJSON map[string]bool) map[string]any {
	out, file, left := map[string]any{}, "", false
	format := func(own string) string { // json_format as it resolves, or "" when left out
		if left {
			return ""
		}
		return cmp.Or(own, file)
	}
	enum := func(e irv1.Enum) {
		e.JSONFormat = format(e.JSONFormat)
		for _, v := range e.Values {
			v.Node = bare(v.Node)
			out["value "+v.Name] = v
		}
		e.Values, e.Node = nil, bare(e.Node)
		out["enum "+e.Name] = e
	}
	var message func(m irv1.Message)
	message = func(m irv1.Message) {
		for _, f := range slices.Concat(m.Fields, m.Extensions) {
			f.Node = bare(f.Node)
			out["field "+f.Name] = f
		}
		for _, o := range m.Oneofs {
			out["oneof "+m.Name+"."+o.Name] = o
		}
		for _, e := range m.Enums {
			enum(e)
		}
		for _, n := range m.Messages {
			message(n)
		}
		m.Fields, m.Extensions, m.Oneofs, m.Enums, m.Messages = nil, nil, nil, nil, nil
		m.JSONFormat = format(m.JSONFormat)
		m.Node = bare(m.Node)
		if m.Resource != nil {
			r := *m.Resource
			r.Node = bare(r.Node)
			m.Resource = &r
		}
		out["message "+m.Name] = m
	}
	for _, f := range doc.Files {
		file, left = f.JSONFormat, noJSON[f.Name]
		for _, m := range f.Messages {
			message(m)
		}
		for _, e := range f.Enums {
			enum(e)
		}
		for _, s := range f.Services {
			for _, m := range s.Methods {
				m.Node, m.Options = bare(m.Node), nil
				out["method "+m.Name] = m
			}
			s.Methods, s.Node = nil, bare(s.Node)
			out["service "+s.Name] = s
		}
	}
	return out
}

// compare fails t, naming the element, for each one missing or different.
func compare(t *testing.T, want, got map[string]any) {
	t.Helper()
	for key, w := range want {
		g, ok := got[key]
		switch {
		case !ok:
			t.Errorf("%s: in the mirror, not in the edition case", key)
		case !reflect.DeepEqual(w, g):
			t.Errorf("%s: %s", key, differences(w, g))
		}
	}
	for key := range got {
		if _, ok := want[key]; !ok {
			t.Errorf("%s: in the edition case, not in the mirror", key)
		}
	}
}

// differences names each member of two structs that differ, with both.
func differences(w, g any) string {
	vw, vg := reflect.ValueOf(w), reflect.ValueOf(g)
	var parts []string
	for i := range vw.NumField() {
		a, b := vw.Field(i).Interface(), vg.Field(i).Interface()
		if x, y := marshal(a), marshal(b); x != y {
			parts = append(parts, fmt.Sprintf("%s mirror %s, edition %s", vw.Type().Field(i).Name, x, y))
		}
	}
	return strings.Join(parts, "; ")
}

func marshal(v any) string { b, _ := json.Marshal(v); return string(b) }
