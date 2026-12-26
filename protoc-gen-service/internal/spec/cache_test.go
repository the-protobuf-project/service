// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"testing"

	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// TestCacheOf: (cache.v1.cache) is read from the raw value of the option.
func TestCacheOf(t *testing.T) {
	list := protowire.AppendTag(nil, cacheListEnabled, protowire.VarintType)
	list = protowire.AppendVarint(list, 1)
	both := protowire.AppendTag(nil, cacheEnabled, protowire.VarintType)
	both = protowire.AppendVarint(both, 1)
	both = protowire.AppendTag(both, cacheListField, protowire.BytesType)
	both = protowire.AppendBytes(both, list)
	listOnly := protowire.AppendTag(nil, cacheListField, protowire.BytesType)
	listOnly = protowire.AppendBytes(listOnly, list)

	// enc encodes enabled=a then enabled=b, as one value carrying both.
	enc := func(num protowire.Number, vals ...uint64) []byte {
		var b []byte
		for _, v := range vals {
			b = protowire.AppendTag(b, num, protowire.VarintType)
			b = protowire.AppendVarint(b, v)
		}
		return b
	}
	wrap := func(inner []byte) []byte {
		b := protowire.AppendTag(nil, cacheListField, protowire.BytesType)
		return protowire.AppendBytes(b, inner)
	}

	msg := func(name string, v []byte) *Message {
		m := &irv1.Message{}
		m.Options = []irv1.Option{{Name: name, Value: v}}
		return &Message{IR: m}
	}
	for _, c := range []struct {
		name string
		m    *Message
		want Cache
	}{
		{"none", &Message{}, Cache{}},
		{"other option", msg("other.v1.x", both), Cache{}},
		{"both", msg(cacheOption, both), Cache{Records: true, List: true}},
		{"list only", msg(cacheOption, listOnly), Cache{List: true}},
		{"records true then false", msg(cacheOption, enc(cacheEnabled, 1, 0)), Cache{}},
		{"records false then true", msg(cacheOption, enc(cacheEnabled, 0, 1)), Cache{Records: true}},
		{"list true then false", msg(cacheOption, wrap(enc(cacheListEnabled, 1, 0))), Cache{}},
		{"list false then true", msg(cacheOption, wrap(enc(cacheListEnabled, 0, 1))), Cache{List: true}},
	} {
		if got := CacheOf(c.m); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
