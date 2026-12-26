// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/plugintest"
	"github.com/the-protobuf-project/kiln/abi/go/pluginv1"
)

// TestKilnVersions: what the minimum kiln lets through and what it refuses.
func TestKilnVersions(t *testing.T) {
	for _, c := range []struct {
		version  string
		attached bool
		ok       bool
	}{
		{"0.4.2", true, true},
		{"v0.4.2", false, true},
		{"0.4.2+meta", false, true},
		{"0.4.3", false, true},
		{"0.4.10", false, true},
		{"0.5.0", false, true},
		{"0.5.0-dev", false, true},
		{"1.0.0", false, true},
		{"0.4.2-rc.1", false, false},
		{"0.4.1", false, false},
		{"0.4.1+0.4.9", false, false},
		{"0.4.0", true, false},
		{"0.3.9", false, false},
		{"0.0.0-dev", false, false},
		{"", true, true},
		{"", false, false},
		{"dev", true, false},
		{"0.4", false, false},
		{"0.4.x", false, false},
		{"0.04.2", false, false},
		{"0.4.-1", false, false},
	} {
		err := checkKilnVersion(c.version, c.attached)
		if (err == nil) != c.ok {
			t.Errorf("version %q attached=%v: %v, want ok=%v", c.version, c.attached, err, c.ok)
		}
	}
}

// TestKilnRefusalText: the refusal names the version needed and the one found.
func TestKilnRefusalText(t *testing.T) {
	err := checkKilnVersion("0.4.1", true)
	want := "service: this plugin needs kiln 0.4.2 or later, and found kiln 0.4.1; upgrade kiln"
	if err == nil || err.Error() != want {
		t.Errorf("%v, want %q", err, want)
	}
}

// versioned is req (as plugintest makes it) with kiln's version in its Context.
func versioned(t *testing.T, req []byte, version string) []byte {
	t.Helper()
	var a pluginv1.Attachment
	if err := proto.Unmarshal(req, &a); err != nil || a.KilnContext == nil {
		t.Fatalf("no Context: %v", err)
	}
	a.KilnContext.KilnVersion = version
	a.ProtoReflect().SetUnknown(nil) // the request's own fields
	data, err := proto.Marshal(&a)
	if err != nil {
		t.Fatal(err)
	}
	return append(plugintest.Detach(t, req), data...)
}

// TestKilnSent: a kiln that sends its version with the request is checked
// before anything is read from the graph.
func TestKilnSent(t *testing.T) {
	req := plugintest.Request(t, "testdata/options_all/proto", goOK)
	for version, want := range map[string]string{
		"0.4.1": "service: this plugin needs kiln 0.4.2 or later, and found kiln 0.4.1",
		"0.4.0": "service: this plugin needs kiln 0.4.2 or later, and found kiln 0.4.0",
		"0.4.2": "",
		"":      "",
	} {
		var out bytes.Buffer
		if err := options.Serve(bytes.NewReader(versioned(t, req, version)), &out, generate); err != nil {
			t.Fatal(err)
		}
		resp := &pluginpb.CodeGeneratorResponse{}
		if err := proto.Unmarshal(out.Bytes(), resp); err != nil {
			t.Fatal(err)
		}
		if want == "" && resp.GetError() != "" || !strings.HasPrefix(resp.GetError(), want) {
			t.Errorf("kiln %q: error %q, want %q", version, resp.GetError(), want)
		}
	}
}
