// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/gonames"
)

// find is the element of the request with the proto full name full, as the
// kind T of descriptor, or an error naming what was asked for.
func find[T protoreflect.Descriptor](n *goNames, full, what string) (T, error) {
	var zero T
	d, err := n.files.FindDescriptorByName(protoreflect.FullName(full))
	if err != nil {
		return zero, fmt.Errorf("service: the request holds no %s %q", what, full)
	}
	t, ok := d.(T)
	if !ok {
		return zero, fmt.Errorf("service: %q is not a %s", full, what)
	}
	return t, nil
}

// Message is the Go type of the message with the full name full, nested ones
// included ("acme.v1.Book.Chapter" is Book_Chapter).
func (n *goNames) Message(full string) (gonames.Ident, error) {
	md, err := find[protoreflect.MessageDescriptor](n, full, "message")
	if err != nil {
		return gonames.Ident{}, err
	}
	return n.names.Message(md), nil
}

// Enum is the Go type of the enum with the full name full.
func (n *goNames) Enum(full string) (gonames.Ident, error) {
	ed, err := find[protoreflect.EnumDescriptor](n, full, "enum")
	if err != nil {
		return gonames.Ident{}, err
	}
	return n.names.Enum(ed), nil
}

// EnumValue is the Go constant of the enum value with the full name full
// ("acme.v1.Book.HARDCOVER": a value is named beside its enum, not in it),
// and the constant that is also written under strip_enum_prefix =
// GENERATE_BOTH, the zero Ident otherwise.
func (n *goNames) EnumValue(full string) (value, alias gonames.Ident, err error) {
	vd, err := find[protoreflect.EnumValueDescriptor](n, full, "enum value")
	if err != nil {
		return value, alias, err
	}
	return n.names.EnumValue(vd), n.names.EnumValueAlias(vd), nil
}

// Extension is the Go variable of the extension with the full name full.
func (n *goNames) Extension(full string) (gonames.Ident, error) {
	xd, err := find[protoreflect.ExtensionDescriptor](n, full, "extension")
	if err != nil {
		return gonames.Ident{}, err
	}
	return n.names.Extension(xd), nil
}

// Field is the struct field of the field with the full name full
// ("acme.v1.Book.author_id" is AuthorId) and its getter ("GetAuthorId").
func (n *goNames) Field(full string) (name, getter string, err error) {
	fd, err := find[protoreflect.FieldDescriptor](n, full, "field")
	if err != nil {
		return "", "", err
	}
	name = n.names.Field(fd)
	return name, "Get" + name, nil
}

// Oneof is the struct field of the oneof with the full name full.
func (n *goNames) Oneof(full string) (string, error) {
	od, err := find[protoreflect.OneofDescriptor](n, full, "oneof")
	if err != nil {
		return "", err
	}
	return n.names.Oneof(od), nil
}

// OneofWrapper is the struct type that holds the field with the full name
// full when it is the one set in its oneof ("Book_Isbn").
func (n *goNames) OneofWrapper(full string) (gonames.Ident, error) {
	fd, err := find[protoreflect.FieldDescriptor](n, full, "field")
	if err != nil {
		return gonames.Ident{}, err
	}
	return n.names.OneofWrapper(fd), nil
}

// Service is the Go name of the service with the full name full, which the
// names of protoc-gen-go-grpc and the others build on ("BookService").
func (n *goNames) Service(full string) (string, error) {
	sd, err := find[protoreflect.ServiceDescriptor](n, full, "service")
	if err != nil {
		return "", err
	}
	return n.names.Service(sd), nil
}

// Method is the Go name of the method with the full name full
// ("acme.v1.BookService.GetBook").
func (n *goNames) Method(full string) (string, error) {
	md, err := find[protoreflect.MethodDescriptor](n, full, "method")
	if err != nil {
		return "", err
	}
	return n.names.Method(md), nil
}
