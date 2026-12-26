// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"slices"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

// lifecycle is every lifecycle event, in the order a record meets them.
var lifecycle = []string{"created", "updated", "deleted"}

// events reads r's event declarations: (service.v1.event) on the message for
// its lifecycle events, and (service.v1.state_event) on the values of an enum
// field of the message for its state events. A state event needs no message
// option; the prefix then defaults the same way. It also sets the change
// feed, and warns when the scope of the events is no variable of the pattern.
func (b *builder) events(r *Resource) error {
	m := r.Message
	opt, err := opts.Event(m.IR.Node)
	if err != nil {
		return err
	}
	prefix := strings.ToLower(m.FullName)
	if opt.GetType() != "" {
		prefix = opt.GetType()
	}
	e := &Events{Prefix: prefix, ID: prefix, ScopeVar: opt.GetScope()}
	if opt != nil {
		for _, s := range lifecycle {
			if slices.Contains(opt.GetOmit(), s) {
				continue
			}
			e.Lifecycle = append(e.Lifecycle, Lifecycle{Suffix: s, GoName: naming.GoName(s), Type: prefix + "." + s})
		}
	}
	for _, f := range m.Fields {
		if !f.IsEnum() {
			continue
		}
		enum, err := b.enum(f.TypeName())
		if err != nil {
			return err
		}
		var states []StateEvent
		for _, v := range enum.Values {
			so, err := opts.StateEvent(v.IR.Node)
			if err != nil {
				return err
			}
			if so == nil {
				continue
			}
			suffix := valueSuffix(enum, v)
			t := so.GetType()
			if t == "" {
				t = prefix + "." + strings.ToLower(suffix)
			}
			states = append(states, StateEvent{Value: v, Type: t, GoName: naming.GoName(strings.ToLower(suffix))})
		}
		if len(states) > 0 && e.State == nil {
			e.State, e.StateEnum, e.States = f, enum, states
		}
	}
	if len(e.Lifecycle) == 0 && e.State == nil {
		return nil
	}
	r.Events = e
	if err := b.feed(r); err != nil {
		return err
	}
	for _, seg := range r.Segments {
		if e.ScopeVar != "" && seg.Var == e.ScopeVar {
			e.ScopeCollection = seg.Collection
		}
	}
	if e.ScopeVar != "" && e.ScopeCollection == "" {
		b.warn("%s: (service.v1.event).scope %q is not a variable of its pattern %q; its events have no scope", m.FullName, e.ScopeVar, r.Segments)
	}
	return nil
}

// valueSuffix is v's name without its enum's prefix:
// RESERVATION_STATE_CONFIRMED in ReservationState is CONFIRMED.
func valueSuffix(e *Enum, v *EnumValue) string {
	prefix := strings.ToUpper(naming.Snake(e.Name)) + "_"
	return strings.TrimPrefix(v.Name, prefix)
}

// feed sets the read mask of r's change feed, nil when r cannot be a feed: a
// feed reads update_time and an etag. The timestamps r has are kiln's
// "aip.timestamps" fact.
func (b *builder) feed(r *Resource) error {
	m, e := r.Message, r.Events
	var timestamps []string
	if _, err := b.gr.Fact(m.File, "message", m.FullName, "aip.timestamps", &timestamps); err != nil {
		return err
	}
	if !slices.Contains(timestamps, "update_time") || !m.Field("etag").IsString() {
		return nil
	}
	mask := []string{"name", "etag", "update_time"}
	for _, f := range []string{"create_time", "delete_time"} {
		if slices.Contains(timestamps, f) {
			mask = append(mask, f)
		}
	}
	if e.State != nil {
		mask = append(mask, e.State.Name)
	}
	e.Feed = mask
	return nil
}
