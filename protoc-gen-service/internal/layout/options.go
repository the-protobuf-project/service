// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// The entity.v1 options this package reads, by their full names in kiln's
// graph, and the fields of each by number (entity/v1/*.proto of store v1.10.1).
// They are decoded from the encoded value kiln carries, as protoc-gen-cache's
// options are: no Go package of entity.v1 is linked.
const (
	nameDatasource = "entity.v1.datasource" // FileOptions, 51000
	nameTable      = "entity.v1.table"      // MessageOptions, 51001
	nameColumn     = "entity.v1.column"     // FieldOptions, 51002

	dsDatabase, dsSchema, dsProvider = 1, 2, 4 // DatasourceOptions.database, schema, provider
	tableName, tableSkip, tableID    = 1, 2, 3 // TableOptions.table, skip, id
	columnName, columnSkip           = 1, 2    // ColumnOptions.column, skip

	idULID, idUUID = 1, 2 // IdStrategy
)

// datasource is (entity.v1.datasource) of a file. url is not read: nothing
// here names a thing by it.
type datasource struct {
	database, schema, provider string
}

// tableOptions is (entity.v1.table) of a message.
type tableOptions struct {
	table string
	skip  bool
	id    int // 0 unspecified, idULID or idUUID
}

// columnOptions is (entity.v1.column) of a field.
type columnOptions struct {
	column string
	skip   bool
}

func readDatasource(n irv1.Node) (d datasource) {
	graph.OptionFields(n, nameDatasource, func(f graph.Field) {
		switch {
		case f.Num == dsDatabase && f.IsBytes:
			d.database = string(f.B)
		case f.Num == dsSchema && f.IsBytes:
			d.schema = string(f.B)
		case f.Num == dsProvider && f.IsBytes:
			d.provider = string(f.B)
		}
	})
	return d
}

func readTable(n irv1.Node) (t tableOptions) {
	graph.OptionFields(n, nameTable, func(f graph.Field) {
		switch {
		case f.Num == tableName && f.IsBytes:
			t.table = string(f.B)
		case f.Num == tableSkip && !f.IsBytes:
			t.skip = f.X != 0
		case f.Num == tableID && !f.IsBytes:
			t.id = int(f.X)
		}
	})
	if t.id != idULID && t.id != idUUID {
		t.id = 0
	}
	return t
}

func readColumn(n irv1.Node) (c columnOptions) {
	graph.OptionFields(n, nameColumn, func(f graph.Field) {
		switch {
		case f.Num == columnName && f.IsBytes:
			c.column = string(f.B)
		case f.Num == columnSkip && !f.IsBytes:
			c.skip = f.X != 0
		}
	})
	return c
}
