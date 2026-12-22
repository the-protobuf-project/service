// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicepbv1_test

// The store#87 guard. servicepbv1 and the Buf SDK package of service.v1
// register the same files (service/v1/*.proto) and the same extensions
// (53000-53006 on the google.protobuf option messages) with protobuf-go, so a
// binary that links both panics during init. This module uses servicepbv1
// only; the test fails if any binary or test binary of it links both.
//
// Only the root module is checked. examples/ is a module of its own that does
// not resolve without a runtime-go workspace (README, "Developing"), so go
// list cannot run there; its generated code reaches this package through a
// go_package override.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
)

const (
	// local is this package.
	local = "github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
	// bufSDK is the prefix of the Buf SDK packages of the service module.
	bufSDK = "buf.build/gen/go/the-protobuf-project/service/"
)

type pkg struct {
	ImportPath string
	Name       string
	Deps       []string
}

// bothLinked returns the packages of list that link local and a Buf SDK
// package of service.v1, with the SDK packages each one links.
func bothLinked(list []pkg) map[string][]string {
	out := map[string][]string{}
	for _, p := range list {
		var hasLocal bool
		var sdk []string
		for _, d := range append([]string{p.ImportPath}, p.Deps...) {
			switch {
			case d == local:
				hasLocal = true
			case strings.HasPrefix(d, bufSDK):
				sdk = append(sdk, d)
			}
		}
		if hasLocal && len(sdk) > 0 {
			sort.Strings(sdk)
			out[p.ImportPath] = sdk
		}
	}
	return out
}

// list runs go list -test over every package of the module in dir. Each main
// package and each test binary ("p.test") carries in Deps everything it links.
func list(t *testing.T, dir string) []pkg {
	t.Helper()
	cmd := exec.Command("go", "list", "-test", "-json=ImportPath,Name,Deps", "./...")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list in %s: %v\n%s", dir, err, stderr.String())
	}
	var pkgs []pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkg
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("go list in %s: %v", dir, err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// TestNoBinaryLinksBothPackages is the guard itself.
func TestNoBinaryLinksBothPackages(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	pkgs := list(t, root)
	linksLocal := 0
	for _, p := range pkgs {
		for _, d := range p.Deps {
			if d == local {
				linksLocal++
				break
			}
		}
	}
	for p, sdk := range bothLinked(pkgs) {
		t.Errorf("%s links %s and %s: both register service/v1/*.proto (store#87). Use %s only",
			p, local, strings.Join(sdk, ", "), local)
	}
	// The guard reads real dependency lists: the plugin and its tests link
	// this package.
	if linksLocal == 0 {
		t.Fatalf("no package of %s links %s; go list returned nothing useful", root, local)
	}
}

// TestBothLinkedDetects proves the check is not vacuous: a synthetic list in
// which one binary links both packages fails it, the others do not.
func TestBothLinkedDetects(t *testing.T) {
	got := bothLinked([]pkg{
		{ImportPath: "a", Name: "main", Deps: []string{local, bufSDK + "protocolbuffers/go/service/v1"}},
		{ImportPath: "b", Name: "main", Deps: []string{local}},
		{ImportPath: "c", Name: "main", Deps: []string{bufSDK + "protocolbuffers/go/service/v1"}},
	})
	if len(got) != 1 || got["a"] == nil {
		t.Fatalf("bothLinked = %v, want only a", got)
	}
}

// TestRegistration checks that this package registers service.v1 under the
// file names other packages import it by, with the seven extensions.
func TestRegistration(t *testing.T) {
	for got, want := range map[string]string{
		servicepbv1.File_service_v1_annotations_proto.Path(): "service/v1/annotations.proto",
		servicepbv1.File_service_v1_service_proto.Path():     "service/v1/service.proto",
	} {
		if got != want {
			t.Errorf("file path = %q, want %q", got, want)
		}
	}
	for ext, want := range map[protoreflect.ExtensionType]protoreflect.FullName{
		servicepbv1.E_Service:     "service.v1.service",
		servicepbv1.E_Method:      "service.v1.method",
		servicepbv1.E_Event:       "service.v1.event",
		servicepbv1.E_Adapter:     "service.v1.adapter",
		servicepbv1.E_StateEvent:  "service.v1.state_event",
		servicepbv1.E_ErrorReason: "service.v1.error_reason",
		servicepbv1.E_ErrorDomain: "service.v1.error_domain",
	} {
		if got := ext.TypeDescriptor().FullName(); got != want {
			t.Errorf("extension = %q, want %q", got, want)
		}
	}
}
