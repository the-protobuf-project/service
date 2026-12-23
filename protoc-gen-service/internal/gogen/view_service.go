// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// view_service.go turns a service of the model into the data of its server
// file: qualified type names, getters, hooks and the import set.

import (
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// streamKind is m's streaming shape: "" for unary.
func streamKind(m *spec.MethodDecl) string {
	switch c, s := m.ClientStreaming, m.ServerStreaming; {
	case c && s:
		return "bidi"
	case c:
		return "client"
	case s:
		return "server"
	}
	return ""
}

func (g *generator) serviceFileView(pkg *spec.Package, svc *spec.Service) (*serverFile, error) {
	store := g.Store
	im := g.newImports()
	im.std("context")
	im.use(servicexImport, "servicex")
	if store {
		// The store model's translator Handles the repositories' reference
		// errors. Not checked until SEAM(P4).
		im.use(repoxImport, "repox")
	}
	v := &serviceView{
		GoName:   svc.GoName,
		FullName: svc.FullName,
		Grpc:     im.use(svc.Grpc.Path, svc.Grpc.Name),
		Domain:   svc.Domain,
		Errors:   len(pkg.Errors) > 0,
	}
	rv := map[*spec.Resource]*resourceView{}
	for _, r := range svc.Resources {
		x := resourceOf(svc, r, im.qualify(r.Message))
		if store {
			// Not checked until SEAM(P4).
			x.Repo = im.use(r.Repository.Path, r.Repository.Name) + "." + r.RepoInterface
		}
		rv[r] = x
		v.Resources = append(v.Resources, x)
		v.Hooks = append(v.Hooks, hooks(x)...)
	}
	for _, m := range svc.Methods {
		if m.Kind == spec.Custom {
			v.Custom = append(v.Custom, m.Proto.GoName)
			lv := logicView{GoName: m.Proto.GoName, Req: im.qualify(m.Proto.Input), Resp: im.qualify(m.Proto.Output), Stream: streamKind(m.Proto)}
			if lv.Stream != "" {
				im.use("google.golang.org/grpc", "grpc")
			}
			v.Logic = append(v.Logic, lv)
			v.Handlers = append(v.Handlers, handlerView{GoName: lv.GoName, Kind: "Custom", Sig: handlerSig(lv)})
			continue
		}
		mv := methodOf(svc, m, rv[m.Resource], im)
		if store && (m.Kind == spec.List || (m.Kind == spec.Delete || m.Kind == spec.Undelete) && m.Etag != nil && m.Resource.HasEtag) {
			im.use(repoxImport, "repox") // not checked until SEAM(P4)
		}
		if m.ReturnsEmpty {
			v.EmptyQ = im.use("google.golang.org/protobuf/types/known/emptypb", "emptypb")
		}
		if store && (m.Kind == spec.Create || (m.Kind == spec.Update && (m.AllowMissing != nil || m.ValidateOnly != nil))) {
			im.use("google.golang.org/protobuf/proto", "proto") // not checked until SEAM(P4)
		}
		if !store && (m.Kind == spec.Create || m.Kind == spec.Update || m.Kind == spec.Undelete && mv.Get != nil) {
			im.use("google.golang.org/protobuf/proto", "proto")
		}
		resp := mv.Resp
		if m.ReturnsEmpty {
			resp = v.EmptyQ + ".Empty"
		}
		v.Handlers = append(v.Handlers, handlerView{GoName: mv.GoName, Kind: mv.Kind, Sig: handlerSig(logicView{Req: mv.Req, Resp: resp})})
		v.Methods = append(v.Methods, mv)
	}
	lines, err := im.lines(pkg.Dir + "/" + snake(svc.GoName) + ".svc.go")
	if err != nil {
		return nil, err
	}
	return &serverFile{Package: pkg.GoPackage, Imports: lines, S: v}, nil
}

// resourceOf is the view of r as svc serves it; pb is the qualified Go type
// of its message.
func resourceOf(svc *spec.Service, r *spec.Resource, pb string) *resourceView {
	x := &resourceView{
		GoName:       r.Message.Go.Name,
		PB:           pb,
		Field:        naming.GoName(naming.Plural(naming.Snake(r.Message.Go.Name))),
		Type:         r.Type,
		Singular:     r.Singular,
		Var:          naming.LowerFirst(svc.GoName) + r.Message.Go.Name,
		Collection:   r.Collection(),
		Collections:  goList(r.Collections()),
		Parent:       goList(r.ParentCollections()),
		Parented:     r.Parented,
		HasEtag:      r.HasEtag,
		Required:     goList(r.Required),
		OutputOnly:   goList(r.OutputOnly),
		Immutable:    goList(r.Immutable),
		HasImmut:     len(r.Immutable) > 0,
		SoftDelete:   r.SoftDelete,
		Remove:       map[bool]string{true: "Purge", false: "Delete"}[r.SoftDelete],
		HookCreate:   svc.Has(r, spec.Create),
		HookUpdate:   svc.Has(r, spec.Update),
		HookDelete:   svc.Has(r, spec.Delete),
		HookUndelete: svc.Has(r, spec.Undelete),
		HookParent:   r.Parented && (svc.Has(r, spec.Create) || svc.Has(r, spec.List)),
	}
	if svc.Has(r, spec.Update) {
		for _, m := range svc.Methods {
			if m.Kind == spec.Update && m.Resource == r && m.AllowMissing != nil {
				x.HookCreate = true
				x.HookParent = x.HookParent || r.Parented
			}
		}
	}
	return x
}

// methodOf is the view of the standard method m of svc.
func methodOf(svc *spec.Service, m *spec.Method, r *resourceView, im *imports) *methodView {
	mv := &methodView{
		Kind:         m.Kind.String(),
		GoName:       m.Proto.GoName,
		Req:          im.qualify(m.Proto.Input),
		R:            r,
		Name:         getter(m.Name),
		Parent:       getter(m.Parent),
		Body:         getter(m.Body),
		ID:           getter(m.ID),
		UpdateMask:   getter(m.UpdateMask),
		Etag:         getter(m.Etag),
		AllowMissing: getter(m.AllowMissing),
		ValidateOnly: getter(m.ValidateOnly),
		Force:        getter(m.Force),
		PageSize:     getter(m.PageSize),
		PageToken:    getter(m.PageToken),
		Filter:       getter(m.Filter),
		OrderBy:      getter(m.OrderBy),
		ShowDeleted:  getter(m.ShowDeleted),
		ReadMask:     getter(m.ReadMask),
		ReturnsEmpty: m.ReturnsEmpty,
	}
	if m.Body != nil {
		mv.BodyField = m.Body.Name
		mv.BodyGo = m.Body.GoName
	}
	if m.ID != nil {
		mv.IDField = m.ID.Name
	}
	if !m.ReturnsEmpty {
		mv.Resp = im.qualify(m.Proto.Output)
	}
	if m.Items != nil {
		mv.Items, mv.Next = m.Items.GoName, m.NextPageToken.GoName
	}
	if m.UpdateMask != nil {
		mv.MaskGo = m.UpdateMask.GoName
	}
	for _, g := range svc.Methods {
		if g.Kind == spec.Get && g.Resource == m.Resource && m.Kind != spec.Get {
			mv.Get = &getView{GoName: g.Proto.GoName, Req: im.qualify(g.Proto.Input), NameGo: g.Name.GoName}
		}
	}
	return mv
}

// handlerSig is the function type of a handler-model handler: the gRPC
// method's own signature.
func handlerSig(l logicView) string {
	switch l.Stream {
	case "server":
		return fmt.Sprintf("func(req *%s, stream grpc.ServerStreamingServer[%s]) error", l.Req, l.Resp)
	case "client":
		return fmt.Sprintf("func(stream grpc.ClientStreamingServer[%s, %s]) error", l.Req, l.Resp)
	case "bidi":
		return fmt.Sprintf("func(stream grpc.BidiStreamingServer[%s, %s]) error", l.Req, l.Resp)
	}
	return fmt.Sprintf("func(ctx context.Context, req *%s) (*%s, error)", l.Req, l.Resp)
}
