// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
)

// tenantProto is the file the cases below reach a resource through, and must
// not generate.
const tenantProto = "tenancy/v1/tenant.proto"

// TestCasesBuild: kiln builds the request of every case of testdata,
// including the ones with an imports/ directory (kiln#71), and the file of an
// import that is not generated is in proto_file and never in file_to_generate.
func TestCasesBuild(t *testing.T) {
	withImport := map[string]bool{"resource_import": true, "resource_import_store": true, "resource_import_rust": true, "resource_import_layout_store": true}
	seen := 0
	for _, c := range plugintest.Cases(t, "testdata") {
		t.Run(c.Name, func(t *testing.T) {
			req := &pluginpb.CodeGeneratorRequest{}
			if err := proto.Unmarshal(plugintest.Request(t, c.Protos, c.Param, c.Imports), req); err != nil {
				t.Fatal(err)
			}
			if len(req.GetFileToGenerate()) == 0 {
				t.Error("file_to_generate is empty")
			}
			var held []string
			for _, f := range req.GetProtoFile() {
				held = append(held, f.GetName())
			}
			if got := slices.Contains(held, tenantProto); got != withImport[c.Name] {
				t.Errorf("proto_file holds %s = %v, want %v", tenantProto, got, withImport[c.Name])
			}
			if slices.Contains(req.GetFileToGenerate(), tenantProto) {
				t.Errorf("file_to_generate holds %s: %v", tenantProto, req.GetFileToGenerate())
			}
			if withImport[c.Name] {
				seen++
				if c.Imports == "" {
					t.Error("the case has no imports/")
				}
			}
		})
	}
	if seen != len(withImport) {
		t.Errorf("found %d of the %d cases with imports/", seen, len(withImport))
	}
}
