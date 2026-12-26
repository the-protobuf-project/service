// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// standard renders a standard method's body up to the response: its checks
// and hooks (servicex::Call) around its handler, binding out.
func (t *Target) standard(b *strings.Builder, s *spec.Service, m *spec.Method) {
	r := m.Resource
	res := ident(r.Message.Go.Name)
	mutable := m.Kind == spec.Create || m.Kind == spec.Update
	if mutable {
		b.WriteString("let mut req = request.into_inner();\n")
	} else {
		b.WriteString("let req = request.into_inner();\n")
	}
	fmt.Fprintf(b, "let spec = servicex::ResourceSpec { message: %s, resource_type: %s, collections: %s, required: %s, output_only: %s, immutable: %s, soft_delete: %t };\n", q(string(r.Message.Desc.FullName())), q(r.Type), arr(r.Collections()), arr(r.Required), arr(r.OutputOnly), arr(r.Immutable), r.SoftDelete)
	fmt.Fprintf(b, "let options = self.options.with_domain(%s);\nlet call = servicex::Call::new(self.%s_hooks.as_ref(), &options, &spec, &ctx);\nlet handler = servicex::handler(&self.handlers.%s, %s)?;\n", q(s.Domain), res, ident(m.Proto.GoName), q(m.Proto.GoName))
	run := "handler.call(ctx.clone(), req).await.map_err(|e| call.mapped(e))?"
	dry := scalar(m.ValidateOnly, "false")

	// existing reads the stored record with the service's Get, when it has one.
	existing := func(name string) string {
		for _, g := range s.Methods {
			if g.Kind == spec.Get && g.Resource == r {
				rest := ", ..Default::default()"
				if len(g.Proto.Input.Fields) == 1 {
					rest = "" // the name is the whole request
				}
				return fmt.Sprintf("match &self.handlers.%s {\nSome(get) => Some(get.call(ctx.clone(), %s { %s: %s%s }).await),\nNone => None,\n}", ident(g.Proto.GoName), t.typ(g.Proto.Input), field(g.Name), name, rest)
			}
		}
		return "None"
	}

	switch m.Kind {
	case spec.Get:
		fmt.Fprintf(b, "call.name(%s)?;\nlet out = %s;\n", borrowed(m.Name), run)
	case spec.Purge:
		fmt.Fprintf(b, "call.name(%s)?;\nlet out = %s;\n", borrowed(m.Name), run)
	case spec.List:
		parent := `""`
		if m.Parent != nil {
			parent = borrowed(m.Parent)
		}
		fmt.Fprintf(b, "call.list(%s, %s).await?;\nlet out = %s;\n", parent, scalar(m.PageSize, "0"), run)
	case spec.Create:
		fmt.Fprintf(b, "let body = req.%s.take().ok_or_else(|| options.bad_field(\"REQUIRED_FIELD\", %s, \"resource is required\"))?;\n", field(m.Body), q(string(m.Body.Desc.Name())))
		parent := `""`
		if m.Parent != nil {
			parent = borrowed(m.Parent)
		}
		fmt.Fprintf(b, "let body = call.create(%s, %s, body).await?;\nif %s {\nreturn Ok(tonic::Response::new(body));\n}\nreq.%s = Some(body);\nlet out = %s;\ncall.after_create(&out).await?;\n", parent, borrowed(m.ID), dry, field(m.Body), run)
	case spec.Update:
		mask := "None"
		if m.UpdateMask != nil {
			mask = "req." + field(m.UpdateMask) + ".clone().map(|m| m.paths)"
		}
		fmt.Fprintf(b, "let body = req.%s.clone().ok_or_else(|| options.bad_field(\"REQUIRED_FIELD\", %s, \"resource is required\"))?;\nlet existing = %s;\nlet dry = %s;\n", field(m.Body), q(string(m.Body.Desc.Name())), existing("body.name.clone()"), dry)
		writeMask := "let _ = paths;\n"
		if m.UpdateMask != nil {
			writeMask = "req." + field(m.UpdateMask) + " = Some(prost_types::FieldMask { paths });\n"
		}
		fmt.Fprintf(b, "let out = match call.update(body, %s, %s, existing).await? {\nservicex::Update::Create(value) => {\nif dry {\nreturn Ok(tonic::Response::new(value));\n}\nreq.%s = Some(value);\nlet out = %s;\ncall.after_create(&out).await?;\nout\n}\nservicex::Update::Write { value, paths, preview } => {\nif dry {\nreturn Ok(tonic::Response::new(preview));\n}\nreq.%s = Some(value);\n%slet out = %s;\ncall.after_update(&out).await?;\nout\n}\n};\n", mask, scalar(m.AllowMissing, "false"), field(m.Body), run, field(m.Body), writeMask, run)
	case spec.Delete:
		skipped := "()"
		preview := "()"
		bind := "_"
		if !m.ReturnsEmpty {
			bind = "existing"
			skipped = t.typ(r.Message) + " { name: name.clone(), ..Default::default() }"
			preview = "existing.unwrap_or_default()"
		}
		allow := scalar(m.AllowMissing, "false")
		fmt.Fprintf(b, "let name = req.%s.clone();\nlet existing = %s;\nlet allow_missing = %s;\nmatch call.delete(&name, %s, allow_missing, %s, existing).await? {\nservicex::Delete::Skip => return Ok(tonic::Response::new(%s)),\nservicex::Delete::Proceed(%s) => {\nif %s {\nreturn Ok(tonic::Response::new(%s));\n}\n}\n}\nlet out = match handler.call(ctx.clone(), req).await {\nErr(e) if allow_missing && e.code() == tonic::Code::NotFound => return Ok(tonic::Response::new(%s)),\nresult => result.map_err(|e| call.mapped(e))?,\n};\ncall.after_delete(&name).await?;\n", field(m.Name), existing("name.clone()"), allow, borrowed(m.Etag), scalar(m.Force, "false"), skipped, bind, dry, preview, skipped)
	case spec.Undelete:
		fmt.Fprintf(b, "let name = req.%s.clone();\nlet existing = %s;\nlet preview = call.undelete(&name, %s, existing).await?;\nif %s {\nreturn Ok(tonic::Response::new(preview.unwrap_or_default()));\n}\nlet out = %s;\n", field(m.Name), existing("name.clone()"), borrowed(m.Etag), dry, run)
	}
}
