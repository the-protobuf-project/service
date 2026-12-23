// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import "testing"

// TestDir: the expected directories are what the frozen protoc-gen-store
// v1.10.1 wrote to repository/ for a datasource database of that name (the
// case entity_options_store with the database renamed), and what the source
// says: gopkg.Dir is naming.GoPackage, ToLower(ReplaceAll(s, "_", "")).
func TestDir(t *testing.T) {
	for _, c := range []struct{ database, want string }{
		{"shop_db", "shopdb"},
		{"Shop_DB", "shopdb"},
		{"shop2_db", "shop2db"},
		{"a__b", "ab"},
		{"_x", "x"},
		{"my_shop-db", "myshop-db"},
		{"9shop", "9shop"},
		{"shop", "shop"},
	} {
		if got := Dir(c.database); got != c.want {
			t.Errorf("Dir(%q) = %q, want %q", c.database, got, c.want)
		}
	}
}
