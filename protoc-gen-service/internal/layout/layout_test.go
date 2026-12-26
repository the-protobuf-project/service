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

// run opens the layout of the protos files (file name to text) under the
// policy p, with the entity.v1 files of testdata to import.
func run(t *testing.T, p *layout.Policy, files map[string]string) ([]layout.Repository, error) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	req := plugintest.Request(t, dir, "", testdata+"/entity_options_store/imports")
	var repos []layout.Repository
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) error {
		gr, err := graph.New(g)
		if err != nil {
			return err
		}
		l, err := layout.Open(p, gr)
		if err != nil {
			return err
		}
		repos, err = l.Repositories()
		return err
	})
	return repos, nil
}

// proto is a file of package pkg with the messages body and the file options
// opts.
func proto(pkg, opts, body string) string {
	return `syntax = "proto3";
package ` + pkg + `;
import "google/api/resource.proto";
` + entity(opts+body) + `option go_package = "example.com/gen/` + strings.ReplaceAll(pkg, ".", "/") + `;x";
` + opts + body
}

// entity is the import of entity.v1 for a text that uses it.
func entity(text string) string {
	if strings.Contains(text, "entity.v1.") {
		return "import \"entity/v1/annotations.proto\";\n"
	}
	return ""
}

// book is a message with the resource type "acme.example/Book" and the
// message options and fields given.
func book(name, msgOpts, fields string) string {
	return "message " + name + " {\n option (google.api.resource) = {type: \"acme.example/" + name +
		"\" pattern: \"books/{book}\"};\n" + msgOpts + " string name = 1;\n" + fields + "}\n"
}

func tables(repos []layout.Repository) string {
	var out []string
	for _, r := range repos {
		out = append(out, r.Database+"/"+r.Schema+"/"+r.Package+" "+r.Table+" "+r.SQLName)
	}
	return strings.Join(out, "; ")
}

// TestKeyRules: a message has a repository when the store builds a table for it
// and synthesizes its key.
func TestKeyRules(t *testing.T) {
	const evm = "option (entity.v1.datasource) = {provider: \"evm\"};\n"
	for _, c := range []struct{ name, opts, body, want string }{
		{"plain", "", book("Book", "", ""), "v1/acme_example/acmeexample Book books"},
		{"an id field is the key", "", book("Book", "", "string id = 2;"), ""},
		{"a column called id is the key", "", book("Book", "", `string slug = 2 [(entity.v1.column) = {column: "id"}];`), ""},
		{"a skipped id is none", "", book("Book", "", "string id = 2 [(entity.v1.column) = {skip: true}];"), "v1/acme_example/acmeexample Book books"},
		{"a skipped table", "", book("Book", "option (entity.v1.table) = {skip: true};", ""), ""},
		{"a chain keys by name", evm, book("Book", "", ""), ""},
		{"a chain with a strategy", evm, book("Book", "option (entity.v1.table) = {id: ID_STRATEGY_UUID};", ""), "v1/acme_example/acmeexample Book books"},
		{"a table name", "", book("Book", `option (entity.v1.table) = {table: "tomes"};`, ""), "v1/acme_example/acmeexample Book tomes"},
		{"a nested resource", "", "message Outer {\n" + book("Book", "", "") + "}\n", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			repos, _ := run(t, nil, map[string]string{"a.proto": proto("acme.v1", c.opts, c.body)})
			if got := tables(repos); got != c.want {
				t.Errorf("repositories %q, want %q", got, c.want)
			}
		})
	}
}

// TestValueObject: a message a field leads to has a table, and no repository.
func TestValueObject(t *testing.T) {
	body := book("Book", "", "Size size = 2;") + "message Size { int32 width = 1; }\n"
	repos, _ := run(t, nil, map[string]string{"a.proto": proto("acme.v1", "", body)})
	if got, want := tables(repos), "v1/acme_example/acmeexample Book books"; got != want {
		t.Errorf("repositories %q, want %q", got, want)
	}
}

// TestPolicy: the layout names the database and the schema, the version is
// stripped from a derived name but not from one the file gives, and two
// messages that one schema holds are named apart by their packages.
func TestPolicy(t *testing.T) {
	no := false
	p := &layout.Policy{
		StripVersion: true,
		Datasources: []layout.DatasourceRule{
			{Match: "shop.**", Database: "shop", Schema: "{leaf}"},
			{Match: "keep.**", Database: "keep", StripVersion: &no},
		},
	}
	files := map[string]string{
		"a.proto": proto("shop.cart.v1", "", book("Item", "", "")),
		"b.proto": proto("shop.order.v1", "", book("Item", "", "")),
		"c.proto": proto("keep.stock.v1", "", book("Part", "", "")),
		"d.proto": proto("plain.v1", "", book("Tool", "", "")),
		"e.proto": proto("given.v1", "option (entity.v1.datasource) = {schema: \"given_v1\"};\n", book("Gear", "", "")),
	}
	repos, _ := run(t, p, files)
	got := tables(repos)
	for _, w := range []string{"keep/acme_example/acmeexample Part parts", "v1/acme_example/acmeexample Tool tools", "v1/given_v1/givenv1 Gear gears"} {
		if !strings.Contains(got, w) {
			t.Errorf("repositories %q, want %q in it", got, w)
		}
	}
	// two Items of schemas cart and order are not in one schema: no collision
	for _, w := range []string{"shop/cart/cart Item items", "shop/order/order Item items"} {
		if !strings.Contains(got, w) {
			t.Errorf("repositories %q, want %q in it", got, w)
		}
	}
	one := &layout.Policy{Datasources: []layout.DatasourceRule{{Match: "shop.**", Database: "shop", Schema: "shared"}}}
	repos, _ = run(t, one, files)
	for _, w := range []string{"shop/shared/shared CartItem cart_items", "shop/shared/shared OrderItem order_items"} {
		if !strings.Contains(tables(repos), w) {
			t.Errorf("repositories %q, want %q in it", tables(repos), w)
		}
	}
}
