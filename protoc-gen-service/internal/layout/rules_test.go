// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
)

// TestProviders: the store engine's two refusals of a datasource.
func TestProviders(t *testing.T) {
	ds := func(provider string) string {
		return "option (entity.v1.datasource) = {database: \"d\" provider: \"" + provider + "\"};\n"
	}
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"unknown", map[string]string{"a.proto": proto("acme.v1", ds("oracle"), book("Book", "", ""))},
			"protokit: schema inference failed: a.proto: unknown datasource provider \"oracle\" (want postgres, mongodb, or evm)"},
		{"conflict", map[string]string{
			"a.proto": proto("acme.v1", ds("postgres"), book("Book", "", "")),
			"b.proto": proto("acme.v2", ds("evm"), book("Page", "", "")),
		}, "protokit: schema inference failed: b.proto: datasource \"d\" provider \"evm\" conflicts with \"postgres\""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range c.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			req := plugintest.Request(t, dir, "", testdata+"/entity_options_store/imports")
			var got error
			plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
				gr, err := graph.New(g)
				if err != nil {
					return err
				}
				_, got = layout.Open(nil, gr)
				return nil
			})
			if got == nil || got.Error() != c.want {
				t.Errorf("error %v, want %q", got, c.want)
			}
		})
	}
}

// TestJoinTable: a repeated resource reference to a table of the database makes
// a join table, which takes a name of the schema: a table that had it is
// renamed.
func TestJoinTable(t *testing.T) {
	order := book("Order", "", `repeated string items = 2 [(google.api.resource_reference) = {type: "acme.example/Item"}];`)
	body := order + book("Item", "", "") + book("OrderItem", "", "")
	repos, _ := run(t, nil, map[string]string{"a.proto": proto("acme.v1", "", body)})
	if got := tables(repos); !strings.HasSuffix(got, "OrderItem order_item") {
		t.Errorf("repositories %q, want the table of OrderItem renamed to order_item", got)
	}
	// a reference to a type that is not a table is a column
	order = book("Order", "", `repeated string items = 2 [(google.api.resource_reference) = {type: "acme.example/Nothing"}];`)
	repos, _ = run(t, nil, map[string]string{"a.proto": proto("acme.v1", "", order+book("OrderItem", "", ""))})
	if got := tables(repos); !strings.Contains(got, "OrderItem order_items") {
		t.Errorf("repositories %q, want no join table", got)
	}
}

// TestDocuments: a message that a documents rule names is one column, not a table
// that takes a table name of the schema.
func TestDocuments(t *testing.T) {
	body := book("Gear", "", "Gears gears = 2;") + "message Gears { int32 n = 1; }\n"
	files := map[string]string{"a.proto": proto("acme.v1", "", body)}
	repos, _ := run(t, nil, files)
	if got := tables(repos); got != "v1/acme_example/acmeexample Gear gear" {
		t.Errorf("repositories %q, want the table of Gear renamed to gear", got)
	}
	repos, _ = run(t, &layout.Policy{Documents: []layout.DocumentRule{{Match: "acme.v1.Gears"}}}, files)
	if got := tables(repos); got != "v1/acme_example/acmeexample Gear gears" {
		t.Errorf("repositories %q, want Gear to keep gears", got)
	}
}
