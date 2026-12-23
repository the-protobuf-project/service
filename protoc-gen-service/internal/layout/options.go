// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"google.golang.org/protobuf/encoding/protowire"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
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
	forEach(n, nameDatasource, func(f field) {
		switch {
		case f.num == dsDatabase && f.isBytes:
			d.database = string(f.b)
		case f.num == dsSchema && f.isBytes:
			d.schema = string(f.b)
		case f.num == dsProvider && f.isBytes:
			d.provider = string(f.b)
		}
	})
	return d
}

func readTable(n irv1.Node) (t tableOptions) {
	forEach(n, nameTable, func(f field) {
		switch {
		case f.num == tableName && f.isBytes:
			t.table = string(f.b)
		case f.num == tableSkip && !f.isBytes:
			t.skip = f.x != 0
		case f.num == tableID && !f.isBytes:
			t.id = int(f.x)
		}
	})
	if t.id != idULID && t.id != idUUID {
		t.id = 0
	}
	return t
}

func readColumn(n irv1.Node) (c columnOptions) {
	forEach(n, nameColumn, func(f field) {
		switch {
		case f.num == columnName && f.isBytes:
			c.column = string(f.b)
		case f.num == columnSkip && !f.isBytes:
			c.skip = f.x != 0
		}
	})
	return c
}

// field is one field of an encoded message: a varint (x) or the bytes of a
// length-delimited one (b).
type field struct {
	num     protowire.Number
	isBytes bool
	b       []byte
	x       uint64
}

// forEach calls f for every field of every value of the option name of n, in
// order, as a protobuf merge would see them. A value that does not parse
// ends where it stops.
func forEach(n irv1.Node, name string, f func(field)) {
	for _, o := range n.Options {
		if o.Name != name {
			continue
		}
		b := o.Value
		for len(b) > 0 {
			num, typ, l := protowire.ConsumeTag(b)
			if l < 0 {
				break
			}
			b = b[l:]
			fd := field{num: num}
			switch typ {
			case protowire.VarintType:
				fd.x, l = protowire.ConsumeVarint(b)
			case protowire.BytesType:
				fd.isBytes = true
				fd.b, l = protowire.ConsumeBytes(b)
			default:
				l = protowire.ConsumeFieldValue(num, typ, b)
				fd.num = 0
			}
			if l < 0 {
				break
			}
			b = b[l:]
			f(fd)
		}
	}
}
