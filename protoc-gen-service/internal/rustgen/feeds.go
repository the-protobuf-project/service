// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// feeds renders the change feeds of p's resources and their event types.
func (t *Target) feeds(b *strings.Builder, p *spec.Package) {
	for _, r := range p.Feeds {
		e := r.Events
		name := ident(r.Message.Go.Name)
		lifecycle := []string{}
		states := []string{}
		for _, l := range e.Lifecycle {
			fmt.Fprintf(b, "pub const %s_%s_EVENT: &str = %s;\n", strings.ToUpper(name), strings.ToUpper(l.Suffix), q(l.Type))
			lifecycle = append(lifecycle, "("+q(l.Suffix)+","+q(l.Type)+")")
		}
		for _, st := range e.States {
			fmt.Fprintf(b, "pub const %s_%s_EVENT: &str = %s;\n", strings.ToUpper(name), strings.ToUpper(naming.Snake(st.GoName)), q(st.Type))
			states = append(states, fmt.Sprintf("(%d,%s)", st.Value.Desc.Number(), q(st.Type)))
		}
		scope := "None"
		for i, seg := range r.Segments {
			if seg.Var == e.ScopeVar {
				scope = fmt.Sprintf("Some(%d)", i)
			}
		}
		parent := []string{}
		for _, c := range r.ParentCollections() {
			parent = append(parent, c, "-")
		}
		state := ""
		if e.State != nil {
			state = string(e.State.Desc.Name())
		}
		fmt.Fprintf(b, "pub fn %s_feed(repository: std::sync::Arc<dyn servicex::Repository<%s>>, options: servicex::Options) -> servicex::Feed<%s> { servicex::Feed { repository, options, spec: servicex::FeedSpec { id:%s, message:%s, parent:%s, read_mask:%s, lifecycle:&[%s], state_field:%s, states:&[%s], scope:%s } } }\n", name, t.typ(r.Message), t.typ(r.Message), q(e.ID), q(string(r.Message.Desc.FullName())), q(strings.Join(parent, "/")), arr(e.Feed), strings.Join(lifecycle, ","), q(state), strings.Join(states, ","), scope)
	}
	if len(p.Feeds) > 0 {
		b.WriteString("pub fn event_types() -> &'static [&'static str] { &[")
		for _, r := range p.Feeds {
			for _, l := range r.Events.Lifecycle {
				fmt.Fprintf(b, "%s,", q(l.Type))
			}
			for _, st := range r.Events.States {
				fmt.Fprintf(b, "%s,", q(st.Type))
			}
		}
		b.WriteString("] }\n")
	}
}
