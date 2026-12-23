// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// moduleOf returns the value of module=, the last one when it is given twice,
// as protoc-gen-go's flag set kept it ("" when there is none).
func moduleOf(param string) string {
	module := ""
	for _, one := range strings.Split(param, ",") {
		if name, value, _ := strings.Cut(one, "="); name == "module" {
			module = value
		}
	}
	return module
}

// writer writes the files of a run and, with module=, trims the prefix from
// each file name and notes the first file that is outside the module: protoc-gen-go's framework refused such a
// file, naming the first in the order the files were generated in, after the
// generator had finished. The files are still written; the run is refused
// by check, so a generator's own error comes before it, as it did.
type writer struct {
	gen    *plugin.Gen
	module string
	bad    string
}

func newWriter(g *plugin.Gen) *writer {
	return &writer{gen: g, module: moduleOf(g.Param())}
}

// write adds a file to the response. With module= the file's name loses the
// prefix module+"/", as protoc-gen-go's framework trimmed it (the output
// directory then stands for the module); a file that does not start with it
// is written under its own name, and the run is refused by check.
func (w *writer) write(name string, content []byte) {
	if w.module != "" {
		if trimmed, ok := strings.CutPrefix(name, w.module+"/"); ok {
			name = trimmed
		} else if w.bad == "" {
			w.bad = name
		}
	}
	w.gen.Write(name, content)
}

// check is the refusal of a run that wrote a file outside module=.
func (w *writer) check() error {
	if w.bad == "" {
		return nil
	}
	return fmt.Errorf("%s: generated file does not match prefix %q", w.bad, w.module)
}
