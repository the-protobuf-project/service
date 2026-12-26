// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// Generate writes the Rust files of model to g, in the order of the old
// generator: each package's services, errors, feeds and adapters, then the
// application shell, then every mod.rs.
func Generate(g *plugin.Gen, model *spec.Model, s Settings, version string) error {
	t := &Target{Settings: s, Version: version, g: g}
	if len(model.Packages) == 0 {
		return nil
	}
	tree := newModuleNode()
	for _, pkg := range model.Packages {
		if pkg.ProtoPackage == "" {
			return fmt.Errorf("service: Rust services require a proto package")
		}
		if err := t.pkg(tree, pkg); err != nil {
			return err
		}
	}
	if t.Settings.App != "" {
		if tree.children["app"] != nil {
			return fmt.Errorf("service: app=%s: a proto package named app conflicts with the Rust app module", t.Settings.App)
		}
		if err := t.renderApp(model); err != nil {
			return err
		}
	}
	return t.modules(tree, "")
}

// pkg writes the modules of one proto package and records them in tree.
func (t *Target) pkg(tree *moduleNode, pkg *spec.Package) error {
	n := tree
	for _, part := range strings.Split(pkg.ProtoPackage, ".") {
		part = ident(part)
		if n.children[part] == nil {
			n.children[part] = newModuleNode()
		}
		n = n.children[part]
	}
	parts := strings.Split(pkg.ProtoPackage, ".")
	for i, part := range parts {
		parts[i] = strings.TrimPrefix(ident(part), "r#")
	}
	dir := path.Join(parts...)
	sources := packageSources(pkg)
	emit := func(name, note string, body string, sources []string) error {
		if n.children[name] != nil {
			return fmt.Errorf("service: Rust module %s conflicts with a proto package", name)
		}
		n.exports = append(n.exports, name)
		imports := "use " + t.Settings.ServiceModule + "::servicex;\n"
		protoPath := t.Settings.ProtoModule
		for _, part := range strings.Split(pkg.ProtoPackage, ".") {
			protoPath += "::" + ident(part)
		}
		if strings.Contains(body, protoPath+"::") {
			body = strings.ReplaceAll(body, protoPath+"::", "pb::")
			imports += "use " + protoPath + " as pb;\n"
		}
		return t.emit(path.Join(dir, strings.TrimPrefix(name, "r#")+".rs"), sources, note, imports+"\n"+body)
	}
	for _, svc := range pkg.Services {
		var out strings.Builder
		if err := t.service(&out, svc); err != nil {
			return err
		}
		if err := emit(ident(svc.GoName), "AIP standard-method server for "+svc.FullName+".", out.String(), []string{svc.Proto.File}); err != nil {
			return err
		}
	}
	for _, section := range []struct {
		name, note string
		render     func(*strings.Builder) error
	}{
		{"errors", "Error reasons of package " + pkg.ProtoPackage + " (AIP-193).", func(b *strings.Builder) error { t.errors(b, pkg); return nil }},
		{"feeds", "Change feeds of package " + pkg.ProtoPackage + "'s resources.", func(b *strings.Builder) error { t.feeds(b, pkg); return nil }},
		{"adapters", "Store adapters over package " + pkg.ProtoPackage + "'s repositories.", func(b *strings.Builder) error { return t.adapters(b, pkg) }},
	} {
		var out strings.Builder
		if err := section.render(&out); err != nil {
			return err
		}
		if out.Len() != 0 {
			if err := emit(section.name, section.note, out.String(), sources); err != nil {
				return err
			}
		}
	}
	return nil
}

// packageSources are the proto files pkg's modules come from, sorted.
func packageSources(pkg *spec.Package) []string {
	seen := map[string]bool{}
	var out []string
	add := func(f string) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, s := range pkg.Services {
		add(s.Proto.File)
	}
	for _, r := range pkg.Feeds {
		add(r.Message.File)
	}
	for _, a := range pkg.Adapters {
		add(a.Resource.Message.File)
	}
	for _, e := range pkg.Errors {
		add(e.Enum.File)
	}
	sort.Strings(out)
	return out
}
