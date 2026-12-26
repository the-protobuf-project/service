// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package opts decodes the service.v1 options of a node of kiln's graph.
//
// kiln carries each option of a node as the extension's full name and the
// encoded value (irv1.Option). Here the value is decoded into the message of
// servicepbv1, the one Go home of service.v1. Each function returns nil when
// the node does not set the option. An option set twice merges, as protobuf
// does for a message extension.
package opts

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
)

// The full names of the seven extensions, as they are in irv1.Option.Name.
const (
	NameService     = "service.v1.service"
	NameMethod      = "service.v1.method"
	NameEvent       = "service.v1.event"
	NameAdapter     = "service.v1.adapter"
	NameStateEvent  = "service.v1.state_event"
	NameErrorReason = "service.v1.error_reason"
	NameErrorDomain = "service.v1.error_domain"
)

// Service is (service.v1.service) of a service.
func Service(n irv1.Node) (*servicepbv1.ServiceOptions, error) {
	return get(n, NameService, &servicepbv1.ServiceOptions{})
}

// Method is (service.v1.method) of a method.
func Method(n irv1.Node) (*servicepbv1.MethodOptions, error) {
	return get(n, NameMethod, &servicepbv1.MethodOptions{})
}

// Event is (service.v1.event) of a message.
func Event(n irv1.Node) (*servicepbv1.EventOptions, error) {
	return get(n, NameEvent, &servicepbv1.EventOptions{})
}

// Adapter is (service.v1.adapter) of a message.
func Adapter(n irv1.Node) (*servicepbv1.AdapterOptions, error) {
	return get(n, NameAdapter, &servicepbv1.AdapterOptions{})
}

// StateEvent is (service.v1.state_event) of an enum value.
func StateEvent(n irv1.Node) (*servicepbv1.EventOptions, error) {
	return get(n, NameStateEvent, &servicepbv1.EventOptions{})
}

// ErrorReason is (service.v1.error_reason) of an enum value.
func ErrorReason(n irv1.Node) (*servicepbv1.ErrorReasonOptions, error) {
	return get(n, NameErrorReason, &servicepbv1.ErrorReasonOptions{})
}

// ErrorDomain is (service.v1.error_domain) of an enum.
func ErrorDomain(n irv1.Node) (*servicepbv1.ErrorDomainOptions, error) {
	return get(n, NameErrorDomain, &servicepbv1.ErrorDomainOptions{})
}

// get decodes the option called name of n into m, or returns nil when n does
// not set it.
func get[T proto.Message](n irv1.Node, name string, m T) (T, error) {
	var none T
	found := false
	for _, o := range n.Options {
		if o.Name != name {
			continue
		}
		if err := (proto.UnmarshalOptions{Merge: true}).Unmarshal(o.Value, m); err != nil {
			return none, fmt.Errorf("%s: option %s: %w", n.Name, name, err)
		}
		found = true
	}
	if !found {
		return none, nil
	}
	return m, nil
}
