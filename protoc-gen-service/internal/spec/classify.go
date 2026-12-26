// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

const emptyName = "google.protobuf.Empty"

// classification is the "aip.classification" fact of a method: what kiln made
// of it, and the resource message it operates on.
type classification struct {
	Class   string        `json:"class"`
	Verb    string        `json:"verb"`
	Message *factsv1.Name `json:"message"`
}

// standardVerbs are the kinds a repository serves, by the verb of the name.
var standardVerbs = map[string]Kind{
	"get": Get, "list": List, "create": Create, "update": Update,
	"delete": Delete, "undelete": Undelete, "purge": Purge,
}

// kindOf is the standard method kiln's classification names, as far as a
// repository can serve it. A purge is a custom method of the verb "purge" to
// kiln. A method kiln calls custom, with the verb of a standard one ("list"
// for ListPages, whose resource has no parent in its request), only looks
// standard: it is a candidate, and says why it stays custom if it does.
func (c classification) kindOf() Kind {
	switch c.Class {
	case "get":
		return Get
	case "list":
		return List
	case "create":
		return Create
	case "update":
		return Update
	case "delete":
		return Delete
	case "undelete":
		return Undelete
	case "custom":
		return standardVerbs[c.Verb]
	}
	return Custom
}

// method classifies m. A method is standard only when kiln classifies it as
// one, its name, request and response have the shape a repository serves, and
// its resource has a generated repository; anything else is Custom, and the
// consumer writes it.
func (b *builder) method(s *Service, m *irv1.Method) (*Method, error) {
	decl, err := b.decl(s, m)
	if err != nil {
		return nil, err
	}
	out := &Method{Proto: decl}
	if mo, err := opts.Method(m.Node); err != nil {
		return nil, err
	} else if mo.GetCustom() {
		return out, nil
	}
	if decl.ClientStreaming || decl.ServerStreaming {
		return out, nil
	}
	var cls classification
	if _, err := b.gr.Fact(s.Proto.File, "method", m.Name, "aip.classification", &cls); err != nil {
		return nil, err
	}
	kind := cls.kindOf()
	if kind == Custom {
		return out, nil
	}
	res, ok, err := b.shape(out, kind, cls)
	if err != nil || !ok {
		return out, err
	}
	r, why, err := b.resource(res)
	if err != nil {
		return nil, err
	}
	name := decl.GoName
	if r == nil {
		b.warn("%s.%s looks like a standard %s method but stays custom: %s", s.FullName, name, kind, why)
		return out, nil
	}
	if kind == Undelete && !r.SoftDelete {
		b.warn("%s.%s stays custom: %s has no OUTPUT_ONLY delete_time, so its repository has no Undelete", s.FullName, name, r.Message.FullName)
		return out, nil
	}
	if kind == List && name != "List"+naming.GoName(b.plural(res)) {
		return &Method{Proto: decl}, nil
	}
	return b.fields(s, out, kind, r, res)
}
