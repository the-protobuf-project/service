// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

// Package layout is the seam to protoc-gen-store's layout: the names that the
// store gave the databases, schemas, tables and repositories of a run, which a
// server persisting through them (store=true) must spell exactly as the store
// did.
//
// SEAM(P4): there is no implementation. The old plugin took the layout through
// protokit (its IR of databases, schemas, tables and columns, named by the
// layout of service.yaml) and through store's plugin/entity; the kiln port
// takes it from here, behind one interface, and nothing else of the plugin
// knows how the store names a thing. Open says so with one error until P4
// writes it. A run that does not persist through the store (store=false, the
// handler model) never calls Open and never needs a name from here.
//
// Nothing here guesses a name.
package layout

import (
	"errors"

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
	// Package is the Go package name of the repository ("organization").
	Package string
	// Table is the local name of the table: the repository interface is
	// Table + "Repository" ("OrganizationRepository").
	Table string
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

// ErrSeam is the error of a run that needs the layout, which is not
// written yet. errors.Is finds it in what Open returns.
var ErrSeam = errors.New("service: store=true needs the layout of protoc-gen-store (the names of its databases, " +
	"schemas, tables and repositories), which the kiln port does not have yet: SEAM(P4), internal/layout")

// Open returns the layout of a run: config is the layout part of service.yaml
// (internal/config, nil without one) and g the graph of the request.
//
// SEAM(P4): it returns ErrSeam.
func Open(config []byte, g *graph.Graph) (Layout, error) {
	return nil, ErrSeam
}
