// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"
)

// appModule is app/mod.rs: the handlers, hooks, servers and the run of the
// shell over runtime-rs's hybrid server.
func (t *Target) appModule(name string, services []appService) string {
	var b strings.Builder
	sx := t.Settings.ServiceModule + "::servicex"
	fmt.Fprintf(&b, `//! %[1]s's application shell: the configuration (config), every server
//! assembled from the handlers the application registers, and runtime-rs's
//! hybrid server serving them on gRPC, REST and MCP. The shell decides no
//! behaviour: the handlers and hooks are the application's.
//!
//! `+"```ignore"+`
//! #[tokio::main]
//! async fn main() -> Result<(), Box<dyn std::error::Error>> {
//!     let handlers = app::Handlers { /* one per RPC */ ..Default::default() };
//!     app::run(app::Provision::new(DESCRIPTORS, handlers)).await?;
//!     Ok(())
//! }
//! `+"```"+`

pub mod config;

use %[2]s;
use std::sync::Arc;

/// The handlers of every service: what the application registers, one per
/// RPC, the request in and the response out.
#[derive(Default, Clone)]
pub struct Handlers {
`, name, sx)
	for _, s := range services {
		fmt.Fprintf(&b, "/// %s.\npub %s: %s::%sHandlers,\n", s.svc.FullName, s.field, s.path, s.svc.GoName)
	}
	b.WriteString("}\n\n/// The hooks around each resource's standard methods, per service; unset runs none.\n#[derive(Default, Clone)]\npub struct Hooks {\n")
	for _, s := range services {
		for _, h := range s.hookOf {
			fmt.Fprintf(&b, "/// %s's %s hooks.\npub %s: Option<Arc<dyn servicex::Hooks<%s>>>,\n", s.svc.GoName, strings.TrimPrefix(h.res, "r#"), h.field, h.typ)
		}
	}
	b.WriteString(`}

/// Adjusts the hybrid server before it serves: interceptors, layers, more
/// services.
pub type Customize = Box<dyn FnOnce(grpc::HybridServer) -> grpc::HybridServer + Send>;

/// What the application provisions.
pub struct Provision {
    /// The encoded FileDescriptorSet of the schema and its imports: the
    /// field behavior the generated checks read, and the buf.validate rules
    /// and reflection the server serves.
    pub descriptors: &'static [u8],
    /// One handler per RPC.
    pub handlers: Handlers,
    /// The hooks around the standard methods.
    pub hooks: Hooks,
    /// The last word on the hybrid server.
    pub customize: Option<Customize>,
}

impl Provision {
    /// A provision of descriptors and handlers, with no hooks.
    pub fn new(descriptors: &'static [u8], handlers: Handlers) -> Self {
        Self {
            descriptors,
            handlers,
            hooks: Hooks::default(),
            customize: None,
        }
    }
}

/// Every server, built.
pub struct Servers {
`)
	for _, s := range services {
		fmt.Fprintf(&b, "/// %s.\npub %s: %s::%sServer,\n", s.svc.FullName, s.field, s.path, s.svc.GoName)
	}
	b.WriteString(`}

/// What can stop the shell.
#[derive(Debug)]
pub enum Error {
    /// The configuration did not load or validate.
    Config(::config::Error),
    /// The descriptors did not decode.
    Descriptors(String),
    /// Services were provisioned without a handler for some RPCs.
    Missing(Vec<servicex::MissingHandlers>),
    /// The hybrid server failed.
    Server(grpc::Error),
}

impl std::fmt::Display for Error {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Error::Config(e) => write!(f, "{e}"),
            Error::Descriptors(e) => write!(f, "descriptors: {e}"),
            Error::Missing(m) => {
                write!(f, "the provision is incomplete:")?;
                for m in m {
                    write!(f, "\n  {m}")?;
                }
                Ok(())
            }
            Error::Server(e) => write!(f, "server: {e}"),
        }
    }
}

impl std::error::Error for Error {}

/// Builds every server over options from handlers and hooks, naming every
/// RPC of every service left without a handler.
pub fn assemble(
    options: servicex::Options,
    handlers: Handlers,
    hooks: Hooks,
) -> Result<Servers, Vec<servicex::MissingHandlers>> {
    let mut missing = Vec::new();
`)
	for _, s := range services {
		fmt.Fprintf(&b, "let %s = match %s::%sServer::new(options.clone(), handlers.%s) {\nOk(server) => Some(server", s.field, s.path, s.svc.GoName, s.field)
		for _, h := range s.hookOf {
			fmt.Fprintf(&b, "\n.with_%s_hooks_shared(hooks.%s.clone().unwrap_or_else(|| Arc::new(servicex::NopHooks)))", h.res, h.field)
		}
		b.WriteString("),\nErr(e) => {\nmissing.push(e);\nNone\n}\n};\n")
	}
	b.WriteString("if !missing.is_empty() {\nreturn Err(missing);\n}\nOk(Servers {\n")
	for _, s := range services {
		fmt.Fprintf(&b, "%s: %s.expect(\"built: none is missing\"),\n", s.field, s.field)
	}
	b.WriteString(`})
}

/// The hybrid server over servers, configured by cfg: every service on gRPC,
/// with reflection and buf.validate over descriptors, CORS, TLS, MCP and the
/// shutdown timeout as the configuration says.
pub fn hybrid_server(
    cfg: &config::AppConfig,
    servers: Servers,
    descriptors: &'static [u8],
    customize: Option<Customize>,
) -> Result<grpc::HybridServer, Error> {
    let srv = &cfg.server;
    let mut server = grpc::HybridServer::new(cfg.options())
        .with_reflection(descriptors)
        .with_validation()
        .with_shutdown_timeout(srv.shutdown_timeout())
`)
	for _, s := range services {
		fmt.Fprintf(&b, ".with_service(servers.%s.into_service())\n", s.field)
	}
	b.WriteString(`;
    if !srv.mcp.path.is_empty() {
        server = server.with_mcp_endpoint(srv.mcp.path.clone());
    }
    if srv.mcp.stateless {
        server = server.with_stateless_mcp();
    }
    if srv.cors.enabled {
        let policy = srv.cors.policy();
        policy.validate().map_err(Error::Server)?;
        server = server.with_cors(policy);
    }
    if srv.tls.enabled() {
        server = server.with_certificates(srv.tls.cert_file.clone(), srv.tls.key_file.clone());
    }
    if let Some(customize) = customize {
        server = customize(server);
    }
    Ok(server)
}

/// Runs the application to completion: loads the configuration, assembles
/// every server from the provision, serves them until SIGINT or SIGTERM,
/// then stops gracefully.
pub async fn run(provision: Provision) -> Result<(), Error> {
    let (_, cfg) = config::load().map_err(Error::Config)?;
    let pool = prost_reflect::DescriptorPool::decode(provision.descriptors)
        .map_err(|e| Error::Descriptors(e.to_string()))?;
    let servers = assemble(servicex::Options::new(pool), provision.handlers, provision.hooks)
        .map_err(Error::Missing)?;
    hybrid_server(&cfg, servers, provision.descriptors, provision.customize)?
        .serve()
        .await
        .map_err(Error::Server)
}
`)
	return b.String()
}
