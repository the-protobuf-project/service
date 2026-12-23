// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"reflect"
	"strings"
	"testing"
)

func TestParsePattern(t *testing.T) {
	for pattern, want := range map[string][]Segment{
		"organizations/{organization}": {{"organizations", "organization"}},
		"sites/{site}/events/{event}":  {{"sites", "site"}, {"events", "event"}},
		"settings":                     nil,
		"sites/{site}/events":          nil,
		"sites/*":                      nil,
		"sites/{site=*}":               nil,
		"/{site}":                      nil,
		"sites/{site}/events/{event}/pages/{page}": {{"sites", "site"}, {"events", "event"}, {"pages", "page"}},
	} {
		got, ok := parsePattern(pattern)
		if ok != (want != nil) || !reflect.DeepEqual(got, want) {
			t.Errorf("parsePattern(%q) = %v, %v, want %v", pattern, got, ok, want)
		}
	}
}

func TestResourceHelpers(t *testing.T) {
	r := &Resource{Segments: []Segment{{"sites", "site"}, {"events", "event"}}}
	if got := strings.Join(r.Collections(), "/"); got != "sites/events" {
		t.Errorf("Collections = %q", got)
	}
	if got := strings.Join(r.ParentCollections(), "/"); got != "sites" {
		t.Errorf("ParentCollections = %q", got)
	}
	if r.Collection() != "events" {
		t.Errorf("Collection = %q", r.Collection())
	}
	if (&Resource{}).ParentCollections() != nil {
		t.Error("a resource with no segment has a parent")
	}
}

func TestKindString(t *testing.T) {
	for k, want := range map[Kind]string{Custom: "Custom", Get: "Get", Purge: "Purge", Undelete: "Undelete"} {
		if k.String() != want {
			t.Errorf("%d.String() = %q, want %q", k, k.String(), want)
		}
	}
}

func TestWithoutRepositories(t *testing.T) {
	d := "a\n  warning: \"repositories: x\"\nresources: 0\nrepositories: 1\n  repository: p n\n"
	if got := WithoutRepositories(d); got != "a\n  warning: \"repositories: x\"\nresources: 0\n" {
		t.Errorf("WithoutRepositories = %q", got)
	}
	if WithoutRepositories("a\n") != "a\n" {
		t.Error("a dump with no section changed")
	}
}
