// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"cmp"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

type jsonFormat struct{ Value string } // json_format an element resolves to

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
