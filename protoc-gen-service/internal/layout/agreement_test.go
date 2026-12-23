// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/config"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/graph"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
)

const testdata = "../../testdata"

// disagreements are the repositories on which the layout and protoc-gen-store
// v1.10.1 are known to differ, by case and what differs. The old plugin is the
// specification: its spelling stays and the store's is listed. The test fails
// when a listed one is gone and when another appears.
var disagreements = map[string]string{
	"entity_options_store: directory shop_db/shop":      "the datasource database is \"shop_db\": the old plugin imports example.com/gen/repository/shop_db/shop, protoc-gen-store writes repository/shopdb/shop (it drops the underscore of a database, as of a schema)",
	"entity_options_store_rust: directory shop_db/shop": "the same protos and datasource as entity_options_store: the Go store output of the Rust twin has the same directory",
}

// TestRepositoriesAreTheStores: for every case of testdata that has the output
// of protoc-gen-store (testdata/_baseline/store/CASE), each repository that the
// layout names is in it: the directory repository/DATABASE/SCHEMA, the package
// clause of its files, and the table, which the gorm output gives to the model
// of the message under the name SCHEMA.TABLE. Only the disagreements listed
// above are allowed.
func TestRepositoriesAreTheStores(t *testing.T) {
	got := map[string]bool{}
	checked := 0
	for _, c := range plugintest.Cases(t, testdata) {
		store := filepath.Join(testdata, "_baseline", "store", c.Name)
		if _, err := os.Stat(store); err != nil {
			continue
		}
		param := strings.ReplaceAll(c.Param, "config=testdata/", "config="+testdata+"/")
		req := plugintest.Request(t, c.Protos, param, c.Imports)
		var repos []layout.Repository
		plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) (err error) {
			repos, err = open(g, configOf(param))
			return err
		})
		models := tableNames(t, filepath.Join(store, "gorm"))
		named := map[string]bool{}
		for _, r := range repos {
			checked++
			named[naming.GoPackage(r.Database)+"/"+r.Package] = true
			for _, p := range problems(t, store, r, models) {
				got[c.Name+": "+p] = true
			}
		}
		// and the other way: the store writes no repository the layout does not name.
		dirs, _ := filepath.Glob(filepath.Join(store, "repository", "*", "*"))
		for _, d := range dirs {
			rel, _ := filepath.Rel(filepath.Join(store, "repository"), d)
			if !named[rel] {
				got[c.Name+": store directory "+rel] = true
			}
		}
	}
	if checked == 0 {
		t.Fatal("no repository was checked")
	}
	t.Logf("%d repositories", checked)
	for p := range got {
		if disagreements[p] == "" {
			t.Errorf("a disagreement that is not listed: %s", p)
		}
	}
	for p := range disagreements {
		if !got[p] {
			t.Errorf("a listed disagreement is gone, delete it: %s", p)
		}
	}
}

// open is the layout of the run the parameter describes.
func open(g *plugin.Gen, cfgPath string) ([]layout.Repository, error) {
	gr, err := graph.New(g)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	l, err := layout.Open(cfg.Layout(), gr)
	if err != nil {
		return nil, err
	}
	return l.Repositories()
}

func configOf(param string) string {
	for _, p := range strings.Split(param, ",") {
		if v, ok := strings.CutPrefix(p, "config="); ok {
			return v
		}
	}
	return ""
}

// problems lists where the output of the store, in the directory store, does
// not have the repository r.
func problems(t *testing.T, store string, r layout.Repository, models map[string]string) []string {
	var out []string
	dir := filepath.Join(store, "repository", r.Database, r.Package)
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	if len(files) == 0 {
		out = append(out, "directory "+r.Database+"/"+r.Package)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := packageClause.FindSubmatch(b); m == nil || string(m[1]) != r.Package {
			out = append(out, "package clause of "+filepath.Base(f))
		}
	}
	// the gorm output is in the directory of the database, with the underscores
	// of its name dropped as in the schema's.
	key := naming.GoPackage(r.Database) + "/" + r.Package + "/" + r.Table
	if want := r.Schema + "." + r.SQLName; models[key] != want {
		out = append(out, "table "+r.Table+": "+models[key]+", the layout says "+want)
	}
	sort.Strings(out)
	return out
}

var (
	packageClause = regexp.MustCompile(`(?m)^package (\w+)`)
	tableMethod   = regexp.MustCompile(`func \(\*(\w+)\) TableName\(\) string \{ return "([^"]*)" \}`)
)

// tableNames reads every TableName method of the gorm output below dir, by
// "database/package/Model".
func tableNames(t *testing.T, dir string) map[string]string {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, filepath.Dir(p))
		for _, m := range tableMethod.FindAllSubmatch(b, -1) {
			out[rel+"/"+string(m[1])] = string(m[2])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
