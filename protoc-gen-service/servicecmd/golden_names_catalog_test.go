// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/goseam"
)

// catalog is every Go name the seam gives for the files of one request, built
// only through the seam's methods, by proto full name.
type catalog struct {
	names *goseam.Names
	// pkgs is the package name of each import path that is a package of a
	// proto file of the request.
	pkgs map[string]string
	// pathFiles are the proto files whose Go package each import path is.
	pathFiles map[string][]string
	// idents is, for each such import path, the names a package-qualified
	// selector may use, and why: what it is, or the rule that derives it.
	idents map[string]map[string]string
	// msgs holds the fields (and oneofs) and the getters of each message
	// type, wrappers the field a oneof wrapper type holds.
	msgs     map[gonames.Ident]*msgNames
	wrappers map[gonames.Ident]string
	// files is the number of proto files named, skipped the ones gonames knows
	// nothing of (imported only for their options).
	files, skipped int
}

type msgNames struct{ fields, getters map[string]bool }

// buildCatalog decodes the request of a case, builds the seam's names for
// it, and names every element of every file the seam knows.
func buildCatalog(t *testing.T, c plugintest.Case) *catalog {
	t.Helper()
	req := &pluginpb.CodeGeneratorRequest{}
	if err := proto.Unmarshal(plugintest.Request(t, c.Protos, c.Param, c.Imports), req); err != nil {
		t.Fatal(err)
	}
	files, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: req.ProtoFile})
	if err != nil {
		t.Fatal(err)
	}
	names, err := goseam.New(&plugin.Gen{Request: req, Files: files}, "go")
	if err != nil {
		t.Fatalf("the seam refuses the case: %v", err)
	}
	cat := &catalog{
		names: names, pkgs: map[string]string{}, pathFiles: map[string][]string{}, idents: map[string]map[string]string{},
		msgs: map[gonames.Ident]*msgNames{}, wrappers: map[gonames.Ident]string{},
	}
	files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		cat.addFile(t, fd)
		return true
	})
	return cat
}

func (c *catalog) must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// add records that name is selectable from the package of import path.
func (c *catalog) add(path, name, why string) {
	if c.idents[path] == nil {
		c.idents[path] = map[string]string{}
	}
	if _, ok := c.idents[path][name]; !ok {
		c.idents[path][name] = why
	}
}

func (c *catalog) addFile(t *testing.T, fd protoreflect.FileDescriptor) {
	f, err := c.names.File(fd.Path())
	if err != nil {
		c.skipped++
		return
	}
	c.files++
	c.pkgs[f.ImportPath] = f.PackageName
	c.pathFiles[f.ImportPath] = append(c.pathFiles[f.ImportPath], fd.Path())
	c.add(f.ImportPath, f.Descriptor.Name, "file descriptor")
	for i := range fd.Messages().Len() {
		c.addMessage(t, fd.Messages().Get(i))
	}
	for i := range fd.Enums().Len() {
		c.addEnum(t, fd.Enums().Get(i))
	}
	for i := range fd.Extensions().Len() {
		c.addExtension(t, fd.Extensions().Get(i))
	}
	for i := range fd.Services().Len() {
		c.addService(t, f.ImportPath, fd.Services().Get(i))
	}
}

func (c *catalog) addEnum(t *testing.T, ed protoreflect.EnumDescriptor) {
	id, err := c.names.Enum(string(ed.FullName()))
	c.must(t, err)
	c.add(id.ImportPath, id.Name, "enum")
	for i := range ed.Values().Len() {
		// A value's full name is beside its enum, not in it.
		v, alias, err := c.names.EnumValue(string(ed.Values().Get(i).FullName()))
		c.must(t, err)
		c.add(v.ImportPath, v.Name, "enum value")
		if alias.Name != "" {
			c.add(alias.ImportPath, alias.Name, "enum value alias")
		}
	}
}

func (c *catalog) addExtension(t *testing.T, xd protoreflect.ExtensionDescriptor) {
	id, err := c.names.Extension(string(xd.FullName()))
	c.must(t, err)
	c.add(id.ImportPath, id.Name, "extension")
}

func (c *catalog) addMessage(t *testing.T, md protoreflect.MessageDescriptor) {
	if md.IsMapEntry() {
		return
	}
	id, err := c.names.Message(string(md.FullName()))
	c.must(t, err)
	c.add(id.ImportPath, id.Name, "message")
	m := &msgNames{fields: map[string]bool{}, getters: map[string]bool{}}
	c.msgs[id] = m
	for i := range md.Fields().Len() {
		fd := md.Fields().Get(i)
		name, getter, err := c.names.Field(string(fd.FullName()))
		c.must(t, err)
		m.fields[name], m.getters[getter] = true, true
		if od := fd.ContainingOneof(); od != nil && !od.IsSynthetic() {
			w, err := c.names.OneofWrapper(string(fd.FullName()))
			c.must(t, err)
			c.add(w.ImportPath, w.Name, "oneof wrapper")
			c.wrappers[w] = name
		}
	}
	for i := range md.Oneofs().Len() {
		if od := md.Oneofs().Get(i); !od.IsSynthetic() {
			name, err := c.names.Oneof(string(od.FullName()))
			c.must(t, err)
			m.fields[name] = true
		}
	}
	for i := range md.Messages().Len() {
		c.addMessage(t, md.Messages().Get(i))
	}
	for i := range md.Enums().Len() {
		c.addEnum(t, md.Enums().Get(i))
	}
	for i := range md.Extensions().Len() {
		c.addExtension(t, md.Extensions().Get(i))
	}
}

// addService adds what protoc-gen-go-grpc and the other plugins that write
// into the package of the service's file derive from its name (see
// serviceRules).
func (c *catalog) addService(t *testing.T, path string, sd protoreflect.ServiceDescriptor) {
	s, err := c.names.Service(string(sd.FullName()))
	c.must(t, err)
	for _, r := range serviceRules {
		c.add(path, r.name(s), fmt.Sprintf("rule %q", r.label))
	}
}
