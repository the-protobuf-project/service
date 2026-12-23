// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"os"
	"testing"
)

// TestMain runs the tests in protoc-gen-service/, the directory of testdata/:
// the parameters of a case name their files relative to it (config=
// testdata/CASE/layout.yaml), as kiln plugin test and the baseline script run
// the plugin from there.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
