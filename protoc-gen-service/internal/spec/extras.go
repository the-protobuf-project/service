// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

// extras.go finds what a file declares beyond its services: resources opted
// into the change feed, enums of error reasons, and the records runtime-go's
// stores keep.

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

// packageOf returns the package of a file, made when it is the first thing
// the package has.
type packageOf = func(*irv1.File) (*Package, error)

// extras walks the messages of f, in the order the old plugin did: a message,
// the messages nested in it, then the enums declared in it; the enums of the
// file last.
func (b *builder) extras(f *irv1.File, pkgFor packageOf) error {
	var walk func(ms []irv1.Message) error
	walk = func(ms []irv1.Message) error {
		for i := range ms {
			if err := b.messageExtras(f, &ms[i], pkgFor); err != nil {
				return err
			}
			if err := walk(ms[i].Messages); err != nil {
				return err
			}
			for j := range ms[i].Enums {
				if err := b.errorEnum(f, &ms[i].Enums[j], pkgFor); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(f.Messages); err != nil {
		return err
	}
	for i := range f.Enums {
		if err := b.errorEnum(f, &f.Enums[i], pkgFor); err != nil {
			return err
		}
	}
	return nil
}

// messageExtras reads the change feed and the adapter a message declares.
func (b *builder) messageExtras(f *irv1.File, im *irv1.Message, pkgFor packageOf) error {
	ev, err := opts.Event(im.Node)
	if err != nil {
		return err
	}
	ao, err := opts.Adapter(im.Node)
	if err != nil {
		return err
	}
	if ev == nil && (ao == nil || ao.GetRole() == servicepbv1.AdapterOptions_ROLE_UNSPECIFIED) {
		return nil
	}
	m, err := b.message(im.Name)
	if err != nil {
		return err
	}
	if ev != nil {
		r, why, err := b.resource(m)
		if err != nil {
			return err
		}
		switch {
		case r == nil:
			b.warn("%s declares (service.v1.event) but has no change feed: %s", m.FullName, why)
		case r.Events == nil || r.Events.Feed == nil:
			b.warn("%s declares (service.v1.event) but has no change feed: a feed reads update_time and etag, and it lacks one", m.FullName)
		default:
			pkg, err := pkgFor(f)
			if err != nil {
				return err
			}
			pkg.Feeds = append(pkg.Feeds, r)
		}
	}
	if ao != nil && ao.GetRole() != servicepbv1.AdapterOptions_ROLE_UNSPECIFIED {
		a, err := b.adapter(m, ao)
		if err != nil {
			return err
		}
		pkg, err := pkgFor(f)
		if err != nil {
			return err
		}
		pkg.Adapters = append(pkg.Adapters, a)
	}
	return nil
}
