// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"cmp"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// mirrors are the cases that editions2023_ and editions2024_ re-spell
// (testdata/_baseline/EDITIONS).
var mirrors = []string{"proto2", "proto2_rust", "options_all", "options_all_rust"}

// TestEditionsResolveAsTheirMirror: every element of an edition case resolves
// as its namesake in the mirror, for each answer of kiln's IR (not the syntax,
// the file's comment or the raw options). json_format is not in the IR (a
// kiln gap, see EDITIONS): it is resolved from the descriptors of the request.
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
				compare(t, flatten(want), flatten(got))
				compare(t, wantJSON, gotJSON)
			})
		}
	}
}

// jsonFormat is the json_format an element resolves to.
type jsonFormat struct{ Value string }

// load returns the IR of c and the json_format of each message and enum.
func load(t *testing.T, c plugintest.Case) (*irv1.Document, map[string]any) {
	t.Helper()
	req := plugintest.Request(t, c.Protos, c.Param, c.Imports)
	var doc *irv1.Document
	plugintest.Generate(t, options, req, func(g *plugin.Gen) (err error) {
		doc, err = g.IR()
		return err
	})
	r := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(req, r); err != nil {
		t.Fatal(err)
	}
	formats := map[string]any{}
	for _, f := range r.GetProtoFile() {
		if slices.Contains(r.GetFileToGenerate(), f.GetName()) {
			walkJSON(formats, f)
		}
	}
	return doc, formats
}

// walkJSON records the json_format of the messages and enums of f: the
// nearest one set, else the default of the syntax.
func walkJSON(out map[string]any, f *descriptorpb.FileDescriptorProto) {
	cur := descriptorpb.FeatureSet_ALLOW
	if f.GetSyntax() == "" || f.GetSyntax() == "proto2" {
		cur = descriptorpb.FeatureSet_LEGACY_BEST_EFFORT
	}
	enums := func(prefix string, es []*descriptorpb.EnumDescriptorProto, parent descriptorpb.FeatureSet_JsonFormat) {
		for _, e := range es {
			out["enum "+prefix+"."+e.GetName()] = jsonFormat{cmp.Or(e.GetOptions().GetFeatures().GetJsonFormat(), parent).String()}
		}
	}
	var msgs func(prefix string, ms []*descriptorpb.DescriptorProto, parent descriptorpb.FeatureSet_JsonFormat)
	msgs = func(prefix string, ms []*descriptorpb.DescriptorProto, parent descriptorpb.FeatureSet_JsonFormat) {
		for _, m := range ms {
			name, v := prefix+"."+m.GetName(), cmp.Or(m.GetOptions().GetFeatures().GetJsonFormat(), parent)
			out["message "+name] = jsonFormat{v.String()}
			enums(name, m.GetEnumType(), v)
			msgs(name, m.GetNestedType(), v)
		}
	}
	cur = cmp.Or(f.GetOptions().GetFeatures().GetJsonFormat(), cur)
	enums(f.GetPackage(), f.GetEnumType(), cur)
	msgs(f.GetPackage(), f.GetMessageType(), cur)
}

// bare is a node without spans and raw options.
func bare(n irv1.Node) irv1.Node {
	return irv1.Node{Name: n.Name, Comment: n.Comment, SourceName: n.SourceName}
}

// flatten lists each element of doc by kind and full name, without children.
func flatten(doc *irv1.Document) map[string]any {
	out := map[string]any{}
	enum := func(e irv1.Enum) {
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
		m.Node = bare(m.Node)
		if m.Resource != nil {
			r := *m.Resource
			r.Node = bare(r.Node)
			m.Resource = &r
		}
		out["message "+m.Name] = m
	}
	for _, f := range doc.Files {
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
