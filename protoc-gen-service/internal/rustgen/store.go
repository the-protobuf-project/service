// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

// store.go adds store=true (and cache=true) to the Rust application shell:
// the records database opened from [database], every package's
// repositories built over it by protoc-gen-store's lang=rust output, wrapped
// by protoc-gen-cache's cache_repositories (the cache module protoc-gen-cache
// writes beside each package's repositories) when [cache] is enabled, and
// every standard method's handler filled from them.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// storePackage is one proto package whose repositories the shell builds.
type storePackage struct {
	field  string // app::Repositories field, "acme_directory_v1"
	path   string // the package's module under a root, "::acme::directory::v1"
	cached bool   // a resource of it carries (cache.v1.cache)
}

// storePackages are the packages of the resources the services serve.
func storePackages(services []appService) ([]storePackage, map[*spec.Resource]string) {
	byPkg := map[string]*storePackage{}
	fieldOf := map[*spec.Resource]string{}
	for _, s := range services {
		for _, r := range s.svc.Resources {
			pkg := string(r.Message.Desc.ParentFile().Package())
			sp := byPkg[pkg]
			if sp == nil {
				var parts []string
				var path string
				for _, part := range strings.Split(pkg, ".") {
					parts = append(parts, strings.TrimPrefix(ident(part), "r#"))
					path += "::" + ident(part)
				}
				sp = &storePackage{field: ident(strings.Join(parts, "_")), path: path}
				byPkg[pkg] = sp
			}
			sp.cached = sp.cached || spec.CacheOf(r.Message).Any()
			fieldOf[r] = sp.field
		}
	}
	var out []storePackage
	for _, sp := range byPkg {
		out = append(out, *sp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].field < out[j].field })
	return out, fieldOf
}

// appStore adds the repositories, their wiring and the opened database to
// the shell's module.
func (t *Target) appStore(module string, services []appService) string {
	pkgs, fieldOf := storePackages(services)
	var b strings.Builder
	b.WriteString("\n/// Every package's repositories (store=true), as protoc-gen-store's lang=rust\n/// repository output builds them: what the standard methods persist through.\npub struct Repositories {\n")
	for _, p := range pkgs {
		fmt.Fprintf(&b, "/// %s.\npub %s: %s%s::Repositories,\n", strings.TrimPrefix(p.path, "::"), p.field, t.Settings.RepositoryModule, p.path)
	}
	b.WriteString("}\n\n/// Builds every package's repositories over db, the descriptors in pool\n/// describing their records.\npub fn repositories(\ndb: &::database::records::DB,\npool: &prost_reflect::DescriptorPool,\n) -> ::database::Result<Repositories> {\nOk(Repositories {\n")
	for _, p := range pkgs {
		fmt.Fprintf(&b, "%s: %s%s::repositories(db, pool)?,\n", p.field, t.Settings.RepositoryModule, p.path)
	}
	b.WriteString("})\n}\n\nimpl Handlers {\n/// Answers every standard method of every service from repos; the custom\n/// methods stay the application's to register.\npub fn with_repositories(mut self, repos: &Repositories) -> Self {\n")
	for _, s := range services {
		if !s.svc.Standard() {
			continue
		}
		fmt.Fprintf(&b, "self.%s = self.%s.with_repositories(&%s::%sRepositories {\n", s.field, s.field, s.path, s.svc.GoName)
		for _, r := range s.svc.Resources {
			fmt.Fprintf(&b, "%s: repos.%s.%s.clone(),\n", repoField(r), fieldOf[r], repoField(r))
		}
		b.WriteString("});\n")
	}
	b.WriteString("self\n}\n}\n")
	t.openDatabase(&b)
	if t.Settings.Cache {
		t.openCache(&b, pkgs)
	}
	module += b.String()

	// The error variants and run's opening of the database.
	module = strings.Replace(module, "    /// The hybrid server failed.\n    Server(grpc::Error),\n}", "    /// The hybrid server failed.\n    Server(grpc::Error),\n    /// The database or cache did not open.\n    Open(String),\n    /// The repositories could not be built.\n    Database(::database::Error),\n}", 1)
	module = strings.Replace(module, "            Error::Server(e) => write!(f, \"server: {e}\"),\n", "            Error::Server(e) => write!(f, \"server: {e}\"),\n            Error::Open(e) => write!(f, \"open: {e}\"),\n            Error::Database(e) => write!(f, \"repositories: {e}\"),\n", 1)
	open := `    let db = open_database(&cfg.database).await?;
    #[allow(unused_mut)]
    let mut repos = repositories(&db, &pool).map_err(Error::Database)?;
`
	if t.Settings.Cache {
		open += `    if let Some(cache) = open_cache(&cfg.cache).await? {
        repos = cache_repositories(repos, cache);
    }
`
	}
	open += `    let handlers = provision.handlers.with_repositories(&repos);
    let servers = assemble(servicex::Options::new(pool), handlers, provision.hooks)`
	module = strings.Replace(module, "    let servers = assemble(servicex::Options::new(pool), provision.handlers, provision.hooks)", open, 1)
	module = strings.Replace(module, "/// Runs the application to completion: loads the configuration, assembles\n/// every server from the provision,", "/// Runs the application to completion: loads the configuration, opens the\n/// database (and the cache) and builds the repositories, assembles every\n/// server from the provision with its standard methods answered by them,", 1)
	return module
}
