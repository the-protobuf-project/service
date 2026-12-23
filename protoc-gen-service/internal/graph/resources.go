// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// resourceKey is a resource type as one file declares it: several files can
// declare the same type, as each version of an API does.
type resourceKey struct{ file, typ string }

func (gr *Graph) addResource(file string, r *irv1.Resource) {
	ref := Ref[irv1.Resource]{r, file}
	gr.byFile[resourceKey{file, r.Name}] = ref
	if _, seen := gr.resources[r.Name]; !seen {
		gr.resources[r.Name] = ref
	}
}

// Resource is the resource of the type typ, such as "example.com/Book", as the
// file declares it: the one a message declares with google.api.resource, or a
// file with google.api.resource_definition. It decodes that one file when it
// has not been, and reads the index. A resource that a decoded file has
// indexed is still found by type alone, with file empty or wrong.
//
// The file is not looked up here: kiln's facts name it, see FieldResource and
// MethodResource.
func (gr *Graph) Resource(file, typ string) (Ref[irv1.Resource], bool, error) {
	if file != "" {
		f, err := gr.File(file)
		if err != nil {
			return Ref[irv1.Resource]{}, false, err
		}
		if f == nil {
			return Ref[irv1.Resource]{}, false, fmt.Errorf("kiln sent no graph of %s, which declares resource %s", file, typ)
		}
		if r, ok := gr.byFile[resourceKey{file, typ}]; ok {
			return r, true, nil
		}
	}
	r, ok := gr.resources[typ]
	return r, ok, nil
}

// MessageOf is the message that declares the resource r with google.api.resource,
// and false for a resource of a file (google.api.resource_definition), which
// no message declares. r is a Node of a Ref this graph gave, so the file that
// declares the message is already decoded.
func (gr *Graph) MessageOf(r *irv1.Resource) (Ref[irv1.Message], bool) {
	m, ok := gr.declaredBy[r]
	return m, ok
}

// FieldResource is the resource that the field holds the name of, by the
// "aip.references" fact of the field (full name, such as "pkg.Msg.parent") of
// the file at path. It is not found when the field references none.
func (gr *Graph) FieldResource(path, field string) (Ref[irv1.Resource], bool, error) {
	return gr.factResource(path, "field", field, "aip.references")
}

// MethodResource is the resource the method operates on, by the "aip.resource"
// fact of the method (full name, such as "pkg.Svc.GetBook") of the file at
// path. It is not found when the method has none.
func (gr *Graph) MethodResource(path, method string) (Ref[irv1.Resource], bool, error) {
	return gr.factResource(path, "method", method, "aip.resource")
}

// factResource follows the fact key of a node, a resource Name or null, to
// the resource, in the file the fact names.
func (gr *Graph) factResource(path, kind, name, key string) (Ref[irv1.Resource], bool, error) {
	var to *factsv1.Name
	if ok, err := gr.Fact(path, kind, name, key, &to); !ok || to == nil || err != nil {
		return Ref[irv1.Resource]{}, false, err
	}
	if to.Kind != "resource" {
		return Ref[irv1.Resource]{}, false, fmt.Errorf("%s %s of %s: fact %s names a %s, not a resource", kind, name, path, key, to.Kind)
	}
	return gr.Resource(to.File, to.Name)
}
