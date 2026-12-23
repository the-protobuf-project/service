// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
)

// roles are each adapter role's conventional fields, its required ones, and
// the state values it reads.
var roles = map[servicepbv1.AdapterOptions_Role]struct {
	name     string
	fields   []string
	required []string
	states   []string
}{
	servicepbv1.AdapterOptions_ROLE_WEBHOOK: {"Webhook",
		[]string{"uri", "event_types", "scope", "paused", "state", "secret", "previous_secret", "rotate_time", "create_time", "delete_time"},
		[]string{"uri"}, []string{"PAUSED"}},
	servicepbv1.AdapterOptions_ROLE_DELIVERY: {"Delivery",
		[]string{"event_id", "event_type", "subject", "payload", "state", "attempt_count", "response_code", "error_message", "next_attempt_time", "deliver_time", "create_time", "update_time", "etag"},
		[]string{"event_id", "event_type", "subject", "payload", "state", "attempt_count", "next_attempt_time", "update_time", "etag"},
		[]string{"PENDING", "SUCCEEDED", "FAILED"}},
	servicepbv1.AdapterOptions_ROLE_FEED_CURSOR: {"FeedCursor",
		[]string{"position", "etag"}, []string{"position", "etag"}, nil},
	servicepbv1.AdapterOptions_ROLE_IDEMPOTENCY_KEY: {"IdempotencyKey",
		[]string{"method", "request_id", "state", "response", "create_time"},
		[]string{"method", "request_id", "state", "response"}, []string{"IN_FLIGHT", "DONE"}},
}

// adapter reads the store adapter m declares: the field of m that holds each
// conventional field of the role, and the values its state enum maps from.
func (b *builder) adapter(m *Message, ao *servicepbv1.AdapterOptions) (*Adapter, error) {
	role := roles[ao.GetRole()]
	r, why, err := b.resource(m)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fmt.Errorf("service: %s: (service.v1.adapter) role %s needs a generated repository: %s", m.FullName, ao.GetRole(), why)
	}
	a := &Adapter{Role: role.name, Resource: r, Fields: map[string]*Field{}, States: map[string]*EnumValue{}}
	for k := range ao.GetFields() {
		if !slices.Contains(role.fields, k) {
			return nil, fmt.Errorf("service: %s: (service.v1.adapter).fields names %q, which is not a field of role %s (%s)", m.FullName, k, ao.GetRole(), strings.Join(role.fields, ", "))
		}
	}
	for _, conv := range role.fields {
		name := conv
		if o := ao.GetFields()[conv]; o != "" {
			name = o
		}
		if fd := m.Field(name); fd != nil {
			a.Fields[conv] = fd
		} else if ao.GetFields()[conv] != "" {
			return nil, fmt.Errorf("service: %s: (service.v1.adapter).fields maps %s to %q, which the message does not have", m.FullName, conv, name)
		}
	}
	for _, req := range role.required {
		if a.Fields[req] == nil {
			return nil, fmt.Errorf("service: %s: role %s needs a %s field (or a fields entry naming the one that holds it)", m.FullName, ao.GetRole(), req)
		}
	}
	for key, fd := range a.Fields {
		if !validAdapterField(key, fd) {
			return nil, fmt.Errorf("service: %s: role %s field %s has an incompatible type", m.FullName, ao.GetRole(), key)
		}
	}
	if st := a.Fields["state"]; st != nil && st.IsEnum() {
		if a.StateEnum, err = b.enum(st.TypeName()); err != nil {
			return nil, err
		}
		for _, v := range a.StateEnum.Values {
			for _, want := range role.states {
				if strings.HasSuffix(v.Name, "_"+want) || v.Name == want {
					a.States[want] = v
				}
			}
		}
		for _, want := range role.states {
			if a.States[want] == nil && role.name != "Webhook" {
				return nil, fmt.Errorf("service: %s: role %s reads state %s, and %s has no value ending in _%s", m.FullName, ao.GetRole(), want, a.StateEnum.FullName, want)
			}
		}
	}
	if role.name == "Delivery" && len(r.Segments) != 2 {
		return nil, fmt.Errorf("service: %s: a delivery is named under its webhook (webhooks/{webhook}/deliveries/{delivery}); its pattern is %q", m.FullName, r.Pattern)
	}
	return a, nil
}

// validAdapterField reports whether fd has the type the conventional field key
// needs.
func validAdapterField(key string, fd *Field) bool {
	switch key {
	case "event_types":
		return fd.Repeated() && fd.IR.Type == "string"
	case "state":
		return fd.IsEnum()
	case "paused":
		return fd.IsBool()
	case "attempt_count", "response_code":
		return fd.IsInt32()
	case "rotate_time", "create_time", "delete_time", "next_attempt_time", "deliver_time", "update_time", "position":
		return fd.IsMessage(timestampName)
	}
	return fd.IsString()
}
