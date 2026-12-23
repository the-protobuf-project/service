// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// moduleNode is one Rust module of the tree of mod.rs files: the modules of
// the proto package it stands for (exports), and its sub-packages (children).
type moduleNode struct {
	children map[string]*moduleNode
	exports  []string
}

func newModuleNode() *moduleNode { return &moduleNode{children: map[string]*moduleNode{}} }

// modules writes the mod.rs of n, in dir, and of every module below it.
func (t *Target) modules(n *moduleNode, dir string) error {
	var out strings.Builder
	if dir == "" {
		// The runtime the services build on, under the name they use for it.
		fmt.Fprintf(&out, "pub use %s as servicex;\n\n", t.Settings.ServicexModule)
		if t.Settings.App != "" {
			out.WriteString("pub mod app;\n\n")
		}
	}
	sort.Strings(n.exports)
	seen := map[string]bool{}
	for _, name := range n.exports {
		if seen[name] || n.children[name] != nil {
			return fmt.Errorf("service: duplicate Rust module %s/%s", dir, name)
		}
		seen[name] = true
		fmt.Fprintf(&out, "mod %s;\npub use %s::*;\n\n", name, name)
	}
	keys := make([]string, 0, len(n.children))
	for name := range n.children {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		if dir == "" && name == "servicex" {
			return fmt.Errorf("service: proto package conflicts with Rust servicex module")
		}
		fmt.Fprintf(&out, "pub mod %s;\n", name)
		if err := t.modules(n.children[name], path.Join(dir, strings.TrimPrefix(name, "r#"))); err != nil {
			return err
		}
	}
	return t.emit(path.Join(dir, "mod.rs"), nil, "Generated service module exports.", out.String())
}
