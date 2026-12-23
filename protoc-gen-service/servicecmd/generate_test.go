// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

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

// withoutGenerators runs f with an empty registry (registry.go), so that it
// holds whichever generators are registered, and puts the registry back.
func withoutGenerators(t *testing.T, f func()) {
	t.Helper()
	saved := generators
	generators = map[string]func(*run) error{}
	defer func() { generators = saved }()
	f()
}

// TestRegistrySeam: a valid request for a language with no registered
// generator is refused, after validation, with one clear error from the
// registry seam (registry.go). The registry is emptied for the test, so it is
// true whichever generators are registered.
func TestRegistrySeam(t *testing.T) {
	withoutGenerators(t, func() {
		for param, want := range map[string]string{
			goOK:                     "service: the kiln port has no generator for lang=go yet",
			"lang=rust":              "service: the kiln port has no generator for lang=rust yet",
			goOK + ",strict=anyrule": "service: the kiln port has no generator for lang=go yet",
		} {
			if got := serve(t, param); !strings.HasPrefix(got, want) {
				t.Errorf("%q: error %q, want it to start with %q", param, got, want)
			}
		}
	})
}

// TestUnregisteredLanguage: a language nobody registers is refused by the
// seam with the same one error, whatever else is registered.
func TestUnregisteredLanguage(t *testing.T) {
	err := generateLang(&run{params: &params{lang: "nobody-registers-this"}})
	if err == nil || err.Error() != "service: the kiln port has no generator for lang=nobody-registers-this yet" {
		t.Errorf("generateLang = %v", err)
	}
}

// TestValidationRefusals: a request that validation refuses is refused with
// the same text whichever generators are registered, because validation comes
// before the registry.
func TestValidationRefusals(t *testing.T) {
	for param, want := range map[string]string{
		goOK + ",lang=c":       `service: unsupported lang "c" (use go or rust)`,
		"lang=rust,cache=true": "service: cache=true requires store=true",
		"":                     "service: the go_module opt is required",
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
