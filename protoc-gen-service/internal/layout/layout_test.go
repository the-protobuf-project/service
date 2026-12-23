// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
)

// TestOpenIsTheSeam: until P4, a run that needs the layout ends with one
// error, and the error names the seam.
func TestOpenIsTheSeam(t *testing.T) {
	l, err := layout.Open(nil, nil)
	if l != nil || !errors.Is(err, layout.ErrSeam) {
		t.Fatalf("Open = %v, %v, want the seam's error", l, err)
	}
	if !strings.Contains(err.Error(), "SEAM(P4)") || !strings.HasPrefix(err.Error(), "service: ") {
		t.Errorf("the error does not name the seam: %v", err)
	}
}
