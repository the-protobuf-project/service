// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// runOn serves the plugin on the protos of the directory dir with the parameter
// param, and returns the error of the response.
func runOn(t *testing.T, dir, param string) string {
	t.Helper()
	req := plugintest.Request(t, filepath.Join(dir, "proto"), param)
	var out bytes.Buffer
	if err := options.Serve(bytes.NewReader(req), &out, generate); err != nil {
		t.Fatal(err)
	}
	resp := &pluginpb.CodeGeneratorResponse{}
	if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
		t.Fatal(err)
	}
	return resp.GetError()
}

// TestModelErrors: the three cases of testdata/_errors, a service.v1 option the
// model refuses, end the run with the text the old plugin gave
// (testdata/_errors/CASE/error, as protoc prints it).
func TestModelErrors(t *testing.T) {
	dirs, err := filepath.Glob("testdata/_errors/*")
	if err != nil || len(dirs) != 3 {
		t.Fatalf("the cases of _errors: %v, %v", dirs, err)
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			text, err := os.ReadFile(filepath.Join(dir, "error"))
			if err != nil {
				t.Fatal(err)
			}
			// protokit's "warning:" lines come before the error in some of them.
			var want string
			for _, line := range strings.Split(string(text), "\n") {
				if s, ok := strings.CutPrefix(line, "--service_out: "); ok {
					want = s
				}
			}
			param, err := os.ReadFile(filepath.Join(dir, "params"))
			if err != nil {
				t.Fatal(err)
			}
			if got := runOn(t, dir, strings.TrimSpace(string(param))); got != want {
				t.Errorf("error %q, want %q", got, want)
			}
		})
	}
}

// TestParametersBeforeTheModel: the parameter and config checks come before
// the model's, as in the old plugin: a case whose model is refused is refused
// for its parameters when they are wrong.
func TestParametersBeforeTheModel(t *testing.T) {
	const dir = "testdata/_errors/bad_code"
	param, err := os.ReadFile(filepath.Join(dir, "params"))
	if err != nil {
		t.Fatal(err)
	}
	p := strings.TrimSpace(string(param))
	for _, c := range []struct{ name, param, want string }{
		{"no go_module", strings.Replace(p, "go_module=example.com/gen/service,", "", 1), "service: the go_module opt is required"},
		{"cache without store", p + ",cache=true", "service: cache=true requires store=true"},
		{"a config that is missing", p + ",config=nosuch.yaml", "service: read config nosuch.yaml: "},
		{"not a Rust module", p + ",lang=rust,rust_proto_module=a::", "service: invalid Rust module path"},
	} {
		if got := runOn(t, dir, c.param); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: error %q, want it to start with %q", c.name, got, c.want)
		}
	}
}

// TestStoreIsTheSeam: a run that persists through the store's repositories
// needs the layout, which is SEAM(P4): one error that names the seam, whether
// or not the model has an error of its own. A run that does not, never asks.
func TestStoreIsTheSeam(t *testing.T) {
	const dir = "testdata/booking"
	param, err := os.ReadFile(filepath.Join(dir, "params"))
	if err != nil {
		t.Fatal(err)
	}
	p := strings.TrimSpace(string(param))
	if got := runOn(t, dir, p); !strings.Contains(got, "SEAM(P4)") || !strings.HasPrefix(got, "service: store=true needs the layout") {
		t.Errorf("store=true: error %q, want the seam's", got)
	}
	handler := strings.Replace(p, ",store=true", "", 1)
	if got := runOn(t, dir, handler); !strings.HasPrefix(got, "service: the kiln port has no generator for lang=go yet") {
		t.Errorf("without store: error %q, want the registry's", got)
	}
}
