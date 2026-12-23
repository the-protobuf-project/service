// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// plural is the plural of a resource message's collection: its google.api.resource
// plural, or the plural of its name.
func (b *builder) plural(res *Message) string {
	if r := res.IR.Resource; r != nil && r.Plural != "" {
		return r.Plural
	}
	return naming.Plural(naming.Snake(res.Name))
}

// shape checks the name, the request and the response of m against the shape
// of the standard method kind, and returns the resource message. It reports
// false for a method that is not of that shape, which stays custom.
func (b *builder) shape(out *Method, kind Kind, cls classification) (*Message, bool, error) {
	d := out.Proto
	name, in, resp := d.GoName, d.Input, d.Output
	var fact *Message
	if cls.Message != nil && cls.Message.Name != "" {
		var err error
		if fact, err = b.message(cls.Message.Name); err != nil {
			return nil, false, err
		}
	}
	pick := func(m *Message) *Message {
		if fact != nil {
			return fact
		}
		return m
	}
	switch kind {
	case Get, Undelete:
		return pick(resp), name == kind.String()+resp.Name && in.Field("name").IsString(), nil
	case Create, Update:
		return pick(resp), name == kind.String()+resp.Name, nil
	case List:
		items, next, err := b.listFields(resp, fact)
		if err != nil || items == nil || next == nil {
			return nil, false, err
		}
		out.Items, out.NextPageToken = items, next
		res, err := b.message(items.TypeName())
		return res, err == nil, err
	}
	// Delete and Purge.
	if !in.Field("name").IsString() {
		return nil, false, nil
	}
	var res *Message
	if resp.FullName == emptyName {
		out.ReturnsEmpty = true
		var err error
		if res, err = b.referenced(fact, in.Field("name"), strings.TrimPrefix(name, kind.String())); err != nil {
			return nil, false, err
		}
	} else {
		res = resp
	}
	suffix := strings.TrimPrefix(name, kind.String())
	if res == nil || res.Name != suffix || kind == Purge && !out.ReturnsEmpty {
		return nil, false, nil
	}
	return res, true, nil
}

// referenced is the resource message an Empty-answering delete or purge
// operates on: the one kiln classified it with, or else the one its name field
// holds the name of (a purge is a custom method to kiln, which names none),
// or else the message called suffix, the rest of the method's name, in the
// package of the request when it is a resource. The old plugin also looked in
// the other packages of the request, which would decode all of them.
func (b *builder) referenced(fact *Message, name *Field, suffix string) (*Message, error) {
	if fact != nil {
		return fact, nil
	}
	ref, ok, err := b.gr.FieldResource(name.Desc.ParentFile().Path(), name.FullName)
	if err != nil {
		return nil, err
	}
	if ok {
		if m, ok := b.gr.MessageOf(ref.Node); ok {
			return b.message(m.Node.Name)
		}
	}
	full := string(name.Desc.ParentFile().Package()) + "." + suffix
	if suffix == "" || name.Desc.ParentFile().Package() == "" {
		full = suffix
	}
	m, ok, err := b.gr.Message(full)
	if err != nil || !ok || m.Node.Resource == nil {
		return nil, err
	}
	return b.message(full)
}

// listFields returns a List response's repeated resource field and its
// next_page_token. With res, the resource kiln classified the method with, the
// field is the one that holds it.
func (b *builder) listFields(resp, res *Message) (items, next *Field, err error) {
	for _, f := range resp.Fields {
		switch {
		case f.Repeated() && f.IR.Type == "message" && items == nil:
			if res != nil && f.TypeName() != res.FullName {
				continue
			}
			ref, ok, err := b.gr.Message(f.TypeName())
			if err != nil {
				return nil, nil, err
			}
			if ok && ref.Node.Resource != nil {
				items = f
			}
		case f.Name == "next_page_token" && f.IsString():
			next = f
		}
	}
	return items, next, nil
}
