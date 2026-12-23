// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import "strings"

// genericWords are the names an eponymous table takes, in order of preference.
var genericWords = []string{"resource", "entity", "record", "item"}

// deStutter renames the tables of d whose names stutter with their schema
// (the store engine's deStutterTables, for dedupe_schema_table): "schedule_exceptions"
// in "schedule" is "exceptions", and the eponymous "bookings" in "booking" is
// "resource", or stays with keepEponymous. The schema "public" is skipped.
func deStutter(d *database, keepEponymous bool) {
	for _, s := range d.schemas {
		if s.name == "public" {
			continue
		}
		taken := make(map[string]bool, len(s.tables))
		for _, t := range s.tables {
			taken[t.name] = true
		}
		for _, t := range s.tables {
			nn := deStuttered(t.name, s.name, taken)
			if keepEponymous && eponymous(t.name, s.name) {
				nn = t.name
			}
			if nn != t.name {
				delete(taken, t.name)
				taken[nn] = true
				t.name = nn
			}
		}
	}
}

// deStuttered is a name that does not stutter with the schema, or name when
// it does not or when no free one exists. taken are the names in use.
func deStuttered(name, schema string, taken map[string]bool) string {
	root := squash(schema)
	if root == "" || !strings.HasPrefix(squash(name), root) {
		return name
	}
	segs := strings.Split(name, "_")
	for k := 1; k < len(segs); k++ {
		if squash(strings.Join(segs[:k], "_")) != root {
			continue
		}
		rest := strings.Join(segs[k:], "_")
		switch {
		case rest != "" && !strings.HasPrefix(squash(rest), root) && !taken[rest]:
			return rest
		case rest != "" && !taken[rest+"_link"]:
			return rest + "_link"
		}
		break
	}
	for _, w := range genericWords {
		if !strings.HasPrefix(squash(w), root) && !taken[w] {
			return w
		}
	}
	return name
}

// eponymous reports whether name is the schema's own word and nothing else:
// "bookings" or "booking" in "booking".
func eponymous(name, schema string) bool {
	root := squash(schema)
	if root == "" {
		return false
	}
	rest := strings.TrimPrefix(squash(name), root)
	return len(rest) < len(squash(name)) && (rest == "" || rest == "s" || rest == "es")
}
