// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// serve runs the plugin on the request kiln makes for a case and returns the
// error of the response.
func serve(t *testing.T, param string) string {
	t.Helper()
	req := plugintest.Request(t, "testdata/options_all/proto", param)
	var out bytes.Buffer
	if err := options.Serve(bytes.NewReader(req), &out, generate); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.GetFile()) != 0 {
		t.Errorf("the skeleton wrote %d files", len(resp.GetFile()))
	}
	return resp.GetError()
}

// TestNoGeneratorYet: a valid request is refused, after validation, with one
// clear error from the registry seam (registry.go), for each language.
func TestNoGeneratorYet(t *testing.T) {
	for param, want := range map[string]string{
		goOK:                     "service: the kiln port has no generator for lang=go yet",
		"lang=rust":              "service: the kiln port has no generator for lang=rust yet",
		goOK + ",lang=c":         `service: unsupported lang "c" (use go or rust)`,
		"lang=rust,cache=true":   "service: cache=true requires store=true",
		"":                       "service: the go_module opt is required",
		goOK + ",paths=nowhere":  "service: the kiln port has no generator for lang=go yet",
		goOK + ",strict=anyrule": "service: the kiln port has no generator for lang=go yet",
	} {
		if got := serve(t, param); !strings.HasPrefix(got, want) {
			t.Errorf("%q: error %q, want it to start with %q", param, got, want)
		}
	}
}

// TestEditionsSupported: the response says which editions the plugin reads.
func TestEditionsSupported(t *testing.T) {
	req := plugintest.Request(t, "testdata/options_all/proto", goOK)
	var out bytes.Buffer
	if err := options.Serve(bytes.NewReader(req), &out, func(*plugin.Gen) error { return nil }); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	if resp.GetSupportedFeatures()&uint64(pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS) == 0 ||
		resp.GetMinimumEdition() == 0 || resp.GetMaximumEdition() == 0 {
		t.Errorf("response does not declare editions: %v", resp)
	}
}
