// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// The elements of the request that the model holds: what the old model held as
// the Go plugin framework's Message, Field, Enum, EnumValue, Service and Method. Each gives
// its proto full name, its descriptor (what options and kinds a descriptor
// answers), its node of kiln's graph, the file that declares it, and its Go
// names (internal/goseam). For lang=rust the Go import paths are synthetic;
// the Go names are still those of protoc-gen-go.

// Message is a message of the request.
type Message struct {
	// FullName is the proto full name ("acme.v1.Book.Chapter"), Name the last
	// part of it ("Chapter").
	FullName, Name string
	// File is the path of the proto file that declares it.
	File string
	Desc protoreflect.MessageDescriptor
	IR   *irv1.Message
	// Go is its Go type: the import path of its package and its name
	// ("Book_Chapter"). The old GoIdent.
	Go gonames.Ident
	// Fields are its fields in declaration order.
	Fields []*Field
}

// Field returns the field named name (its proto name), or nil.
func (m *Message) Field(name string) *Field {
	if m == nil {
		return nil
	}
	for _, f := range m.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Field is a field of a message.
type Field struct {
	// FullName is "acme.v1.Book.author_id", Name its proto name ("author_id").
	FullName, Name string
	Desc           protoreflect.FieldDescriptor
	IR             *irv1.Field
	// GoName is its struct field in Go ("AuthorId"), Getter its getter
	// ("GetAuthorId").
	GoName, Getter string
}

// Enum is an enum of the request.
type Enum struct {
	FullName, Name string
	File           string
	Desc           protoreflect.EnumDescriptor
	IR             *irv1.Enum
	// Go is its Go type.
	Go gonames.Ident
	// Values are its values in declaration order.
	Values []*EnumValue
}

// EnumValue is a value of an enum.
type EnumValue struct {
	// FullName is the name of a value in the proto, beside its enum:
	// "acme.v1.Book.HARDCOVER" for value HARDCOVER of Book.Format.
	FullName, Name string
	Number         int32
	Desc           protoreflect.EnumValueDescriptor
	IR             *irv1.EnumValue
	// Go is its Go constant, Alias the constant that is also written under
	// strip_enum_prefix = GENERATE_BOTH, the zero Ident otherwise.
	Go, Alias gonames.Ident
}

// ServiceDecl is a service as the proto declares it.
type ServiceDecl struct {
	FullName, Name string
	// File is the path of the proto file that declares it.
	File string
	Desc protoreflect.ServiceDescriptor
	IR   *irv1.Service
}

// MethodDecl is a method as the proto declares it.
type MethodDecl struct {
	// FullName is "acme.v1.Library.GetBook", Name its proto name, GoName its
	// Go name.
	FullName, Name, GoName string
	Desc                   protoreflect.MethodDescriptor
	IR                     *irv1.Method
	// Input and Output are its request and response messages.
	Input, Output *Message
	// ClientStreaming and ServerStreaming say which side streams.
	ClientStreaming, ServerStreaming bool
}
