// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"path"
	"sort"
)

// repositories lists the repositories of the run, from the layout. Without
// one the model has none: a run that persists through no repository has no
// use for them.
func (b *builder) repositories() error {
	if b.opts.Layout == nil {
		return nil
	}
	repos, err := b.opts.Layout.Repositories()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, r := range repos {
		p := GoPkg{Path: path.Join(b.opts.RepositoryModule, r.Database, r.Package), Name: r.Package}
		if !seen[p.Path] {
			seen[p.Path] = true
			b.model.Repositories = append(b.model.Repositories, p)
		}
	}
	sort.Slice(b.model.Repositories, func(i, j int) bool { return b.model.Repositories[i].Path < b.model.Repositories[j].Path })
	return nil
}
