// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

// store_open.go renders the shell's open_database and open_cache.

import (
	"fmt"
	"strings"
)

// sqlxPool is the sqlx pool options type of each rust_database dialect.
var sqlxPool = map[string]string{
	"postgres": "postgres::PgPoolOptions",
	"mysql":    "mysql::MySqlPoolOptions",
	"sqlite":   "sqlite::SqlitePoolOptions",
}

// openDatabase writes open_database for the configured dialect.
func (t *Target) openDatabase(b *strings.Builder) {
	if t.Settings.Database == "d1" {
		b.WriteString(`
/// Opens the records database [database] configures: the Cloudflare D1
/// database database.database_id of account database.account_id, reached
/// over D1's REST API with database.api_token. The database is read once
/// here, so a wrong id or a token without access fails at startup.
pub async fn open_database(cfg: &config::DatabaseConfig) -> Result<::database::records::DB, Error> {
    use ::database::records::Provider as _;
    let open = |e: ::database::Error| Error::Open(format!("database: {e}"));
    let client = ::database::d1::D1Client::connect(::database::d1::D1Config {
        account_id: cfg.account_id.clone(),
        api_token: cfg.api_token.clone(),
        database_id: cfg.database_id.clone(),
        ..Default::default()
    })
    .await
    .map_err(open)?;
    ::database::d1::D1Provider::new(Arc::new(client))
        .set_database("")
        .await
        .map_err(open)
}
`)
	} else {
		fmt.Fprintf(b, `
/// Opens the records database [database] configures: a %[1]s pool of
/// database.max_connections (0 keeps sqlx's default) over database.url, the
/// records driver over it.
pub async fn open_database(cfg: &config::DatabaseConfig) -> Result<::database::records::DB, Error> {
    let mut options = ::database::orm::sqlx::%[2]s::new();
    if cfg.max_connections > 0 {
        options = options.max_connections(cfg.max_connections);
    }
    let pool = options
        .connect(&cfg.url)
        .await
        .map_err(|e| Error::Open(format!("database: {e}")))?;
    Ok(::database::orm::driver(pool))
}
`, t.Settings.Database, sqlxPool[t.Settings.Database])
	}
}

// openCache writes open_cache and cache_repositories (cache=true).
func (t *Target) openCache(b *strings.Builder, pkgs []storePackage) {
	b.WriteString(`
/// Opens the cache [cache] configures, or None when it is off: keys under
/// cache.prefix, the cache.database namespace selected, on cache.backend's
/// server. "redis" (the default) is a Redis or Dragonfly client at
/// cache.address; "workerskv" is the Cloudflare Workers KV namespace
/// [cache.workerskv] names.
pub async fn open_cache(cfg: &config::CacheConfig) -> Result<Option<Arc<::cache::DB>>, Error> {
    if !cfg.enabled {
        return Ok(None);
    }
    let open = |e: ::cache::CacheError| Error::Open(format!("cache: {e}"));
    let policy = ::cache::Config {
        prefix: cfg.prefix.clone(),
        ..Default::default()
    };
    let provider: Box<dyn ::cache::Provider> = match cfg.backend.as_str() {
        "workerskv" => {
            use ::cache::drivers::workerskv::{self as kv, cloudflare::framework};
            let sdk = framework::client::async_api::Client::new(
                framework::auth::Credentials::UserAuthToken {
                    token: cfg.workerskv.api_token.clone(),
                },
                framework::client::ClientConfig::default(),
                framework::Environment::Production,
            )
            .map_err(|e| Error::Open(format!("cache: {e}")))?;
            let client = kv::WorkersKvClient::connect(
                Arc::new(sdk),
                kv::WorkersKvConfig {
                    account_id: cfg.workerskv.account_id.clone(),
                    namespace_id: cfg.workerskv.namespace_id.clone(),
                },
            )
            .await
            .map_err(open)?;
            Box::new(kv::WorkersKvProvider::new(Arc::new(client), policy))
        }
        _ => {
            let client = ::cache::drivers::redis::RedisClient::connect(::cache::drivers::redis::RedisConfig {
                address: cfg.address.clone(),
                ..Default::default()
            })
            .await
            .map_err(open)?;
            Box::new(::cache::drivers::redis::RedisProvider::new(Arc::new(client), policy))
        }
    };
    let db = provider.set_database(&cfg.database).await.map_err(open)?;
    Ok(Some(Arc::new(db)))
}

/// Wraps every package's repositories whose resources carry cache.v1
/// annotations with protoc-gen-cache's cache_repositories over cache: the
/// package's cache module beside its repositories.
pub fn cache_repositories(repos: Repositories, cache: Arc<::cache::DB>) -> Repositories {
    #[allow(unused_mut)]
    let mut repos = repos;
`)
	for _, p := range pkgs {
		if p.cached {
			fmt.Fprintf(b, "repos.%s = %s%s::cache::cache_repositories(repos.%s, cache.clone());\n", p.field, t.Settings.RepositoryModule, p.path, p.field)
		}
	}
	b.WriteString("drop(cache);\nrepos\n}\n")
}
