// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// service renders one service: its handlers -- one per RPC, the request in
// and the response out, registered by the application -- and the server that
// runs each standard method's generated checks and hooks around its handler.
func (t *Target) service(b *strings.Builder, s *spec.Service) error {
	service := s.GoName
	server := service + "Server"
	handlers := service + "Handlers"
	pb := t.Settings.ProtoModule
	for _, v := range strings.Split(string(s.Proto.Desc.ParentFile().Package()), ".") {
		pb += "::" + ident(v)
	}
	trait := pb + "::" + ident(service) + "_server::" + service

	// The handlers.
	fmt.Fprintf(b, "/// The handlers of %s: one per RPC, the request message in and the response\n/// message out -- the database layer, a call to another service, any business logic.\n/// The server runs the generated checks and hooks of a standard method around its handler.\n#[derive(Default, Clone)]\npub struct %s {\n", s.FullName, handlers)
	for _, m := range s.Methods {
		in, out := t.signature(m)
		fmt.Fprintf(b, "/// %s.\npub %s: Option<servicex::Handler<%s, %s>>,\n", m.Proto.GoName, ident(m.Proto.GoName), in, out)
	}
	fmt.Fprintf(b, "}\n\nimpl %s {\n", handlers)
	for _, m := range s.Methods {
		in, out := t.signature(m)
		fmt.Fprintf(b, "/// Registers the handler of %s.\npub fn %s<F, Fut>(mut self, f: F) -> Self\nwhere\nF: Fn(servicex::Context, %s) -> Fut + Send + Sync + 'static,\nFut: std::future::Future<Output = Result<%s, tonic::Status>> + Send + 'static,\n{\nself.%s = Some(servicex::Handler::new(f));\nself\n}\n", m.Proto.GoName, ident(m.Proto.GoName), in, out, ident(m.Proto.GoName))
	}
	b.WriteString("/// The RPCs no handler is registered for.\npub fn missing(&self) -> Vec<&'static str> {\nlet mut out = Vec::new();\n")
	for _, m := range s.Methods {
		fmt.Fprintf(b, "if self.%s.is_none() { out.push(%s); }\n", ident(m.Proto.GoName), q(m.Proto.GoName))
	}
	b.WriteString("out\n}\n}\n\n")

	// The server.
	fmt.Fprintf(b, "/// %s's server: each standard method's generated checks and hooks around its\n/// registered handler, and every custom method straight to its own.\npub struct %s {\npub options: servicex::Options,\nhandlers: %s,\n", s.FullName, server, handlers)
	for _, r := range s.Resources {
		fmt.Fprintf(b, "%s_hooks: std::sync::Arc<dyn servicex::Hooks<%s>>,\n", ident(r.Message.Go.Name), t.typ(r.Message))
	}
	fmt.Fprintf(b, "}\n\nimpl %s {\n/// Builds the server over handlers, refusing one that leaves an RPC without a handler.\npub fn new(options: servicex::Options, handlers: %s) -> Result<Self, servicex::MissingHandlers> {\nlet methods = handlers.missing();\nif !methods.is_empty() {\nreturn Err(servicex::MissingHandlers { service: %s, methods });\n}\nOk(Self { options, handlers,", server, handlers, q(s.FullName))
	for _, r := range s.Resources {
		fmt.Fprintf(b, "%s_hooks: std::sync::Arc::new(servicex::NopHooks),", ident(r.Message.Go.Name))
	}
	b.WriteString("})\n}\n")
	for _, r := range s.Resources {
		res := ident(r.Message.Go.Name)
		fmt.Fprintf(b, "/// Sets the hooks around %s's standard methods.\npub fn with_%s_hooks(mut self, hooks: impl servicex::Hooks<%s> + 'static) -> Self {\nself.%s_hooks = std::sync::Arc::new(hooks);\nself\n}\n", r.Message.Go.Name, res, t.typ(r.Message), res)
		fmt.Fprintf(b, "/// Sets hooks shared with other owners around %s's standard methods.\npub fn with_%s_hooks_shared(mut self, hooks: std::sync::Arc<dyn servicex::Hooks<%s>>) -> Self {\nself.%s_hooks = hooks;\nself\n}\n", r.Message.Go.Name, res, t.typ(r.Message), res)
	}
	fmt.Fprintf(b, "/// Wraps this server for registration with tonic.\npub fn into_service(self) -> %s_server::%sServer<Self> { %s_server::%sServer::new(self) }\n}\n\n", pb+"::"+ident(service), service, pb+"::"+ident(service), service)

	fmt.Fprintf(b, "#[tonic::async_trait]\nimpl %s for %s {\n", trait, server)
	for _, m := range s.Methods {
		mn := ident(m.Proto.GoName)
		in, out := t.signature(m)
		if m.Proto.Desc.IsStreamingServer() {
			assoc := m.Proto.GoName + "Stream"
			fmt.Fprintf(b, "type %s = %s;\n", assoc, out)
			out = "Self::" + assoc
		}
		fmt.Fprintf(b, "async fn %s(&self, request: tonic::Request<%s>) -> Result<tonic::Response<%s>, tonic::Status> {\nlet ctx = servicex::Context::from_request(&request);\n", mn, in, out)
		if m.Kind == spec.Custom {
			fmt.Fprintf(b, "let out = servicex::handler(&self.handlers.%s, %s)?.call(ctx, request.into_inner()).await?;\nOk(tonic::Response::new(out))\n}\n\n", mn, q(m.Proto.GoName))
			continue
		}
		t.standard(b, s, m)
		b.WriteString("Ok(tonic::Response::new(out))\n}\n\n")
	}
	b.WriteString("}\n")
	if t.Settings.Store && s.Standard() {
		t.repositories(b, s)
	}
	return nil
}

// signature is a method's handler input and output: the messages, a client
// stream for a client-streaming request, a response stream for a
// server-streaming response.
func (t *Target) signature(m *spec.Method) (in, out string) {
	in, out = t.typ(m.Proto.Input), t.typ(m.Proto.Output)
	if m.Proto.Desc.IsStreamingClient() {
		in = "tonic::Streaming<" + in + ">"
	}
	if m.Proto.Desc.IsStreamingServer() {
		out = "servicex::ResponseStream<" + out + ">"
	}
	return in, out
}
