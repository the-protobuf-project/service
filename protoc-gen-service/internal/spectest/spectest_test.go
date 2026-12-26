// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spectest

import (
	"strings"
	"testing"
)

func TestFirstDiff(t *testing.T) {
	if got := firstDiff("a\nb\n", "a\nb\n"); got != "" {
		t.Errorf("equal texts differ: %q", got)
	}
	for _, c := range []struct{ want, got, in string }{
		{"a\nb\n", "a\nc\n", "line 2"},
		{"a\nb\n", "a\n", "line 2"},
		{"a\n", "a\nb\n", "line 2"},
	} {
		if d := firstDiff(c.want, c.got); !strings.HasPrefix(d, c.in) {
			t.Errorf("firstDiff(%q, %q) = %q, want it to start with %q", c.want, c.got, d, c.in)
		}
	}
}
