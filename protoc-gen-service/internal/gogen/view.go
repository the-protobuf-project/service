// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// view.go is the template data of a server file: the types the templates
// read. A view is built by view_service.go.

type serverFile struct {
	Banner  string
	Package string
	Imports []string
	S       *serviceView
}

type serviceView struct {
	GoName, FullName string
	Grpc             string // qualifier of the gRPC stubs
	Domain           string
	Resources        []*resourceView
	Methods          []*methodView
	Hooks            []hookView
	Custom           []string // custom method names, for the doc comment
	// Logic are the custom methods <S>Logic declares and the server runs
	// through Options().Run: unary and streaming alike.
	Logic  []logicView
	EmptyQ string // emptypb qualifier
	// Handlers are every method's handler, in proto order: the handler
	// model's <S>Handlers fields.
	Handlers []handlerView
	// Errors is set when the package declares error reasons: the server's
	// default translator then registers its Kinds() and Reasons().
	Errors bool
}

// handlerView is one field of the handler model's <S>Handlers.
type handlerView struct {
	GoName string
	Sig    string // the function type
	Kind   string
}

// logicView is one custom method.
type logicView struct {
	GoName, Req, Resp string
	// Stream is "" for a unary method, else "server", "client" or "bidi".
	Stream string
}

type resourceView struct {
	GoName      string // "Organization"
	PB          string // "organizationv1.Organization"
	Field       string // Repositories field, "Organizations"
	Repo        string // "organization.OrganizationRepository"
	Type        string
	Singular    string
	Var         string // unexported prefix, "organization"
	Collection  string // own collection id, "events"
	Collections string // Go literal
	Parent      string // Go literal of the parent collections
	Parented    bool
	HasEtag     bool
	Required    string // Go literal or "nil"
	OutputOnly  string
	Immutable   string
	HasImmut    bool
	// SoftDelete is AIP-164's delete_time: the handler model reads it to
	// tell a deleted record.
	SoftDelete bool
	// Remove is the repository call that removes a record for good: Purge
	// for a soft-deletable resource, Delete for any other.
	Remove string
	// Hooks this resource's methods call.
	HookCreate, HookUpdate, HookDelete, HookUndelete, HookParent bool
}

type hookView struct {
	Doc, Name, Params, Call string
}

type methodView struct {
	Kind   string
	GoName string
	Req    string
	Resp   string
	R      *resourceView
	// Getters, "" when the request lacks the field.
	Name, Parent, Body, BodyField, ID, IDField, UpdateMask, Etag, AllowMissing, ValidateOnly, Force string
	PageSize, PageToken, Filter, OrderBy, ShowDeleted, ReadMask                                     string
	Items, Next                                                                                     string
	ReturnsEmpty                                                                                    bool
	HasCreate                                                                                       bool // the service also creates this resource (allow_missing)
	// The handler model's setters: the Go names of the body and update_mask
	// fields, and Get, the service's Get of the resource it reads the stored
	// record with (nil when the service has none).
	BodyGo, MaskGo string
	Get            *getView
}

// getView is the Get a handler-model method reads the stored record with.
type getView struct {
	GoName, Req, NameGo string
}

type registerFile struct {
	Banner   string
	Package  string
	Imports  []string
	Services []registerService
}

type registerService struct {
	GoName   string
	Grpc     string // "organizationv1grpc"
	Gateway  string // "" when none
	MCP      string // "" when none
	Standard bool
}
