// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

// appConfigTail is the rest of app/config.rs, which takes no name.
const appConfigTail = `
/// The HTTP port's cross-origin policy. Lists set from the environment are
/// comma-separated.
#[derive(Debug, Clone, Default, Deserialize)]
pub struct Cors {
    /// Turns the policy on.
    #[serde(default)]
    pub enabled: bool,
    /// Exact origins, or "*".
    #[serde(default, deserialize_with = "::config::de::comma_list")]
    pub allowed_origins: Vec<String>,
    /// Methods a preflight allows; empty takes the runtime's defaults.
    #[serde(default, deserialize_with = "::config::de::comma_list")]
    pub allowed_methods: Vec<String>,
    /// Headers a preflight allows; empty takes the runtime's defaults.
    #[serde(default, deserialize_with = "::config::de::comma_list")]
    pub allowed_headers: Vec<String>,
    /// Response headers a browser script may read.
    #[serde(default, deserialize_with = "::config::de::comma_list")]
    pub exposed_headers: Vec<String>,
    /// Lets browsers send cookies and HTTP authentication.
    #[serde(default)]
    pub allow_credentials: bool,
    /// How long a browser may cache a preflight.
    #[serde(default)]
    pub max_age_seconds: u64,
}

impl Cors {
    /// The policy as the hybrid server takes it.
    pub fn policy(&self) -> grpc::CorsPolicy {
        grpc::CorsPolicy {
            allowed_origins: self.allowed_origins.clone(),
            allowed_methods: self.allowed_methods.clone(),
            allowed_headers: self.allowed_headers.clone(),
            exposed_headers: self.exposed_headers.clone(),
            allow_credentials: self.allow_credentials,
            max_age: std::time::Duration::from_secs(self.max_age_seconds),
        }
    }
}

impl ::config::Validate for AppConfig {
    fn validate(&self) -> Result<(), String> {
        let srv = &self.server;
        if self.app.name.is_empty() || self.app.version.is_empty() {
            return Err(format!("app.name={:?} app.version={:?} (want both)", self.app.name, self.app.version));
        }
        if srv.environment.parse::<grpc::options::ServerEnvironment>().is_err() {
            return Err(format!(
                "server.environment={:?} (want development|debug|staging|production)",
                srv.environment
            ));
        }
        if srv.enable_mcp && srv.mcp.transport.parse::<grpc::options::McpTransport>().is_err() {
            return Err(format!(
                "server.mcp.transport={:?} (want stdio|streamable-http|sse)",
                srv.mcp.transport
            ));
        }
        if !srv.mcp.path.is_empty() && !srv.mcp.path.starts_with('/') {
            return Err(format!("server.mcp.path={:?} (want an absolute path such as /mcp)", srv.mcp.path));
        }
        if srv.cors.enabled && srv.cors.allowed_origins.is_empty() {
            return Err("server.cors.enabled requires server.cors.allowed_origins".into());
        }
        if srv.cors.allow_credentials && srv.cors.allowed_origins.iter().any(|o| o == "*") {
            return Err("server.cors.allow_credentials cannot be combined with the \"*\" origin".into());
        }
        if srv.experimental_http3 && !srv.tls.enabled() {
            return Err("server.experimental_http3 requires server.tls.cert_file and server.tls.key_file".into());
        }
        Ok(())
    }
}

impl AppConfig {
    /// The hybrid server's options, from the validated configuration.
    pub fn options(&self) -> grpc::options::Options {
        let srv = &self.server;
        grpc::options::Options {
            service_name: self.app.name.clone(),
            description: self.app.description.clone(),
            version: self.app.version.clone(),
            grpc: grpc::options::GrpcOptions::new(srv.grpc.host.clone(), srv.grpc.port),
            http: grpc::options::HttpOptions::new(srv.http.host.clone(), srv.http.port),
            mcp: grpc::options::McpOptions {
                host: srv.mcp.host.clone(),
                port: srv.mcp.port,
                transport: srv.mcp.transport.parse().ok(),
            },
            enable_http: srv.enable_http,
            enable_health: srv.enable_health,
            enable_mcp: srv.enable_mcp,
            environment: srv.environment.parse().unwrap_or_default(),
            experimental_http3: srv.experimental_http3,
            ..Default::default()
        }
    }
}
`
