// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
)

const timestampName = "google.protobuf.Timestamp"

// resource resolves m to a Resource, or explains why it cannot be one. A
// failure is not remembered: each use of m warns again, as the old plugin did.
func (b *builder) resource(m *Message) (*Resource, string, error) {
	if r, ok := b.resources[m.FullName]; ok {
		return r, "", nil
	}
	rd := m.IR.Resource
	if rd == nil || len(rd.Patterns) == 0 {
		return nil, fmt.Sprintf("%s has no google.api.resource pattern", m.FullName), nil
	}
	segs, ok := parsePattern(rd.Patterns[0])
	if !ok {
		return nil, fmt.Sprintf("%s's pattern %q is not collection/{var} pairs (singletons stay hand-written)", m.FullName, rd.Patterns[0]), nil
	}
	repo, ok, err := b.repository(m)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, fmt.Sprintf("protoc-gen-store generates no repository for %s (is its proto in this run, and does it carry an id?)", m.FullName), nil
	}
	if m.Field("name") == nil {
		return nil, fmt.Sprintf("%s has no name field", m.FullName), nil
	}
	singular := naming.Snake(m.Name)
	if rd.Singular != "" {
		singular = naming.Snake(rd.Singular)
	}
	r := &Resource{
		Message:  m,
		Type:     rd.Name,
		Pattern:  rd.Patterns[0],
		Segments: segs,
		Singular: singular,
		Parented: len(segs) > 1,
		HasEtag:  m.Field("etag").IsString(),
	}
	if b.opts.Layout != nil {
		pkg := repo.Package
		r.Repository = GoPkg{Path: path.Join(b.opts.RepositoryModule, repo.Database, pkg), Name: pkg}
		r.RepoInterface = repo.Table + "Repository"
	}
	if err := b.behavior(r); err != nil {
		return nil, "", err
	}
	if err := b.events(r); err != nil {
		return nil, "", err
	}
	b.resources[m.FullName] = r
	return r, "", nil
}

// repository is the repository of the table built from m. With a layout it is
// the store's answer. Without one it is the store's rule as the old plugin met
// it, SEAM(P4): a table is built from a top-level message, not a nested one.
func (b *builder) repository(m *Message) (layout.Repository, bool, error) {
	if b.opts.Layout != nil {
		return b.opts.Layout.Repository(m.FullName)
	}
	_, top := m.Desc.Parent().(protoreflect.FileDescriptor)
	return layout.Repository{}, top, nil
}

// behavior reads the field sets of r by google.api.field_behavior from kiln's
// facts, and whether it is soft-deleted.
func (b *builder) behavior(r *Resource) error {
	m := r.Message
	for _, f := range m.Fields {
		// Required is the field_behavior REQUIRED of kiln's graph, not the
		// "aip.required" fact, which is also true of a proto2 required field.
		required := slices.Contains(f.IR.Behavior, "required")
		var outputOnly, immutable bool
		for key, v := range map[string]*bool{"aip.output_only": &outputOnly, "aip.immutable": &immutable} {
			if _, err := b.gr.Fact(m.File, "field", f.FullName, key, v); err != nil {
				return err
			}
		}
		switch {
		case outputOnly:
			r.OutputOnly = append(r.OutputOnly, f.Name)
		case required:
			r.Required = append(r.Required, f.Name)
		}
		if immutable {
			r.Immutable = append(r.Immutable, f.Name)
		}
	}
	_, err := b.gr.Fact(m.File, "message", m.FullName, "aip.soft_delete", &r.SoftDelete)
	return err
}

func parsePattern(pattern string) ([]Segment, bool) {
	parts := strings.Split(pattern, "/")
	if len(parts)%2 != 0 {
		return nil, false
	}
	var segs []Segment
	for i := 0; i < len(parts); i += 2 {
		v := parts[i+1]
		if parts[i] == "" || !strings.HasPrefix(v, "{") || !strings.HasSuffix(v, "}") || strings.ContainsAny(v[1:len(v)-1], "{}=*") {
			return nil, false
		}
		segs = append(segs, Segment{Collection: parts[i], Var: v[1 : len(v)-1]})
	}
	return segs, true
}
