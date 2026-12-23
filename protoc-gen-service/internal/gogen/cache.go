// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// cache.go renders cache=true's Go wiring: per package, cache.svc.go builds
// protoc-gen-cache's list caches in front of the repositories a store=true
// server persists through, for every resource whose (cache.v1.cache).list is
// enabled. protoc-gen-cache's record caches decorate the GORM stores under a
// repository, scoped to a tenant the deployment knows; they stay the
// application's to wire (the repository package's With<Model>Store).

import (
	"path"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// cacheFile is cache.svc.go's data.
type cacheFile struct {
	Banner   string
	Package  string
	Imports  []string
	Services []cacheService
}

type cacheService struct {
	GoName string
	Lists  []cacheList
}

type cacheList struct {
	Field string // <S>Repositories field
	Model string // "Event"
	Pkg   string // the cache package's qualifier
	Type  string // "event.v1.Event", for errors
}

// cachePackage is protoc-gen-cache's Go package for r: its output's
// <database>/<schema package>cache. The directory is the raw database name,
// not the store's: protoc-gen-cache imports the store by
// naming.GoPackage(database) but writes its own files at
// path.Join(db.Name, GoPackage, "cache.go") and "list.go" (cache
// plugin/generator/target.go, v0.6.0 and its main), so "shop_db" is
// <cache_module>/shop_db/..., while the store's is repository/shopdb/....
func cachePackage(module string, r *spec.Resource) (pkgPath, name string) {
	name = r.Repository.Name + "cache"
	return path.Join(module, r.Database, name), name
}

// listCached reports whether svc lists r and r's list cache is on.
func listCached(svc *spec.Service, r *spec.Resource) bool {
	return svc.Has(r, spec.List) && spec.CacheOf(r.Message).List
}

// cachedServices are the services of pkg with a list-cached resource.
func cachedServices(pkg *spec.Package) []*spec.Service {
	var out []*spec.Service
	for _, svc := range pkg.Services {
		for _, r := range svc.Resources {
			if listCached(svc, r) {
				out = append(out, svc)
				break
			}
		}
	}
	return out
}

// resourceField is r's <S>Repositories field.
func resourceField(r *spec.Resource) string {
	return naming.GoName(naming.Plural(naming.Snake(r.Message.Go.Name)))
}

// renderCache renders pkg's cache.svc.go, when a service of it serves a
// list-cached resource.
func (g *generator) renderCache(pkg *spec.Package, sources []string) error {
	svcs := cachedServices(pkg)
	if len(svcs) == 0 {
		return nil
	}
	im := g.newImports()
	im.std("context")
	im.use("github.com/the-protobuf-project/runtime-go/cache", "cache")
	f := &cacheFile{Package: pkg.GoPackage}
	for _, svc := range svcs {
		cs := cacheService{GoName: svc.GoName}
		for _, r := range svc.Resources {
			if !listCached(svc, r) {
				continue
			}
			im.use(repoxImport, "repox")
			pp, name := cachePackage(g.CacheModule, r)
			cs.Lists = append(cs.Lists, cacheList{
				Field: resourceField(r),
				Model: r.Message.Go.Name,
				Pkg:   im.use(pp, name),
				Type:  r.Message.FullName,
			})
		}
		f.Services = append(f.Services, cs)
	}
	name := path.Join(pkg.Dir, "cache.svc.go")
	lines, err := im.lines(name)
	if err != nil {
		return err
	}
	f.Imports = lines
	f.Banner = g.banner(sources, "protoc-gen-cache's list caches in front of package "+pkg.ProtoPackage+"'s repositories.")
	return g.render(name, "cache.go.tmpl", f)
}
