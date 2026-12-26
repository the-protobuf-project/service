// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// lastPart is the part of a full name after its last dot.
func lastPart(full string) string { return full[strings.LastIndex(full, ".")+1:] }

// message is the message of the request with the full name full, once: its
// file is decoded when it is not yet, and its Go names asked for.
func (b *builder) message(full string) (*Message, error) {
	if m, ok := b.messages[full]; ok {
		return m, nil
	}
	ref, ok, err := b.gr.Message(full)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("service: the request holds no message %q", full)
	}
	d, err := b.g.Files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return nil, fmt.Errorf("service: the request holds no message %q", full)
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, fmt.Errorf("service: %q is not a message", full)
	}
	goIdent, err := b.names.Message(full)
	if err != nil {
		return nil, err
	}
	m := &Message{FullName: full, Name: string(md.Name()), File: ref.File, Desc: md, IR: ref.Node, Go: goIdent}
	for i := range ref.Node.Fields {
		f, err := b.field(md, &ref.Node.Fields[i])
		if err != nil {
			return nil, err
		}
		m.Fields = append(m.Fields, f)
	}
	b.messages[full] = m
	return m, nil
}

func (b *builder) field(md protoreflect.MessageDescriptor, f *irv1.Field) (*Field, error) {
	name := lastPart(f.Name)
	fd := md.Fields().ByName(protoreflect.Name(name))
	if fd == nil {
		return nil, fmt.Errorf("service: the request holds no field %q", f.Name)
	}
	goName, getter, err := b.names.Field(f.Name)
	if err != nil {
		return nil, err
	}
	return &Field{FullName: f.Name, Name: name, Desc: fd, IR: f, GoName: goName, Getter: getter}, nil
}

// enum is the enum of the request with the full name full, once.
func (b *builder) enum(full string) (*Enum, error) {
	if e, ok := b.enums[full]; ok {
		return e, nil
	}
	ref, ok, err := b.gr.Enum(full)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("service: the request holds no enum %q", full)
	}
	d, err := b.g.Files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return nil, fmt.Errorf("service: the request holds no enum %q", full)
	}
	ed, ok := d.(protoreflect.EnumDescriptor)
	if !ok {
		return nil, fmt.Errorf("service: %q is not an enum", full)
	}
	goIdent, err := b.names.Enum(full)
	if err != nil {
		return nil, err
	}
	e := &Enum{FullName: full, Name: string(ed.Name()), File: ref.File, Desc: ed, IR: ref.Node, Go: goIdent}
	for i := range ref.Node.Values {
		v := &ref.Node.Values[i]
		vd := ed.Values().ByName(protoreflect.Name(lastPart(v.Name)))
		if vd == nil {
			return nil, fmt.Errorf("service: the request holds no enum value %q", v.Name)
		}
		value, alias, err := b.names.EnumValue(v.Name)
		if err != nil {
			return nil, err
		}
		e.Values = append(e.Values, &EnumValue{
			FullName: v.Name, Name: lastPart(v.Name), Number: v.Number, Desc: vd, IR: v, Go: value, Alias: alias,
		})
	}
	b.enums[full] = e
	return e, nil
}
