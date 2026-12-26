// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
)

// appConfig is app/config.rs: the typed configuration of the shell and its
// loader, over runtime-rs's tpp-config.
func appConfig(name string) string {
	return fmt.Sprintf(`//! %[1]s's configuration, loaded by runtime-rs's tpp-config: the release
//! defaults compiled into the binary, the development profile
//! (%[1]s.dev.toml in the working directory, or embedded with
//! %[2]sPROFILE=dev), configuration files (%[2]sCONFIG), then %[2]s
//! environment variables, which override everything:
//! %[2]sSERVER__GRPC__PORT=50051. Sections of the application's own are
//! read from the same Config with Config::section.

use serde::Deserialize;

/// The release defaults, compiled into the binary.
pub const RELEASE: &str = include_str!("%[1]s.release.toml");
/// The development profile, compiled in for %[2]sPROFILE=dev.
pub const DEV: &str = include_str!("%[1]s.dev.toml");

/// The loader of %[1]s's configuration, for an application that adds
/// layers or providers of its own before loading.
pub fn loader() -> ::config::Loader {
    ::config::Loader::new(%[3]q)
        .release(::config::Source::toml(RELEASE))
        .dev_profile(::config::Source::toml(DEV))
}

/// Loads and validates the configuration: the merged layers, for the
/// application's own sections, and the shell's typed part.
pub fn load() -> Result<(::config::Config, AppConfig), ::config::Error> {
    let config = loader().load()?;
    let app = config.extract_validated()?;
    Ok((config, app))
}

/// The shell's part of the configuration.
#[derive(Debug, Clone, Deserialize)]
pub struct AppConfig {
    /// Service identity.
    pub app: AppMeta,
    /// The hybrid server.
    pub server: ServerConfig,
}

/// Service identity.
#[derive(Debug, Clone, Deserialize)]
pub struct AppMeta {
    /// The service name.
    pub name: String,
    /// The service version.
    pub version: String,
    /// The long-form description shown to clients and MCP.
    #[serde(default)]
    pub description: String,
}

/// The hybrid gRPC/REST/MCP server.
#[derive(Debug, Clone, Deserialize)]
pub struct ServerConfig {
    /// development, debug, staging or production.
    pub environment: String,
    /// Starts the REST gateway alongside gRPC.
    #[serde(default)]
    pub enable_http: bool,
    /// Registers the gRPC health service.
    #[serde(default)]
    pub enable_health: bool,
    /// Starts the MCP server.
    #[serde(default)]
    pub enable_mcp: bool,
    /// Serves HTTP/3 on the HTTP port + 1; requires TLS.
    #[serde(default)]
    pub experimental_http3: bool,
    /// The gRPC listener.
    pub grpc: Listen,
    /// The REST gateway listener.
    pub http: Listen,
    /// The MCP server.
    #[serde(default)]
    pub mcp: Mcp,
    /// The certificate and key; both set enables TLS.
    #[serde(default)]
    pub tls: Tls,
    /// The HTTP port's cross-origin policy.
    #[serde(default)]
    pub cors: Cors,
    /// How long a stop waits for in-flight requests; 0 keeps the runtime's
    /// default.
    #[serde(default)]
    pub shutdown_timeout_seconds: u64,
}

impl ServerConfig {
    /// The shutdown timeout, defaulted.
    pub fn shutdown_timeout(&self) -> std::time::Duration {
        match self.shutdown_timeout_seconds {
            0 => grpc::DEFAULT_SHUTDOWN_TIMEOUT,
            s => std::time::Duration::from_secs(s),
        }
    }
}

/// A listener's host and port.
#[derive(Debug, Clone, Default, Deserialize)]
pub struct Listen {
    /// The interface to bind.
    #[serde(default)]
    pub host: String,
    /// The port.
    pub port: u16,
}

/// The MCP server.
#[derive(Debug, Clone, Default, Deserialize)]
pub struct Mcp {
    /// The interface to bind (ignored for stdio).
    #[serde(default)]
    pub host: String,
    /// The port (ignored for stdio).
    #[serde(default)]
    pub port: u16,
    /// stdio, streamable-http or sse.
    #[serde(default)]
    pub transport: String,
    /// Where one MCP server carrying every service's tools answers.
    #[serde(default)]
    pub path: String,
    /// Serves streamable HTTP without sessions.
    #[serde(default)]
    pub stateless: bool,
}

/// The certificate and key.
#[derive(Debug, Clone, Default, Deserialize)]
pub struct Tls {
    /// The PEM certificate.
    #[serde(default)]
    pub cert_file: String,
    /// The PEM key.
    #[serde(default)]
    pub key_file: String,
}

impl Tls {
    /// Whether both a certificate and a key are configured.
    pub fn enabled(&self) -> bool {
        !self.cert_file.is_empty() && !self.key_file.is_empty()
    }
}
`, name, envPrefix(name), name) + appConfigTail
}
