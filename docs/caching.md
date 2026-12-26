# Caching (`cache=true`)

`cache=true` requires `store=true` and reads `(cache.v1.cache)` from your
protos.

- **Go:** for each service with a resource whose `(cache.v1.cache).list` is
  enabled, `cache.svc.go` declares `Cached<S>Repositories(ctx, provider,
  observe, repos)`, which puts protoc-gen-cache's list cache
  (`<cache_module>/<database>/<schema>cache`, `New<Model>ListCache(...).Wrap`;
  `<database>` is the raw database name, `shop_db` stays `shop_db`, because
  protoc-gen-cache v0.6.0 writes its files there, while the repository import
  follows protoc-gen-store: `repository/shopdb/...`, see [layout.md](layout.md))
  in front of the repository and has it observe the connection's writes. The
  Go app shell calls it when `[cache]` is enabled; a cache that fails to open
  is logged and left off. Record caches decorate the GORM stores under a
  repository and are scoped by a tenant only the deployment knows: wire them
  with the repository package's `With<Model>Store`.
  `cache.backend` picks the server: `redis` (the default; Redis or Dragonfly
  at `address`) or `workerskv` (Cloudflare Workers KV, the namespace
  `[cache.workerskv]` names, its `api_token` set through
  `<NAME>_CACHE__WORKERSKV__API_TOKEN`). Workers KV has no server-side sets,
  so a resource cached as `INDEXED` or `DOCUMENT` is refused when it opens.
  `[cdn]` (`enabled`, `zone_id`, `api_token`) opens a Cloudflare CDN purger
  that business logic reaches as `Connection.CDN()`, to purge a zone by URL,
  cache tag, host or prefix after a write commits.
- **Rust:** the app shell adds `[cache]` (`enabled`, `backend`, `address`,
  `prefix`, `database`, and `[cache.workerskv]`; Redis, Dragonfly or Workers
  KV through `tpp-cache`) and
  `app::cache_repositories(repos, Arc<cache::DB>)`, which passes every
  package with `cache.v1` annotations through
  `<rust_repository_module>::<package>::cache::cache_repositories`, the
  `cache.rs` protoc-gen-cache `lang=rust` writes beside protoc-gen-store's
  `mod.rs`. Without `app=` there is nothing to wire: wrap a package's
  repositories yourself before `with_repositories`.
  With `rust_cdn=true` the shell also adds `[cdn]` (`enabled`, `zone_id`,
  `api_token`) and `app::open_cdn(&cfg.cdn)`, the Cloudflare CDN purger of
  `tpp-cache`'s `cdn` feature (`None` when `[cdn]` is off). It is opt-in, and
  needs neither `store=true` nor `cache=true`: the handlers are built before
  `app::run`, so open it from `app::config::load()` and hand it to them.

