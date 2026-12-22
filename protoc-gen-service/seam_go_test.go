// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// bookFile is lib/v1/book.proto, with goPackage as its go_package (none when
// it is empty): a message with a nested message and enum, a oneof, a field
// named after a method, an enum, and a service.
func bookFile(goPackage string) *descriptorpb.FileDescriptorProto {
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
	field := func(name string, n int32, oneof *int32) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{
			Name: proto.String(name), Number: proto.Int32(n), Type: str,
			Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(), OneofIndex: oneof,
		}
	}
	value := func(name string, n int32) *descriptorpb.EnumValueDescriptorProto {
		return &descriptorpb.EnumValueDescriptorProto{Name: proto.String(name), Number: proto.Int32(n)}
	}
	f := &descriptorpb.FileDescriptorProto{
		Name: proto.String("lib/v1/book.proto"), Package: proto.String("lib.v1"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name:       proto.String("Book"),
			Field:      []*descriptorpb.FieldDescriptorProto{field("author_id", 1, nil), field("reset", 2, nil), field("isbn", 3, proto.Int32(0))},
			OneofDecl:  []*descriptorpb.OneofDescriptorProto{{Name: proto.String("kind")}},
			NestedType: []*descriptorpb.DescriptorProto{{Name: proto.String("Chapter")}},
			EnumType: []*descriptorpb.EnumDescriptorProto{{Name: proto.String("Format"),
				Value: []*descriptorpb.EnumValueDescriptorProto{value("FORMAT_UNSPECIFIED", 0), value("HARDCOVER", 1)}}},
		}},
		EnumType: []*descriptorpb.EnumDescriptorProto{{Name: proto.String("Color"),
			Value: []*descriptorpb.EnumValueDescriptorProto{value("COLOR_UNSPECIFIED", 0), value("COLOR_RED", 1)}}},
		Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("BookService"),
			Method: []*descriptorpb.MethodDescriptorProto{{Name: proto.String("GetBook"), InputType: proto.String(".lib.v1.Book"), OutputType: proto.String(".lib.v1.Book")}}}},
	}
	if goPackage != "" {
		f.Options = &descriptorpb.FileOptions{GoPackage: proto.String(goPackage)}
	}
	return f
}

// goGen is the run of a plugin for the file book, with the parameter param.
func goGen(t *testing.T, param string, book *descriptorpb.FileDescriptorProto) *plugin.Gen {
	t.Helper()
	files, err := protodesc.NewFiles(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{book}})
	if err != nil {
		t.Fatal(err)
	}
	req := &pluginpb.CodeGeneratorRequest{Parameter: proto.String(param), FileToGenerate: []string{book.GetName()}, ProtoFile: []*descriptorpb.FileDescriptorProto{book}}
	return &plugin.Gen{Request: req, Files: files}
}

// TestGoNamesElements: the Go names of every kind of element of bookFile, as
// protoc-gen-go v1.36 writes them (its documented names, not gonames' output
// copied).
func TestGoNamesElements(t *testing.T) {
	n, err := newGoNames(goGen(t, "", bookFile("example.com/lib/v1;libv1")), "go")
	if err != nil {
		t.Fatal(err)
	}
	id := func(i gonames.Ident, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return i.String()
	}
	for what, c := range map[string][2]string{
		"message":        {id(n.Message("lib.v1.Book")), `"example.com/lib/v1".Book`},
		"nested message": {id(n.Message("lib.v1.Book.Chapter")), `"example.com/lib/v1".Book_Chapter`},
		"nested enum":    {id(n.Enum("lib.v1.Book.Format")), `"example.com/lib/v1".Book_Format`},
		"top enum":       {id(n.Enum("lib.v1.Color")), `"example.com/lib/v1".Color`},
		"oneof wrapper":  {id(n.OneofWrapper("lib.v1.Book.isbn")), `"example.com/lib/v1".Book_Isbn`},
	} {
		if c[0] != c[1] {
			t.Errorf("%s: %s, want %s", what, c[0], c[1])
		}
	}
	// A value is named beside its enum in the proto, and after the message
	// around its enum, or else after the enum, in Go.
	for full, want := range map[string]string{
		"lib.v1.Book.HARDCOVER": "Book_HARDCOVER",
		"lib.v1.COLOR_RED":      "Color_COLOR_RED",
	} {
		v, alias, err := n.EnumValue(full)
		if err != nil || v.Name != want || alias.Name != "" {
			t.Errorf("EnumValue(%s) = %v, %v, %v, want %s and no alias", full, v, alias, err, want)
		}
	}
	for full, want := range map[string]string{"lib.v1.Book.author_id": "AuthorId", "lib.v1.Book.reset": "Reset_"} {
		name, getter, err := n.Field(full)
		if err != nil || name != want || getter != "Get"+want {
			t.Errorf("Field(%s) = %q, %q, %v, want %q and its getter", full, name, getter, err, want)
		}
	}
	if o, err := n.Oneof("lib.v1.Book.kind"); err != nil || o != "Kind" {
		t.Errorf("Oneof = %q, %v, want Kind", o, err)
	}
	if s, err := n.Service("lib.v1.BookService"); err != nil || s != "BookService" {
		t.Errorf("Service = %q, %v", s, err)
	}
	if m, err := n.Method("lib.v1.BookService.GetBook"); err != nil || m != "GetBook" {
		t.Errorf("Method = %q, %v", m, err)
	}
	f, err := n.File("lib/v1/book.proto")
	if err != nil || f.ImportPath != "example.com/lib/v1" || f.PackageName != "libv1" || f.Descriptor.Name != "File_lib_v1_book_proto" {
		t.Errorf("File = %+v, %v", f, err)
	}
}

// TestGoNamesLookupErrors: a name the request does not hold, or of another
// kind, is an error that says so.
func TestGoNamesLookupErrors(t *testing.T) {
	n, err := newGoNames(goGen(t, "", bookFile("example.com/lib/v1")), "go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.Message("lib.v1.Nope"); err == nil || !strings.Contains(err.Error(), `no message "lib.v1.Nope"`) {
		t.Errorf("unknown message: %v", err)
	}
	if _, err := n.Message("lib.v1.Color"); err == nil || !strings.Contains(err.Error(), "is not a message") {
		t.Errorf("an enum asked for as a message: %v", err)
	}
	if _, err := n.File("nope.proto"); err == nil {
		t.Error("unknown file: no error")
	}
}
