// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import "strings"

// Dir is the Go directory, and so the import path element, that
// protoc-gen-store v1.10.1 writes a database to: gopkg.Dir, which is
// naming.GoPackage, which is the name lowercased with its underscores
// dropped. "shop_db" is "shopdb", "Shop_DB" is "shopdb". Nothing else changes
// (a dash and a leading digit stay), and the schema directory below it
// follows the same rule (Repository.Package). The database itself keeps its
// name, in the tables and in the headers.
func Dir(database string) string {
	return strings.ToLower(strings.ReplaceAll(database, "_", ""))
}
