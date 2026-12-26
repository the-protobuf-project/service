// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package layout is protoc-gen-store's layout: the names that the store gave
// the databases, schemas, tables and repositories of a run, which a server
// persisting through them (store=true) must spell exactly as the store did.
//
// The store (through the store engine) builds a table from each resource message of
// the files to generate, and from each message a table reaches through a
// field; it names them from the entity.v1 options of the protos, the layout
// of layout.yaml (Policy) and the google.api.resource of the message. This
// package does the same from kiln's graph, and nothing else of the plugin
// knows how a thing is named. The old plugin read the entity.v1 options (and
// not the deprecated orm.v1 and store.v1 spellings of them) through
// protoc-gen-store's reader; so does this package, by field number, because
// the old plugin is the specification.
package layout

import (
	"sort"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
)

// Repository is one repository package protoc-gen-store writes, for the table
// it builds from a message.
type Repository struct {
	// Database and Schema are the names of the database and the schema of the
	// table, as the store's layout gives them.
	Database string
	// Schema is the schema name.
	Schema string
	// Dir is the Go directory of the database below the repository module
	// ("shopdb" for "shop_db"), as protoc-gen-store writes it: see Dir.
	Dir string
	// Package is the Go package name of the repository ("organization").
	Package string
	// Table is the local name of the table: the repository interface is
	// Table + "Repository" ("OrganizationRepository").
	Table string
	// SQLName is the name of the table in its schema ("organizations").
	SQLName string
}

// Layout answers what the store's layout decides, for one run.
type Layout interface {
	// Repository is the repository of the table built from the message with
	// the proto full name message. ok is false when the store writes none for
	// it: a nested message, a value object, a table with no synthesized key.
	Repository(message string) (r Repository, ok bool, err error)
	// Repositories are the repositories of every table of the run, sorted by
	// database, schema and table, one per table: what an application opens on
	// one connection, whether or not a generated server persists through it.
	Repositories() ([]Repository, error)
}

// Open builds the tables of the run: p is the policy of layout.yaml (nil
// without one) and g the graph of the request. The errors are the store engine's:
// a datasource provider it does not know, or two files of one database that
// name two.
func Open(p *Policy, g *graph.Graph) (Layout, error) {
	b := &builder{p: p, g: g, byName: map[string]*database{}}
	if err := b.build(); err != nil {
		return nil, err
	}
	var repos []Repository
	byMessage := map[string]Repository{}
	for _, d := range b.order {
		for _, s := range d.schemas {
			for _, t := range s.tables {
				if t.msg == nil || t.valueObject || !t.generated {
					continue
				}
				r := Repository{
					Database: d.name, Dir: Dir(d.name), Schema: s.name, Package: naming.GoPackage(s.name),
					Table: t.local, SQLName: t.name,
				}
				repos = append(repos, r)
				byMessage[t.full] = r
			}
		}
	}
	sort.SliceStable(repos, func(i, j int) bool {
		a, c := repos[i], repos[j]
		if a.Database != c.Database {
			return a.Database < c.Database
		}
		if a.Schema != c.Schema {
			return a.Schema < c.Schema
		}
		return a.Table < c.Table
	})
	return &tables{repos: repos, byMessage: byMessage}, nil
}

// tables is the Layout of a run.
type tables struct {
	repos     []Repository
	byMessage map[string]Repository
}

func (t *tables) Repository(message string) (Repository, bool, error) {
	r, ok := t.byMessage[message]
	return r, ok, nil
}

func (t *tables) Repositories() ([]Repository, error) { return t.repos, nil }
