// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

// store_config.go adds [database] (and [cache]) to the configuration.

import "strings"

// storeConfig adds [database] (and [cache]) to the configuration.
func (t *Target) storeConfig(name, config, release, dev string) (string, string, string) {
	sections := "    /// The records database the repositories persist in.\n    pub database: DatabaseConfig,\n"
	types := `
/// The records database (store=true).
#[derive(Debug, Clone, Deserialize)]
pub struct DatabaseConfig {
    /// The connection URL, e.g. postgres://user:password@host:5432/db.
    pub url: String,
    /// The pool's size; 0 keeps sqlx's default.
    #[serde(default)]
    pub max_connections: u32,
}
`
	validate := "        if self.database.url.is_empty() {\n            return Err(\"database.url is required\".into());\n        }\n"
	releaseTOML := "\n[database]\n# Secret: set " + envPrefix(name) + "DATABASE__URL at deploy time.\nurl = \"\"\nmax_connections = 10\n"
	devURL := map[string]string{
		"postgres": "postgres://postgres:postgres@localhost:5432/" + name,
		"mysql":    "mysql://root:root@localhost:3306/" + name,
		"sqlite":   "sqlite://" + name + ".db?mode=rwc",
	}[t.Settings.Database]
	devTOML := "\n[database]\nurl = \"" + devURL + "\"\n"
	if t.Settings.Database == "d1" {
		types = `
/// The records database (store=true): a Cloudflare D1 database, over its
/// REST API. SQLite underneath, with no interactive transactions.
#[derive(Debug, Clone, Deserialize)]
pub struct DatabaseConfig {
    /// The account that owns the database.
    pub account_id: String,
    /// The database the repositories persist in (wrangler d1 list shows it).
    pub database_id: String,
    /// Needs D1 read and write. A secret.
    pub api_token: String,
}
`
		validate = "        if self.database.account_id.is_empty() || self.database.database_id.is_empty() || self.database.api_token.is_empty() {\n            return Err(\"database (d1) requires account_id, database_id and api_token\".into());\n        }\n"
		releaseTOML = "\n[database]\n# Cloudflare D1. Secret: set " + envPrefix(name) + "DATABASE__API_TOKEN at deploy time.\naccount_id = \"\"\ndatabase_id = \"\"\napi_token = \"\"\n"
		// D1 has no local server the REST API reaches, so development points
		// at a real (development) database too.
		devTOML = "\n[database]\n# A development D1 database: wrangler d1 create " + name + "-dev. Secret: set " + envPrefix(name) + "DATABASE__API_TOKEN.\naccount_id = \"\"\ndatabase_id = \"\"\n"
	}
	if t.Settings.Cache {
		sections += "    /// The cache the repositories read through (cache=true).\n    #[serde(default)]\n    pub cache: CacheConfig,\n"
		types += `
/// The cache (cache=true), off unless enabled: "redis" (Redis or Dragonfly)
/// or "workerskv" (Cloudflare Workers KV).
#[derive(Debug, Clone, Default, Deserialize)]
pub struct CacheConfig {
    /// Turns the cache on.
    #[serde(default)]
    pub enabled: bool,
    /// The server: "redis" (the default) or "workerskv".
    #[serde(default)]
    pub backend: String,
    /// The Workers KV namespace, when backend is "workerskv".
    #[serde(default)]
    pub workerskv: WorkersKvConfig,
    /// host:port of the Redis server.
    #[serde(default)]
    pub address: String,
    /// The deployment's key prefix.
    #[serde(default)]
    pub prefix: String,
    /// The cache database (key namespace) selected.
    #[serde(default)]
    pub database: String,
}

/// A Cloudflare Workers KV namespace: eventually consistent, with no
/// conditional writes, and a lease under 60s becomes 60s.
#[derive(Debug, Clone, Default, Deserialize)]
pub struct WorkersKvConfig {
    /// The account that owns the namespace.
    #[serde(default)]
    pub account_id: String,
    /// The namespace the cache reads and writes.
    #[serde(default)]
    pub namespace_id: String,
    /// Needs Workers KV Storage read and write. A secret.
    #[serde(default)]
    pub api_token: String,
}
`
		validate += `        match self.cache.backend.as_str() {
            "" | "redis" => {
                if self.cache.enabled && self.cache.address.is_empty() {
                    return Err("cache.enabled requires cache.address".into());
                }
            }
            "workerskv" => {
                let kv = &self.cache.workerskv;
                if self.cache.enabled && (kv.account_id.is_empty() || kv.namespace_id.is_empty() || kv.api_token.is_empty()) {
                    return Err("cache.backend=workerskv requires cache.workerskv.account_id, namespace_id and api_token".into());
                }
            }
            other => return Err(format!("cache.backend={other:?} (want redis|workerskv)")),
        }
`
		releaseTOML += "\n[cache]\nenabled = false\nbackend = \"redis\"\naddress = \"localhost:6379\"\nprefix = \"" + name + "\"\ndatabase = \"\"\n" +
			"\n# Workers KV, when cache.backend = \"workerskv\". Secret: set " + envPrefix(name) + "CACHE__WORKERSKV__API_TOKEN at deploy time.\n[cache.workerskv]\naccount_id = \"\"\nnamespace_id = \"\"\napi_token = \"\"\n"
	}
	config = strings.Replace(config, "    /// The hybrid server.\n    pub server: ServerConfig,\n}\n", "    /// The hybrid server.\n    pub server: ServerConfig,\n"+sections+"}\n"+types, 1)
	config = strings.Replace(config, "        let srv = &self.server;\n        if self.app.name.is_empty()", validate+"        let srv = &self.server;\n        if self.app.name.is_empty()", 1)
	return config, release + releaseTOML, dev + devTOML
}
