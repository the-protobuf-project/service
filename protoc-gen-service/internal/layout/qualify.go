// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"sort"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// qualifyLocal names apart the messages of one schema that share a simple
// name (the store engine's qualifyLocalModels): a nested message takes the names of
// the messages around it, two that still collide gain their package's
// domain, then a number. A table named after its message is renamed with it.
func qualifyLocal(d *database) {
	for _, s := range d.schemas {
		byName := map[string][]*table{}
		var order []string
		for _, t := range s.tables {
			if t.msg == nil {
				continue
			}
			if _, ok := byName[t.local]; !ok {
				order = append(order, t.local)
			}
			byName[t.local] = append(byName[t.local], t)
		}
		used := map[string]bool{}
		for _, t := range s.tables {
			if len(byName[t.local]) < 2 {
				used[t.local] = true
			}
		}
		for _, name := range order {
			group := byName[name]
			if len(group) < 2 {
				continue
			}
			sort.Slice(group, func(i, j int) bool { return group[i].full < group[j].full })
			names := make([]string, len(group))
			count := map[string]int{}
			for i, t := range group {
				names[i] = scopedName(t.full, t.file.Package)
				count[names[i]]++
			}
			for i, t := range group {
				if count[names[i]] > 1 {
					pkg := strings.ReplaceAll(t.file.Package, ".", "_")
					names[i] = naming.GoName(schemaDomain(pkg)) + names[i]
				}
			}
			for i, t := range group {
				q := names[i]
				for n := 2; used[q]; n++ {
					q = names[i] + strconv.Itoa(n)
				}
				used[q] = true
				if q == t.local {
					continue
				}
				if t.name == naming.SnakePlural(t.local) {
					t.name = naming.SnakePlural(q)
				}
				t.local = q
			}
		}
	}
}

// dedupeNames gives distinct SQL names to the tables of one schema that
// share one (the store engine's dedupeTableNames): each takes its model's singular
// snake name, then a number.
func dedupeNames(d *database) {
	for _, s := range d.schemas {
		byName := map[string][]*table{}
		var order []string
		for _, t := range s.tables {
			if _, ok := byName[t.name]; !ok {
				order = append(order, t.name)
			}
			byName[t.name] = append(byName[t.name], t)
		}
		used := map[string]bool{}
		for name, group := range byName {
			if len(group) < 2 {
				used[name] = true
			}
		}
		for _, name := range order {
			group := byName[name]
			if len(group) < 2 {
				continue
			}
			sort.Slice(group, func(i, j int) bool { return group[i].full < group[j].full })
			for _, t := range group {
				base := naming.Snake(t.local)
				q := base
				for n := 2; used[q]; n++ {
					q = base + "_" + strconv.Itoa(n)
				}
				used[q] = true
				t.name = q
			}
		}
	}
}

// fitNames fits the table names of d to Postgres's identifier limit.
func fitNames(d *database) {
	for _, s := range d.schemas {
		for _, t := range s.tables {
			t.name = fit(t.name)
		}
	}
}
