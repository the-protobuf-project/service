// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// embed is a message field that leads to a table of its own, and join a
// repeated resource reference that leads to a join table.
type (
	embed struct {
		db     *database
		schema string // the schema of the table with the field
		target string // the full name of the message
	}
	join struct {
		db          *database
		schema      string
		parent      *table
		field       string
		targetModel string
		targetType  string
	}
)

// newTable is the table of the message m of f. It reads the fields of m for
// what they lead to: a message becomes an embed, a repeated reference a join,
// and a field named "id" (or called so by entity.v1.column) is the key.
func (b *builder) newTable(d *database, s *schema, f *irv1.File, m *irv1.Message, name string, valueObject bool) *table {
	t := &table{
		name: name, local: simpleName(m.Name), model: simpleName(m.Name), full: m.Name,
		file: f, msg: m, valueObject: valueObject,
	}
	for i := range m.Fields {
		fd := &m.Fields[i]
		col := readColumn(fd.Node)
		repeated := fd.Cardinality == "repeated"
		if target := b.normalizable(fd); target != "" {
			if !col.skip {
				b.embeds = append(b.embeds, &embed{db: d, schema: s.name, target: target})
			}
			continue
		}
		if fd.Reference != nil && repeated && !col.skip {
			b.joins = append(b.joins, &join{
				db: d, schema: s.name, parent: t, field: simpleName(fd.Name),
				targetModel: modelOfType(fd.Reference.Type), targetType: fd.Reference.Type,
			})
			continue
		}
		if col.skip {
			continue
		}
		if c := col.column; c == "id" || (c == "" && simpleName(fd.Name) == "id") {
			t.hasID = true
		}
	}
	return t
}

// normalizable is the full name of the message a field of m leads to a table
// of, or "": a message that has no column of its own, and that no rule of the
// policy stores whole.
func (b *builder) normalizable(fd *irv1.Field) string {
	if fd.Type != "message" || fd.Cardinality == "map" || wellKnown[fd.TypeName] || b.p.document(fd.TypeName) {
		return ""
	}
	return fd.TypeName
}

// modelOfType is the model of a resource type: "acme.v1/Book" is "Book".
func modelOfType(t string) string {
	for i := 0; i < len(t); i++ {
		if t[i] == '/' {
			return t[i+1:]
		}
	}
	return t
}

// normalizeEmbeds builds a table for each message a field leads to, and for
// those that one leads to, once for each database. A message that the request
// does not have keeps a column of its own.
func (b *builder) normalizeEmbeds() error {
	for i := 0; i < len(b.embeds); i++ {
		e := b.embeds[i]
		ref, ok, err := b.g.Message(e.target)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if err := b.materialize(e.db, e.schema, ref); err != nil {
			return err
		}
	}
	return nil
}

// materialize is the table of the message in d, built when it is not there. It
// lands in the schema of the file of the message when the datasource of that
// file names one, else in the schema of the table with the field.
func (b *builder) materialize(d *database, schemaName string, ref graph.Ref[irv1.Message]) error {
	for _, s := range d.schemas {
		for _, t := range s.tables {
			if t.full == ref.Node.Name {
				return nil
			}
		}
	}
	f, err := b.g.File(ref.File)
	if err != nil {
		return err
	}
	if ds := b.datasourceOf(f); ds.schema != "" {
		schemaName = ds.schema
		if ds.strip {
			schemaName = stripVersion(schemaName)
		}
	}
	s := d.schemaNamed(schemaName)
	name := readTable(ref.Node.Node).table
	if name == "" {
		name = naming.SnakePlural(simpleName(ref.Node.Name))
	}
	t := b.newTable(d, s, f, ref.Node, name, true)
	s.tables = append(s.tables, t)
	return nil
}

// normalizeJoins builds the join table of each repeated reference whose
// target is a table of the database, as the store engine does; one whose target is
// not keeps a column.
func (b *builder) normalizeJoins() {
	for _, j := range b.joins {
		child := j.db.byModel(j.targetModel)
		if child != nil && child.otherType(j.targetType) {
			child = nil
		}
		if child == nil {
			continue
		}
		name := naming.Snake(j.parent.model) + "_" + j.field
		model := naming.GoName(name)
		s := j.db.schemaNamed(j.schema)
		s.tables = append(s.tables, &table{name: name, local: model, model: model})
	}
}

// byModel is the first table of d with the model name model.
func (d *database) byModel(model string) *table {
	for _, s := range d.schemas {
		for _, t := range s.tables {
			if t.model == model {
				return t
			}
		}
	}
	return nil
}

// otherType reports that t is a resource of another type than typ.
func (t *table) otherType(typ string) bool {
	if typ == "" || t.msg == nil || t.valueObject || t.msg.Resource == nil {
		return false
	}
	return t.msg.Resource.Name != "" && t.msg.Resource.Name != typ
}
