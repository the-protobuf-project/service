// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// optionsAllFile is the one file of options_all that the case is about. The
// request lists every proto of the case's directory, linked ones included
// (service/v1, since kiln 0.4.2), sorted by path, so it is not the first.
func optionsAllFile(t *testing.T, files []*irv1.File) *irv1.File {
	t.Helper()
	for _, f := range files {
		if f.Name == "shapes/options_all/v1/options_all.proto" {
			return f
		}
	}
	t.Fatalf("options_all.proto is not among the %d files to generate", len(files))
	return nil
}

// TestServiceAndResource: a service and a resource of a file to generate, by
// full name and by type; a file nothing refers to is never decoded.
func TestServiceAndResource(t *testing.T) {
	run(t, optionsAll, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		files, err := gr.Generate()
		if err != nil {
			return err
		}
		file := optionsAllFile(t, files)
		if len(file.Services) == 0 || len(file.Resources)+len(file.Messages) == 0 {
			t.Fatalf("options_all has no service or message: %d files", len(files))
		}
		s := file.Services[0].Name
		if r, ok, err := gr.Service(s); err != nil || !ok || r.File != file.Name {
			t.Errorf("Service(%s) = %+v, %v, %v", s, r, ok, err)
		}
		found := 0
		for _, m := range file.Messages {
			if m.Resource == nil {
				continue
			}
			found++
			r, ok, err := gr.Resource(file.Name, m.Resource.Name)
			if err != nil || !ok || r.File != file.Name || r.Node.Name != m.Resource.Name {
				t.Errorf("Resource(%s, %s) = %+v, %v, %v", file.Name, m.Resource.Name, r, ok, err)
			}
			// Indexed by the decoded file, it is found by type alone.
			if r, ok, err := gr.Resource("", m.Resource.Name); err != nil || !ok || r.File != file.Name {
				t.Errorf("Resource(\"\", %s) = %+v, %v, %v", m.Resource.Name, r, ok, err)
			}
		}
		if found == 0 {
			t.Error("options_all declares no resource")
		}
		if _, ok, err := gr.Resource(file.Name, "nowhere.example/None"); ok || err != nil {
			t.Errorf("Resource(none) = %v, %v", ok, err)
		}
		if _, ok, err := gr.Resource("", "nowhere.example/None"); ok || err != nil {
			t.Errorf("Resource(no file, none) = %v, %v", ok, err)
		}
		held := false
		for _, fd := range g.Request.GetProtoFile() {
			held = held || fd.GetName() == descriptor
		}
		if !held {
			t.Fatalf("the request does not hold %s, so the test proves nothing", descriptor)
		}
		if d := gr.Decoded(); slices.Contains(d, descriptor) || len(d) >= len(g.Request.GetProtoFile()) {
			t.Errorf("decoded %d of %d files, including %s: %v", len(d), len(g.Request.GetProtoFile()), descriptor, d)
		}
		return nil
	})
}

// TestResourceInImportedFile: a resource declared in a file that is only
// imported is found by the facts that name it (of a field and of a method),
// and that file is the only one decoded for it.
func TestResourceInImportedFile(t *testing.T) {
	dir := "../../testdata/resource_import"
	kiln, err := plugin.FindKiln()
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "request.binpb")
	if said, err := exec.Command(kiln, "--emit=plugin-request="+out, "-I", dir+"/proto", "-I", dir+"/imports", dir+"/proto").CombinedOutput(); err != nil {
		t.Fatalf("kiln: %v\n%s", err, said)
	}
	req, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		const src = "shapes/resource_import/v1/resource_import.proto"
		if _, ok, err := gr.FieldResource(src, "shapes.resource_import.v1.CreateWidgetRequest.widget_id"); ok || err != nil {
			t.Errorf("FieldResource(widget_id) = %v, %v, want none", ok, err)
		}
		r, ok, err := gr.FieldResource(src, "shapes.resource_import.v1.ListWidgetsRequest.parent")
		if err != nil || !ok || r.File != tenant || r.Node.Name != "tenancy.shapes.example/Tenant" {
			t.Errorf("FieldResource(parent) = %+v, %v, %v", r, ok, err)
		}
		if d := gr.Decoded(); !slices.Equal(d, []string{tenant}) {
			t.Errorf("decoded %v, want only %s", d, tenant)
		}
		// The method's resource is the one of the file to generate, and the
		// one already indexed is found by type alone.
		w, ok, err := gr.MethodResource(src, "shapes.resource_import.v1.Widgets.GetWidget")
		if err != nil || !ok || w.File != src || w.Node.Name != "resource_import.shapes.example/Widget" {
			t.Errorf("MethodResource(GetWidget) = %+v, %v, %v", w, ok, err)
		}
		if r, ok, err := gr.Resource("", "tenancy.shapes.example/Tenant"); err != nil || !ok || r.File != tenant {
			t.Errorf("Resource(\"\", Tenant) = %+v, %v, %v", r, ok, err)
		}
		if r, ok, err := gr.Resource(tenant, "tenancy.shapes.example/Tenant"); err != nil || !ok || r.File != tenant {
			t.Errorf("Resource(tenant.proto, Tenant) = %+v, %v, %v", r, ok, err)
		}
		return nil
	})
}

// TestMessageOf: the message that declares a resource is found from the resource,
// and a resource no message declares has none.
func TestMessageOf(t *testing.T) {
	run(t, optionsAll, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		files, err := gr.Generate()
		if err != nil {
			return err
		}
		file := optionsAllFile(t, files)
		found := 0
		for _, m := range file.Messages {
			if m.Resource == nil {
				continue
			}
			found++
			r, ok, err := gr.Resource(file.Name, m.Resource.Name)
			if err != nil || !ok {
				t.Fatalf("Resource(%s) = %v, %v", m.Resource.Name, ok, err)
			}
			if got, ok := gr.MessageOf(r.Node); !ok || got.Node.Name != m.Name || got.File != file.Name {
				t.Errorf("MessageOf(%s) = %+v, %v, want %s", m.Resource.Name, got, ok, m.Name)
			}
		}
		if found == 0 {
			t.Error("options_all declares no resource")
		}
		if _, ok := gr.MessageOf(&irv1.Resource{}); ok {
			t.Error("a resource no message declares has a message")
		}
		return nil
	})
}
