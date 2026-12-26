// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"google.golang.org/protobuf/encoding/protowire"
)

func TestResolve(t *testing.T) {
	no := false
	p := &Policy{
		StripVersion: true,
		Datasources: []DatasourceRule{
			{Match: "a.*", Database: "one", Schema: "{leaf}"},
			{Match: "a.**", Database: "two", SchemaDepth: 2, StripVersion: &no},
			{Match: "b.**", Database: "three", SchemaDepth: 9},
		},
	}
	for _, c := range []struct {
		pkg, db, schema string
		strip           bool
	}{
		{"a.shop", "one", "shop", true},
		{"a.shop.v1", "two", "a_shop", false},
		{"a", "two", "", false}, // "a.**" matches "a" itself; a depth of 2 is longer than the package
		{"b.c.d", "three", "", true},
		{"z.y", "", "", true},
	} {
		db, schema, strip := p.resolve(c.pkg)
		if db != c.db || schema != c.schema || strip != c.strip {
			t.Errorf("resolve(%q) = %q, %q, %v; want %q, %q, %v", c.pkg, db, schema, strip, c.db, c.schema, c.strip)
		}
	}
	if db, schema, strip := (*Policy)(nil).resolve("a.b"); db != "" || schema != "" || strip {
		t.Error("a nil policy has an opinion")
	}
}

func TestDocument(t *testing.T) {
	p := &Policy{Documents: []DocumentRule{{Match: "acme.v1.**"}, {Match: "other.Exact"}}}
	for full, want := range map[string]bool{"acme.v1.Address": true, "acme.v1.A.B": true, "acme.v2.Address": false, "other.Exact": true, "other.Exact.X": false} {
		if got := p.document(full); got != want {
			t.Errorf("document(%q) = %v", full, got)
		}
	}
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{"bookstore_v1": "bookstore", "a_b_v2beta1": "a_b", "v1": "v1", "calendar_app": "calendar_app", "shop_v": "shop_v"} {
		if got := stripVersion(in); got != want {
			t.Errorf("stripVersion(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"acme_calendar_v1": "calendar", "public": "public", "a_v1_v2": "a"} {
		if got := schemaDomain(in); got != want {
			t.Errorf("schemaDomain(%q) = %q, want %q", in, got, want)
		}
	}
	if s, tn := schemaTable("acme.v1/Book", "tomes"); s != "acme_v1" || tn != "tomes" {
		t.Errorf("schemaTable = %q, %q", s, tn)
	}
	if s, tn := schemaTable("Book", "tomes"); s != "public" || tn != "books" {
		t.Errorf("a type with no schema part takes no table name: %q, %q", s, tn)
	}
	long := strings.Repeat("a", 70)
	if got := fit(long); len(got) != maxIdentifier || fit(long+"b") == got || fit("short") != "short" {
		t.Errorf("fit(%q) = %q", long, got)
	}
	if got := scopedName("p.q.Outer.Inner", "p.q"); got != "OuterInner" {
		t.Errorf("scopedName = %q", got)
	}
}

func TestDeStutter(t *testing.T) {
	taken := map[string]bool{"schedule_exceptions": true, "schedules": true}
	for _, c := range []struct{ name, schema, want string }{
		{"schedule_exceptions", "schedule", "exceptions"},
		{"schedules", "schedule", "resource"},
		{"things", "schedule", "things"},
	} {
		if got := deStuttered(c.name, c.schema, taken); got != c.want {
			t.Errorf("deStuttered(%q, %q) = %q, want %q", c.name, c.schema, got, c.want)
		}
	}
	if !eponymous("bookings", "booking") || eponymous("booking_notes", "booking") || eponymous("x", "") {
		t.Error("eponymous")
	}
}

// opt is an irv1 option of the encoded value.
func opt(name string, value []byte) irv1.Node {
	return irv1.Node{Options: []irv1.Option{{Name: name, Value: value}}}
}

func TestOptions(t *testing.T) {
	var b []byte
	b = protowire.AppendTag(b, dsDatabase, protowire.BytesType)
	b = protowire.AppendString(b, "shop_db")
	b = protowire.AppendTag(b, 3, protowire.BytesType) // url: unread
	b = protowire.AppendString(b, "postgres://")
	b = protowire.AppendTag(b, dsProvider, protowire.BytesType)
	b = protowire.AppendString(b, "evm")
	if d := readDatasource(opt(nameDatasource, b)); d != (datasource{database: "shop_db", provider: "evm"}) {
		t.Errorf("datasource = %+v", d)
	}
	b = protowire.AppendTag(nil, tableName, protowire.BytesType)
	b = protowire.AppendString(b, "rows")
	b = protowire.AppendTag(b, tableSkip, protowire.VarintType)
	b = protowire.AppendVarint(b, 1)
	b = protowire.AppendTag(b, tableID, protowire.VarintType)
	b = protowire.AppendVarint(b, idUUID)
	if o := readTable(opt(nameTable, b)); o != (tableOptions{table: "rows", skip: true, id: idUUID}) {
		t.Errorf("table = %+v", o)
	}
	b = protowire.AppendTag(nil, tableID, protowire.VarintType)
	if o := readTable(opt(nameTable, protowire.AppendVarint(b, 7))); o.id != 0 {
		t.Errorf("an id strategy that does not exist is %d", o.id)
	}
	b = protowire.AppendTag(nil, columnName, protowire.BytesType)
	b = protowire.AppendString(b, "id")
	if o := readColumn(opt(nameColumn, b)); o != (columnOptions{column: "id"}) {
		t.Errorf("column = %+v", o)
	}
	if o := readColumn(opt("other.option", b)); o != (columnOptions{}) {
		t.Errorf("another option was read: %+v", o)
	}
	if o := readColumn(opt(nameColumn, []byte{0xff})); o != (columnOptions{}) {
		t.Errorf("a value that does not parse was read: %+v", o)
	}
}
