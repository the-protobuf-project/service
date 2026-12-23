// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import "strings"

// Policy is the naming policy of layout.yaml: the keys that protoc-gen-store
// reads as entity.LayoutConfig, which this plugin repeats so that it derives
// the same database and schema for every resource the store did. The file is
// parsed strictly by internal/config, which embeds Policy beside its own keys.
type Policy struct {
	// Datasources assigns proto packages to databases and schemas, first
	// match wins.
	Datasources []DatasourceRule `yaml:"datasources"`
	// StripVersion drops the API version from every derived schema name
	// ("bookstore.v1" is schema "bookstore"). It applies to the schema a
	// resource type or a rule gives, never to (entity.v1.datasource).schema.
	// A rule's own strip_version overrides it for the packages it matches.
	StripVersion bool `yaml:"strip_version"`
	// DedupeSchemaTable renames a table whose name stutters with its schema:
	// the schema word is cut from a prefixed table, and the schema's
	// eponymous table is renamed to a generic word.
	DedupeSchemaTable bool `yaml:"dedupe_schema_table"`
	// KeepEponymousTables, with DedupeSchemaTable, leaves the eponymous table
	// under its own name.
	KeepEponymousTables bool `yaml:"keep_eponymous_tables"`
	// Documents names message types stored whole, as one column, instead of
	// as a table of their own.
	Documents []DocumentRule `yaml:"documents"`
}

// DocumentRule names message types stored as documents. Match is a dotted
// glob over the full name of a message, as a datasource rule's is over a
// package.
type DocumentRule struct {
	Match string `yaml:"match"`
}

// DatasourceRule assigns every proto package that Match matches to a database
// and a schema. Match is a dotted glob: a trailing "**" matches any remaining
// segments, "*" exactly one, any other segment itself.
type DatasourceRule struct {
	Match    string `yaml:"match"`
	Database string `yaml:"database"`
	// Schema is a name, or a template with {leaf}: the last package segment
	// without its version. Empty falls back to SchemaDepth.
	Schema string `yaml:"schema"`
	// SchemaDepth, when above zero and Schema is empty, joins the first N
	// package segments with "_".
	SchemaDepth int `yaml:"schema_depth"`
	// StripVersion, when set, overrides the policy's for this rule.
	StripVersion *bool `yaml:"strip_version"`
}

// resolve is the database, the schema and the version stripping a package
// gets from the first rule that matches it, or from the policy alone.
func (p *Policy) resolve(pkg string) (database, schema string, strip bool) {
	if p == nil {
		return "", "", false
	}
	segs := strings.Split(pkg, ".")
	for _, r := range p.Datasources {
		if matchPackage(r.Match, segs) {
			strip = p.StripVersion
			if r.StripVersion != nil {
				strip = *r.StripVersion
			}
			return r.Database, ruleSchema(r, segs), strip
		}
	}
	return "", "", p.StripVersion
}

// document reports whether a rule stores the message full as a document.
func (p *Policy) document(full string) bool {
	if p == nil {
		return false
	}
	segs := strings.Split(full, ".")
	for _, r := range p.Documents {
		if matchPackage(r.Match, segs) {
			return true
		}
	}
	return false
}

func (p *Policy) dedupe() bool        { return p != nil && p.DedupeSchemaTable }
func (p *Policy) keepEponymous() bool { return p != nil && p.KeepEponymousTables }

// ruleSchema is the schema a matching rule gives to a package.
func ruleSchema(r DatasourceRule, segs []string) string {
	switch {
	case r.Schema != "":
		return strings.ReplaceAll(r.Schema, "{leaf}", leafSegment(segs))
	case r.SchemaDepth > 0 && r.SchemaDepth <= len(segs):
		return strings.Join(segs[:r.SchemaDepth], "_")
	default:
		return ""
	}
}

// leafSegment is the last package segment without a trailing API version.
func leafSegment(segs []string) string {
	i := len(segs) - 1
	if i > 0 && isVersion(segs[i]) {
		i--
	}
	if i < 0 {
		return ""
	}
	return segs[i]
}

// matchPackage reports whether the dotted glob pattern matches segs.
func matchPackage(pattern string, segs []string) bool {
	pats := strings.Split(pattern, ".")
	for i, p := range pats {
		if p == "**" {
			return true
		}
		if i >= len(segs) || (p != "*" && p != segs[i]) {
			return false
		}
	}
	return len(pats) == len(segs)
}
