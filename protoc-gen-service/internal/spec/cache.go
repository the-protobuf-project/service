// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

// cache.go answers what a message's (cache.v1.cache) switches are. The option
// is read from the encoded value kiln carries: protoc-gen-cache's types are
// not linked.

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// The cache.v1 option and fields read here, by number.
const (
	cacheOption      = "cache.v1.cache" // MessageOptions, 52001
	cacheEnabled     = 1                // CacheOptions.enabled
	cacheListField   = 7                // CacheOptions.list
	cacheListEnabled = 1                // ListCacheOptions.enabled
)

// Cache are a message's (cache.v1.cache) switches.
type Cache struct {
	// Records is (cache.v1.cache).enabled: records read one at a time.
	Records bool
	// List is (cache.v1.cache).list.enabled: List pages.
	List bool
}

// Any reports whether either cache is on.
func (c Cache) Any() bool { return c.Records || c.List }

// CacheOf reads m's (cache.v1.cache).
func CacheOf(m *Message) Cache {
	var out Cache
	if m == nil || m.IR == nil {
		return out
	}
	for _, o := range m.IR.Options {
		if o.Name != cacheOption {
			continue
		}
		// Within one value the last occurrence of a scalar wins; values and
		// list sub-messages are OR'd.
		records, _ := lastEnabled(o.Value, cacheEnabled)
		out.Records = out.Records || records
		graph.Fields(o.Value, func(f graph.Field) {
			if f.Num == cacheListField && f.IsBytes {
				list, _ := lastEnabled(f.B, cacheListEnabled)
				out.List = out.List || list
			}
		})
	}
	return out
}

// lastEnabled returns the bool field num of the encoded message b: the last
// occurrence wins. set reports whether it occurred at all.
func lastEnabled(b []byte, num protowire.Number) (on, set bool) {
	graph.Fields(b, func(f graph.Field) {
		if f.Num == num && !f.IsBytes {
			on, set = f.X != 0, true
		}
	})
	return on, set
}
