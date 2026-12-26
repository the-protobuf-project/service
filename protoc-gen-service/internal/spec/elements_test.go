// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec_test

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// optionsAll is the model of the case options_all: every service.v1 option.
func optionsAll(t *testing.T, param string) *spec.Model {
	t.Helper()
	req := plugintest.Request(t, "../../testdata/options_all/proto", param)
	var m *spec.Model
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) (err error) {
		m, _, err = build(g)
		return err
	})
	return m
}

// TestElements: what the model gives a generator of an element of the
// request: its full name, descriptor, node of the graph, file and Go names.
func TestElements(t *testing.T) {
	m := optionsAll(t, "go_module=example.com/gen/service,repository_module=example.com/gen/repository")
	var widgets *spec.Service
	for _, s := range m.Packages[0].Services {
		if s.GoName == "Widgets" {
			widgets = s
		}
	}
	if widgets == nil || widgets.Proto.File != "shapes/options_all/v1/options_all.proto" || widgets.Proto.Desc == nil || widgets.Proto.IR == nil {
		t.Fatalf("service Widgets: %+v", widgets)
	}
	res := widgets.Resources[0]
	msg := res.Message
	if msg.FullName != "shapes.options_all.v1.Widget" || msg.Name != "Widget" || msg.Go.Name != "Widget" ||
		msg.Go.ImportPath != "example.com/gen/shapes/options_all/v1" || msg.Desc == nil || msg.IR == nil || msg.File != widgets.Proto.File {
		t.Errorf("message Widget: %+v", msg)
	}
	f := msg.Field("display_name")
	if f == nil || f.FullName != "shapes.options_all.v1.Widget.display_name" || f.GoName != "DisplayName" || f.Getter != "GetDisplayName" ||
		f.Desc == nil || !f.IsString() || f.IsBool() || f.Repeated() {
		t.Errorf("field display_name: %+v", f)
	}
	if msg.Field("nope") != nil || (*spec.Message)(nil).Field("name") != nil {
		t.Error("a field that is not there is found")
	}
	if st := msg.Field("state"); !st.IsEnum() || st.TypeName() != "shapes.options_all.v1.Widget.State" && st.TypeName() != "shapes.options_all.v1.State" {
		t.Errorf("field state: %+v", st)
	}
	e := res.Events
	if e == nil || e.State == nil || e.StateEnum == nil || len(e.States) != 3 {
		t.Fatalf("events: %+v", res.Events)
	}
	v := e.States[0].Value
	if v.FullName == "" || v.Name != "STATE_ACTIVE" || v.Desc == nil || !strings.Contains(v.Go.Name, "ACTIVE") || v.Go.ImportPath != msg.Go.ImportPath {
		t.Errorf("state value: %+v", v)
	}
	get := widgets.Methods[0]
	if get.Proto.Name != "GetWidget" || get.Proto.GoName != "GetWidget" || get.Proto.Input.Name != "GetWidgetRequest" ||
		get.Proto.Output != msg || get.Kind != spec.Get || get.Resource != res || get.Name == nil || get.Name.Name != "name" {
		t.Errorf("method GetWidget: %+v", get)
	}
	if !widgets.Has(res, spec.List) || widgets.Has(res, spec.Purge) || !widgets.Standard() {
		t.Error("Has or Standard is wrong")
	}
}

// TestRustHasGoNames: a Rust run names Go types too (a service's Rust name is
// its Go name), with the synthetic import path for a file with no go_package.
func TestRustHasGoNames(t *testing.T) {
	m := optionsAll(t, "lang=rust")
	s := m.Packages[0].Services[0]
	if s.GoName == "" || s.Resources[0].Message.Go.Name != "Widget" {
		t.Errorf("service %q, message %+v", s.GoName, s.Resources[0].Message.Go)
	}
	if m.Packages[0].Dir != "shapes/options_all/v1/options_allv1svc" {
		t.Errorf("Dir = %q", m.Packages[0].Dir)
	}
}
