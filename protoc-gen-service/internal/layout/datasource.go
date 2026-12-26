// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// resolved is the datasource of a file: its (entity.v1.datasource), then the
// policy for what it leaves empty.
type resolved struct {
	datasource
	strip bool // a derived schema loses its version
}

// datasourceOf is the datasource of a file: the options of the file, then the
// layout for the database when the file has none and for the schema when it
// names none.
func (b *builder) datasourceOf(f *irv1.File) resolved {
	if r, ok := b.cache[f.Name]; ok {
		return r
	}
	r := resolved{datasource: readDatasource(f.Node)}
	if b.p != nil {
		database, schema, strip := b.p.resolve(f.Package)
		if r.database == "" {
			r.database = database
		}
		if r.schema == "" {
			r.schema, r.strip = schema, strip
		}
	}
	if b.cache == nil {
		b.cache = map[string]resolved{}
	}
	b.cache[f.Name] = r
	return r
}

// parseProvider normalizes a datasource provider: empty is postgres.
func parseProvider(s string) (string, error) {
	switch s {
	case "", "postgres", "postgresql":
		return "postgres", nil
	case "mongodb", "mongo":
		return "mongodb", nil
	case "evm", "ethereum":
		return "evm", nil
	}
	return "", fmt.Errorf("unknown datasource provider %q (want postgres, mongodb, or evm)", s)
}
