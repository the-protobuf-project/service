// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// database, schema and table are the part of the store engine's IR the names of a
// repository come from.
type database struct {
	name, provider string
	schemas        []*schema
}

type schema struct {
	name   string
	tables []*table
}

type table struct {
	name        string // in the schema: "organizations"
	local       string // the Go name: "Organization"
	model       string // the message's own name, before local is qualified
	full        string // the message's full name, "" for a join table
	file        *irv1.File
	msg         *irv1.Message // nil for a join table
	valueObject bool          // built from a field, not from a resource
	hasID       bool          // a column of the table is named "id"
	generated   bool          // has a key the store synthesizes
}

// builder holds the tables of one run as the store engine builds them.
type builder struct {
	p      *Policy
	g      *graph.Graph
	byName map[string]*database
	order  []*database
	cache  map[string]resolved
	embeds []*embed
	joins  []*join
}

// build is the store engine's buildDatabases: a table for each resource of each file
// to generate, one for each message a field leads to, one for each many to
// many relation, and the passes that name them apart.
func (b *builder) build() error {
	files, err := b.g.Generate()
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := b.mergeFile(f); err != nil {
			return fmt.Errorf("protokit: schema inference failed: %w", err)
		}
	}
	if err := b.normalizeEmbeds(); err != nil {
		return err
	}
	b.normalizeJoins()
	for _, d := range b.order {
		qualifyLocal(d)
		if b.p.dedupe() {
			deStutter(d, b.p.keepEponymous())
		}
		dedupeNames(d)
		fitNames(d)
	}
	return nil
}

// mergeFile folds the file f into the database of its datasource.
func (b *builder) mergeFile(f *irv1.File) error {
	ds := b.datasourceOf(f)
	name := ds.database
	if name == "" {
		parts := strings.Split(f.Package, ".")
		name = parts[len(parts)-1]
	}
	provider, err := parseProvider(ds.provider)
	if err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	d, known := b.byName[name]
	if !known {
		d = &database{name: name, provider: provider}
		b.byName[name] = d
	} else if d.provider != provider && ds.provider != "" {
		return fmt.Errorf("%s: datasource %q provider %q conflicts with %q", f.Name, name, provider, d.provider)
	}
	if !b.addFileTables(d, f, ds) && !known {
		delete(b.byName, name)
		return nil
	}
	for _, o := range b.order {
		if o == d {
			return nil
		}
	}
	b.order = append(b.order, d)
	return nil
}

// addFileTables adds a table for each resource message of f and reports
// whether it added any.
func (b *builder) addFileTables(d *database, f *irv1.File, ds resolved) bool {
	added := false
	for i := range f.Messages {
		m := &f.Messages[i]
		opts := readTable(m.Node)
		if m.Synthetic || opts.skip || m.Resource == nil {
			continue
		}
		sName, tName := schemaTable(m.Resource.Name, opts.table)
		// google.api.resource.plural beats the plural inferred, and a table
		// name of entity.v1 beats both.
		if opts.table == "" && m.Resource.Plural != "" {
			tName = naming.Snake(m.Resource.Plural)
		}
		if ds.schema != "" {
			sName = ds.schema
		}
		if ds.strip {
			sName = stripVersion(sName)
		}
		s := d.schemaNamed(sName)
		t := b.newTable(d, s, f, m, tName, false)
		t.generated = b.hasGeneratedKey(d, opts, t)
		s.tables = append(s.tables, t)
		added = true
	}
	return added
}

// hasGeneratedKey reports that the store synthesizes the key of t: a message
// that has no field of the column name "id" gets one, unless its datasource
// is a chain that keys a record by its name and no strategy is declared.
func (b *builder) hasGeneratedKey(d *database, opts tableOptions, t *table) bool {
	if t.hasID {
		return false
	}
	return opts.id != 0 || d.provider != "evm"
}

func (d *database) schemaNamed(name string) *schema {
	for _, s := range d.schemas {
		if s.name == name {
			return s
		}
	}
	s := &schema{name: name}
	d.schemas = append(d.schemas, s)
	return s
}
