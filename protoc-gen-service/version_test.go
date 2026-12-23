// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// inGoModule reports whether a go.mod sits in the working directory or above
// it, as under "go test"; under Bazel's sandbox there is none.
func inGoModule() bool {
	dir, err := os.Getwd()
	if err != nil {
		return false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// TestVersionFlag: a binary built with -ldflags "-X main.version=..." prints
// that version, as goreleaser builds it, with the "v" Go spells a version
// with (the main package of protoc-gen-service/).
func TestVersionFlag(t *testing.T) {
	if !inGoModule() {
		t.Skip("no go.mod above the working directory (Bazel sandbox): the version text is checked by servicecmd's unit test")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go tool on PATH: cannot build the binary")
	}
	bin := filepath.Join(t.TempDir(), "protoc-gen-service")
	build := exec.Command(goTool, "build", "-ldflags", "-X main.version=9.8.7", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	for _, flag := range []string{"-version", "--version"} {
		out, err := exec.Command(bin, flag).Output()
		if err != nil {
			t.Fatalf("%s %s: %v", bin, flag, err)
		}
		if got, want := strings.TrimSpace(string(out)), "protoc-gen-service v9.8.7"; got != want {
			t.Errorf("%s = %q, want %q", flag, got, want)
		}
	}
}
