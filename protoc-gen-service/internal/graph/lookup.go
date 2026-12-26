// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// index adds the nodes of the decoded file f.
func (gr *Graph) index(f *irv1.File) {
	gr.addMessages(f.Name, f.Messages)
	for i := range f.Enums {
		gr.enums[f.Enums[i].Name] = Ref[irv1.Enum]{&f.Enums[i], f.Name}
	}
	for i := range f.Services {
		gr.services[f.Services[i].Name] = Ref[irv1.Service]{&f.Services[i], f.Name}
	}
	for i := range f.Resources {
		gr.addResource(f.Name, &f.Resources[i])
	}
}

func (gr *Graph) addMessages(file string, ms []irv1.Message) {
	for i := range ms {
		m := &ms[i]
		gr.messages[m.Name] = Ref[irv1.Message]{m, file}
		if m.Resource != nil {
			gr.addResource(file, m.Resource)
			gr.declaredBy[m.Resource] = gr.messages[m.Name]
		}
		gr.addMessages(file, m.Messages)
		for j := range m.Enums {
			gr.enums[m.Enums[j].Name] = Ref[irv1.Enum]{&m.Enums[j], file}
		}
	}
}

// declare decodes the file that declares the proto full name full, if the
// request has one, and reports whether it did. The file is found in the
// request's descriptors, which are already in memory.
func (gr *Graph) declare(full string) (bool, error) {
	d, err := gr.g.Files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return false, nil
	}
	_, err = gr.File(d.ParentFile().Path())
	return true, err
}

// lookup finds full in index, decoding the file that declares it when it is
// not there yet.
func lookup[T any](gr *Graph, index map[string]Ref[T], full string) (Ref[T], bool, error) {
	if r, ok := index[full]; ok {
		return r, true, nil
	}
	if ok, err := gr.declare(full); !ok || err != nil {
		return Ref[T]{}, false, err
	}
	r, ok := index[full]
	return r, ok, nil
}

// Message is the message with the full name full, such as "pkg.Outer.Inner",
// and the file that declares it. It is not found when the request has none.
func (gr *Graph) Message(full string) (Ref[irv1.Message], bool, error) {
	return lookup(gr, gr.messages, full)
}

// Enum is the enum with the full name full, nested ones included.
func (gr *Graph) Enum(full string) (Ref[irv1.Enum], bool, error) {
	return lookup(gr, gr.enums, full)
}

// Service is the service with the full name full.
func (gr *Graph) Service(full string) (Ref[irv1.Service], bool, error) {
	return lookup(gr, gr.services, full)
}
