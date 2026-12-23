package main

import (
	"sort"
	"strconv"

	"github.com/the-protobuf-project/service/plugin/spec"
)

func dumpPackage(o *out, p *spec.Package) {
	o.line(0, "package %s", p.ProtoPackage)
	o.line(1, "dir: %s", p.Dir)
	o.line(1, "go_package: %s", p.GoPackage)
	for _, s := range p.Services {
		dumpService(o, s)
	}
	var feeds []string
	for _, r := range p.Feeds {
		feeds = append(feeds, msgName(r.Message))
	}
	o.line(1, "feeds: %s", list(feeds))
	for _, e := range p.Errors {
		o.line(1, "error_enum %s", e.Enum.Desc.FullName())
		o.line(2, "domain: %q", e.Domain)
		for _, r := range e.Reasons {
			o.line(2, "reason %s", r.Name)
			o.line(3, "go_name: %s", r.GoName)
			o.line(3, "code: %s %s", r.Code, r.CodeName)
			o.line(3, "description: %q", r.Description)
			o.line(3, "fix: %q", r.Fix)
			o.line(3, "detail: %q", r.Detail)
			o.line(3, "retryable: %t sentinel: %t", r.Retryable, r.Sentinel)
		}
	}
	for _, a := range p.Adapters {
		o.line(1, "adapter %s", a.Role)
		o.line(2, "resource: %s", msgName(a.Resource.Message))
		var keys []string
		for k := range a.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			o.line(2, "field %s: %s", k, fieldName(a.Fields[k]))
		}
		keys = keys[:0]
		for k := range a.States {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			o.line(2, "state %s: %s", k, a.States[k].Desc.Name())
		}
	}
}

func dumpService(o *out, s *spec.Service) {
	o.line(1, "service %s", s.FullName)
	o.line(2, "go_name: %s", s.GoName)
	o.line(2, "file: %s", s.Proto.Desc.ParentFile().Path())
	o.line(2, "grpc: %s", gopkg(&s.Grpc))
	o.line(2, "gateway: %s", gopkg(s.Gateway))
	o.line(2, "mcp: %s", gopkg(s.MCP))
	o.line(2, "domain: %q", s.Domain)
	o.line(2, "event_source: %q", s.EventSource)
	var rs []string
	for _, r := range s.Resources {
		rs = append(rs, msgName(r.Message))
	}
	o.line(2, "resources: %s", list(rs))
	o.line(2, "standard: %t", s.Standard())
	for _, m := range s.Methods {
		o.line(2, "method %s", m.Proto.Desc.Name())
		o.line(3, "go_name: %s", m.Proto.GoName)
		o.line(3, "input: %s", m.Proto.Input.Desc.FullName())
		o.line(3, "output: %s", m.Proto.Output.Desc.FullName())
		o.line(3, "streaming: client=%t server=%t", m.Proto.Desc.IsStreamingClient(), m.Proto.Desc.IsStreamingServer())
		o.line(3, "kind: %s", m.Kind)
		o.line(3, "resource: %s", resName(m.Resource))
		for _, f := range []struct {
			name string
			f    fieldRef
		}{
			{"Name", m.Name}, {"Parent", m.Parent}, {"Body", m.Body}, {"ID", m.ID}, {"UpdateMask", m.UpdateMask},
			{"Etag", m.Etag}, {"AllowMissing", m.AllowMissing}, {"ValidateOnly", m.ValidateOnly}, {"Force", m.Force},
			{"PageSize", m.PageSize}, {"PageToken", m.PageToken}, {"Filter", m.Filter}, {"OrderBy", m.OrderBy},
			{"ShowDeleted", m.ShowDeleted}, {"ReadMask", m.ReadMask}, {"Items", m.Items}, {"NextPageToken", m.NextPageToken},
		} {
			if f.f != nil {
				o.line(3, "field %s: %s", f.name, fieldName(f.f))
			}
		}
		o.line(3, "returns_empty: %s", strconv.FormatBool(m.ReturnsEmpty))
	}
}
