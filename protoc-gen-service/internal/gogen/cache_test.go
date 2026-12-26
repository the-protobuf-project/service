// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import (
	"testing"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// TestCachePackage: the cache package of a resource of the database "shop_db"
// is in the directory shop_db, the raw name. protoc-gen-cache v0.6.0
// (plugin/generator/target.go: rel := path.Join(db.Name, s.GoPackage, "cache.go"),
// and the same for list.go) writes there, while the store's package of the
// same resource is repository/shopdb/shop (layout.Dir).
func TestCachePackage(t *testing.T) {
	r := &spec.Resource{
		Database:   "shop_db",
		Repository: spec.GoPkg{Path: "example.com/gen/repository/shopdb/shop", Name: "shop"},
	}
	path, name := cachePackage("example.com/gen/cache", r)
	if want := "example.com/gen/cache/shop_db/shopcache"; path != want || name != "shopcache" {
		t.Errorf("cachePackage = %q, %q; want %q, shopcache", path, name, want)
	}
}
