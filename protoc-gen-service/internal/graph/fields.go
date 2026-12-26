// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// Field is one field of an encoded option value: a varint (X) or the bytes of
// a length-delimited field (B, with IsBytes). Fields of other wire types are
// not given.
type Field struct {
	Num     protowire.Number
	IsBytes bool
	B       []byte
	X       uint64
}

// Fields calls f for every field of the encoded message b, in order, as a
// protobuf merge would see them. A value that does not parse ends where it
// stops.
func Fields(b []byte, f func(Field)) {
	for len(b) > 0 {
		num, typ, l := protowire.ConsumeTag(b)
		if l < 0 {
			return
		}
		b = b[l:]
		fd := Field{Num: num}
		switch typ {
		case protowire.VarintType:
			fd.X, l = protowire.ConsumeVarint(b)
		case protowire.BytesType:
			fd.IsBytes = true
			fd.B, l = protowire.ConsumeBytes(b)
		default:
			l = protowire.ConsumeFieldValue(num, typ, b)
		}
		if l < 0 {
			return
		}
		b = b[l:]
		if typ == protowire.VarintType || typ == protowire.BytesType {
			f(fd)
		}
	}
}

// OptionFields calls f for every field of every value of the option name of
// n, in order.
func OptionFields(n irv1.Node, name string, f func(Field)) {
	for _, o := range n.Options {
		if o.Name == name {
			Fields(o.Value, f)
		}
	}
}
