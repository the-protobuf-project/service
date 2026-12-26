// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"reflect"
	"testing"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

func svcIn(file string) *spec.Service {
	return &spec.Service{Proto: &spec.ServiceDecl{File: file}}
}

// TestModelSources: a file that declares several services, or lies in several
// packages, is named once on the shell's source line, in sorted order.
func TestModelSources(t *testing.T) {
	model := &spec.Model{Packages: []*spec.Package{
		{Services: []*spec.Service{svcIn("b/b.proto"), svcIn("b/b.proto"), svcIn("a/a.proto")}},
		{Services: []*spec.Service{svcIn("a/a.proto"), svcIn("c/c.proto")}},
	}}
	want := []string{"a/a.proto", "b/b.proto", "c/c.proto"}
	if got := modelSources(model); !reflect.DeepEqual(got, want) {
		t.Fatalf("modelSources = %v, want %v", got, want)
	}
}
