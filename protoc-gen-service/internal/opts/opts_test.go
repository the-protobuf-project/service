// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package opts_test

import (
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

// checker compares, for each option of each node, what opts decodes from kiln's
// graph with what proto.GetExtension gives on the descriptor of the same node.
type checker struct {
	t *testing.T
	// seen counts the options that were set and equal, by extension name.
	seen map[protoreflect.FullName]int
	// nodes counts the nodes compared, set or not.
	nodes int
}

// compare checks one option of one node: the descriptor's options o against
// the graph's node n.
func compare[T proto.Message](c *checker, what string, o protoreflect.ProtoMessage, ext protoreflect.ExtensionType, n irv1.Node, get func(irv1.Node) (T, error)) {
	c.t.Helper()
	c.nodes++
	got, err := get(n)
	if err != nil {
		c.t.Errorf("%s: %v", what, err)
		return
	}
	if !proto.HasExtension(o, ext) {
		if got.ProtoReflect().IsValid() {
			c.t.Errorf("%s: the graph has %s, the descriptor does not: %v", what, ext.TypeDescriptor().FullName(), got)
		}
		return
	}
	want := proto.GetExtension(o, ext).(T)
	if !got.ProtoReflect().IsValid() || !proto.Equal(want, got) {
		c.t.Errorf("%s: %s is %v in the graph, %v on the descriptor", what, ext.TypeDescriptor().FullName(), got, want)
		return
	}
	c.seen[ext.TypeDescriptor().FullName()]++
}

func (c *checker) enum(gr *graph.Graph, ed protoreflect.EnumDescriptor) {
	e, ok, err := gr.Enum(string(ed.FullName()))
	if err != nil || !ok {
		c.t.Errorf("enum %s: %v, %v", ed.FullName(), ok, err)
		return
	}
	compare(c, string(ed.FullName()), ed.Options(), servicepbv1.E_ErrorDomain, e.Node.Node, opts.ErrorDomain)
	for i := 0; i < ed.Values().Len(); i++ {
		vd := ed.Values().Get(i)
		if len(e.Node.Values) != ed.Values().Len() {
			c.t.Fatalf("enum %s: %d values in the graph, %d in the descriptor", ed.FullName(), len(e.Node.Values), ed.Values().Len())
		}
		v := e.Node.Values[i]
		compare(c, string(vd.FullName()), vd.Options(), servicepbv1.E_StateEvent, v.Node, opts.StateEvent)
		compare(c, string(vd.FullName()), vd.Options(), servicepbv1.E_ErrorReason, v.Node, opts.ErrorReason)
	}
}

func (c *checker) message(gr *graph.Graph, md protoreflect.MessageDescriptor) {
	if md.IsMapEntry() {
		return // kiln's IR has no map-entry messages: a map is a field of cardinality map
	}
	m, ok, err := gr.Message(string(md.FullName()))
	if err != nil || !ok {
		c.t.Errorf("message %s: %v, %v", md.FullName(), ok, err)
		return
	}
	compare(c, string(md.FullName()), md.Options(), servicepbv1.E_Event, m.Node.Node, opts.Event)
	compare(c, string(md.FullName()), md.Options(), servicepbv1.E_Adapter, m.Node.Node, opts.Adapter)
	for i := 0; i < md.Messages().Len(); i++ {
		c.message(gr, md.Messages().Get(i))
	}
	for i := 0; i < md.Enums().Len(); i++ {
		c.enum(gr, md.Enums().Get(i))
	}
}

func (c *checker) service(gr *graph.Graph, sd protoreflect.ServiceDescriptor) {
	s, ok, err := gr.Service(string(sd.FullName()))
	if err != nil || !ok {
		c.t.Errorf("service %s: %v, %v", sd.FullName(), ok, err)
		return
	}
	compare(c, string(sd.FullName()), sd.Options(), servicepbv1.E_Service, s.Node.Node, opts.Service)
	for i := 0; i < sd.Methods().Len(); i++ {
		md := sd.Methods().Get(i)
		compare(c, string(md.FullName()), md.Options(), servicepbv1.E_Method, s.Node.Methods[i].Node, opts.Method)
	}
}

// check runs the comparison on every file of the case.
func check(t *testing.T, name string) map[protoreflect.FullName]int {
	dir := filepath.Join("..", "..", "testdata", name)
	param, _ := os.ReadFile(filepath.Join(dir, "params"))
	req := plugintest.Request(t, filepath.Join(dir, "proto"), string(param))
	c := &checker{t: t, seen: map[protoreflect.FullName]int{}}
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		for _, fd := range g.Generate {
			for i := 0; i < fd.Messages().Len(); i++ {
				c.message(gr, fd.Messages().Get(i))
			}
			for i := 0; i < fd.Enums().Len(); i++ {
				c.enum(gr, fd.Enums().Get(i))
			}
			for i := 0; i < fd.Services().Len(); i++ {
				c.service(gr, fd.Services().Get(i))
			}
		}
		return nil
	})
	t.Logf("%s: %d nodes compared, options seen %v", name, c.nodes, c.seen)
	return c.seen
}

// TestOptionsAll: every one of the seven options, set on a node of options_all,
// decodes from kiln's graph to what the descriptor says.
func TestOptionsAll(t *testing.T) {
	seen := check(t, "options_all")
	for _, ext := range []protoreflect.ExtensionType{
		servicepbv1.E_Service, servicepbv1.E_Method, servicepbv1.E_Event, servicepbv1.E_Adapter,
		servicepbv1.E_StateEvent, servicepbv1.E_ErrorReason, servicepbv1.E_ErrorDomain,
	} {
		if seen[ext.TypeDescriptor().FullName()] == 0 {
			t.Errorf("options_all sets no %s: the test proves nothing for it", ext.TypeDescriptor().FullName())
		}
	}
}

// TestOptionsOfAnotherCase: the same on a case written by another hand.
func TestOptionsOfAnotherCase(t *testing.T) {
	if seen := check(t, "webhook"); len(seen) == 0 {
		t.Error("webhook sets no service.v1 option")
	}
}
