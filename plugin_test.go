// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package service

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

// manifest is the shape of plugin.yaml: what the plugin is and what it takes,
// for anything that composes plugins.
type manifest struct {
	Provides    string            `yaml:"provides"`
	Requires    []string          `yaml:"requires"`
	Annotations map[string]string `yaml:"annotations"`
	Runtime     struct {
		Go string `yaml:"go"`
	} `yaml:"runtime"`
	Facets struct {
		Reads         []string `yaml:"reads"`
		OptionalReads []string `yaml:"optional_reads"`
	} `yaml:"facets"`
	Outputs []string `yaml:"outputs"`
}

// TestManifest keeps plugin.yaml parseable, with no key this test does not
// know, and says what the plugin is (the vocabulary service) and what it takes
// (protoc-gen-store's repositories, the service.v1 and entity.v1 annotations).
func TestManifest(t *testing.T) {
	data, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("plugin.yaml: %v", err)
	}
	if m.Provides != "service" {
		t.Errorf("provides = %q, want service", m.Provides)
	}
	if want := []string{"store"}; !reflect.DeepEqual(m.Requires, want) {
		t.Errorf("requires = %v, want %v", m.Requires, want)
	}
	wantAnnotations := map[string]string{
		"buf.build/the-protobuf-project/service": "^0",
		"buf.build/the-protobuf-project/entity":  "^1",
	}
	if !reflect.DeepEqual(m.Annotations, wantAnnotations) {
		t.Errorf("annotations = %v, want %v", m.Annotations, wantAnnotations)
	}
	if m.Runtime.Go == "" {
		t.Error("runtime.go is empty: say which Go the generated code needs")
	}
	if len(m.Facets.Reads) != 0 || len(m.Facets.OptionalReads) != 0 {
		t.Errorf("facets reads %v, optional_reads %v: this plugin reads no facet", m.Facets.Reads, m.Facets.OptionalReads)
	}
	if want := []string{"**/*.go", "**/*.md"}; !reflect.DeepEqual(m.Outputs, want) {
		t.Errorf("outputs = %v, want %v", m.Outputs, want)
	}
}
