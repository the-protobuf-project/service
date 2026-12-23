package main

import (
	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/service/plugin/spec"
)

type fieldRef = *protogen.Field

func resName(r *spec.Resource) string {
	if r == nil {
		return "-"
	}
	return msgName(r.Message)
}

func dumpResource(o *out, r *spec.Resource) {
	o.line(0, "resource %s", msgName(r.Message))
	o.line(1, "type: %s", r.Type)
	o.line(1, "pattern: %s", r.Pattern)
	var segs []string
	for _, s := range r.Segments {
		segs = append(segs, s.Collection+"/{"+s.Var+"}")
	}
	o.line(1, "segments: %s", list(segs))
	o.line(1, "singular: %s", r.Singular)
	o.line(1, "parented: %t soft_delete: %t has_etag: %t", r.Parented, r.SoftDelete, r.HasEtag)
	o.line(1, "required: %s", list(r.Required))
	o.line(1, "output_only: %s", list(r.OutputOnly))
	o.line(1, "immutable: %s", list(r.Immutable))
	e := r.Events
	if e == nil {
		o.line(1, "events: none")
		return
	}
	o.line(1, "events: prefix=%s id=%s", e.Prefix, e.ID)
	o.line(2, "scope: var=%q collection=%q", e.ScopeVar, e.ScopeCollection)
	o.line(2, "feed: %s", list(e.Feed))
	for _, l := range e.Lifecycle {
		o.line(2, "lifecycle %s: %s %s", l.Suffix, l.GoName, l.Type)
	}
	if e.State != nil {
		o.line(2, "state_field: %s", e.State.Desc.Name())
	}
	for _, s := range e.States {
		o.line(2, "state %s: %s %s", s.Value.Desc.Name(), s.GoName, s.Type)
	}
}
