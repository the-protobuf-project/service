// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"path"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

func (b *builder) service(f *irv1.File, svc *irv1.Service) (*Service, error) {
	bind := Bindings{}
	if b.opts.BindingsFor != nil {
		bind = b.opts.BindingsFor(f.Package)
	}
	gf, err := b.names.File(f.Name)
	if err != nil {
		return nil, err
	}
	expand := func(tpl string) GoPkg {
		if tpl == "" || tpl == "{import_path}" {
			return GoPkg{Path: gf.ImportPath, Name: gf.PackageName}
		}
		p := strings.NewReplacer(
			"{import_path}", gf.ImportPath,
			"{package}", gf.PackageName,
			"{proto_dir}", path.Dir(f.Name),
		).Replace(tpl)
		return GoPkg{Path: p, Name: path.Base(p)}
	}
	d, err := b.g.Files.FindDescriptorByName(protoreflect.FullName(svc.Name))
	sd, ok := d.(protoreflect.ServiceDescriptor)
	if err != nil || !ok {
		return nil, fmt.Errorf("service: the request holds no service %q", svc.Name)
	}
	goName, err := b.names.Service(svc.Name)
	if err != nil {
		return nil, err
	}
	s := &Service{
		Proto:    &ServiceDecl{FullName: svc.Name, Name: lastPart(svc.Name), File: f.Name, Desc: sd, IR: svc},
		GoName:   goName,
		FullName: svc.Name,
		Grpc:     expand(bind.Grpc),
	}
	if b.opts.Gateway && hasHTTP(svc) {
		gw := expand(bind.Gateway)
		s.Gateway = &gw
	}
	if b.opts.MCP {
		m := expand(bind.MCP)
		s.MCP = &m
	}
	host := svc.DefaultHost
	switch {
	case b.opts.ErrorDomain != "":
		s.Domain = b.opts.ErrorDomain
	case host != "":
		s.Domain = host
	default:
		s.Domain = f.Package
	}
	if host != "" {
		s.EventSource = "//" + host
	} else {
		s.EventSource = "//" + f.Package
	}

	seen := map[*Resource]bool{}
	for i := range svc.Methods {
		meth, err := b.method(s, &svc.Methods[i])
		if err != nil {
			return nil, err
		}
		s.Methods = append(s.Methods, meth)
		if r := meth.Resource; r != nil && !seen[r] {
			seen[r] = true
			s.Resources = append(s.Resources, r)
		}
	}
	return s, nil
}

// hasHTTP reports whether any method of svc has a google.api.http rule.
func hasHTTP(svc *irv1.Service) bool {
	for i := range svc.Methods {
		if len(svc.Methods[i].HTTP) > 0 {
			return true
		}
	}
	return false
}

// decl is the declaration of the method m of s, with its messages.
func (b *builder) decl(s *Service, m *irv1.Method) (*MethodDecl, error) {
	d, err := b.g.Files.FindDescriptorByName(protoreflect.FullName(m.Name))
	md, ok := d.(protoreflect.MethodDescriptor)
	if err != nil || !ok {
		return nil, fmt.Errorf("service: the request holds no method %q", m.Name)
	}
	goName, err := b.names.Method(m.Name)
	if err != nil {
		return nil, err
	}
	in, err := b.message(m.Input)
	if err != nil {
		return nil, err
	}
	out, err := b.message(m.Output)
	if err != nil {
		return nil, err
	}
	return &MethodDecl{
		FullName: m.Name, Name: lastPart(m.Name), GoName: goName, Desc: md, IR: m, Input: in, Output: out,
		ClientStreaming: m.ClientStreaming, ServerStreaming: m.ServerStreaming,
	}, nil
}
