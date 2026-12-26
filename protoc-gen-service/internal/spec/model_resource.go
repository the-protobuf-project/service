// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

// Resource is one AIP resource a service serves over a generated repository.
type Resource struct {
	Message *Message
	Type    string // "the-protobuf-project.org/Organization"
	Pattern string // "organizations/{organization}"
	// Segments are the pattern's collection/{var} pairs.
	Segments []Segment
	Singular string // "organization", "organizational_unit"
	// Repository is the store's generated package for the resource's schema,
	// RepoInterface its interface ("OrganizationRepository"); the layout is
	// the store's (internal/layout).
	Repository    GoPkg
	RepoInterface string
	// Database is the datasource's database name as the layout spells it
	// ("shop_db"), which Repository's directory ("shopdb") does not keep.
	Database string
	// Parented is the store's rule: a pattern of more than one segment, whose
	// Create and List take a parent.
	Parented   bool
	SoftDelete bool // AIP-164 delete_time: Undelete exists
	HasEtag    bool

	// Field sets by google.api.field_behavior (kiln's aip.required,
	// aip.output_only and aip.immutable facts), by proto name.
	Required   []string
	OutputOnly []string
	Immutable  []string

	Events *Events // nil when the resource declares none
}

// Collections are r's pattern collections, in order.
func (r *Resource) Collections() []string {
	out := make([]string, len(r.Segments))
	for i, s := range r.Segments {
		out[i] = s.Collection
	}
	return out
}

// ParentCollections are the collections of r's parent pattern.
func (r *Resource) ParentCollections() []string {
	c := r.Collections()
	if len(c) == 0 {
		return nil
	}
	return c[:len(c)-1]
}

// Collection is r's own collection id ("events").
func (r *Resource) Collection() string { return r.Segments[len(r.Segments)-1].Collection }

// Segment is one collection/{var} pair of a resource pattern.
type Segment struct {
	Collection string
	Var        string
}

// Events are a resource's event declarations.
type Events struct {
	Prefix   string // "freebusy.reservation.v1.reservation"
	ID       string // the feed's cursor id
	ScopeVar string // (service.v1.event).scope
	// ScopeCollection is the collection of ScopeVar's segment, "" for none.
	ScopeCollection string
	// Feed is set when the resource can be read as a change feed: it has an
	// update_time and an etag, and Feed is its read mask.
	Feed      []string
	Lifecycle []Lifecycle // the lifecycle events not omitted
	// State is the enum field the state events read, StateEnum its enum, and
	// States the values that declare one. All empty when no value of the
	// resource's state enum declares an event.
	State     *Field
	StateEnum *Enum
	States    []StateEvent
}

// Lifecycle is one lifecycle event.
type Lifecycle struct {
	Suffix string // "created"
	GoName string // "Created"
	Type   string // "<prefix>.created"
}

// StateEvent is the event a record entering one state emits.
type StateEvent struct {
	Value *EnumValue
	Type  string
	// GoName is the value's suffix after the enum prefix, Pascal-cased
	// ("Confirmed" for RESERVATION_STATE_CONFIRMED).
	GoName string
}

// Method is one method of a service.
type Method struct {
	Proto    *MethodDecl
	Kind     Kind
	Resource *Resource // nil for Custom

	// The request fields a standard method reads; nil when absent.
	Name, Parent, Body, ID, UpdateMask, Etag *Field
	AllowMissing, ValidateOnly, Force        *Field
	PageSize, PageToken, Filter, OrderBy     *Field
	ShowDeleted, ReadMask                    *Field

	// List's response fields.
	Items, NextPageToken *Field

	// ReturnsEmpty is Delete or Purge answering google.protobuf.Empty rather
	// than the resource.
	ReturnsEmpty bool
}

// ErrorEnum is an enum of error reasons (service.v1.error_domain).
type ErrorEnum struct {
	Enum    *Enum
	Domain  string
	Reasons []*ErrorReason
}

// ErrorReason is one value of an ErrorEnum.
type ErrorReason struct {
	Name        string // "HOLD_NOT_ACTIVE": the value without the enum prefix
	GoName      string // "HoldNotActive"
	Code        string // the grpc codes constant, "FailedPrecondition"
	CodeName    string // "FAILED_PRECONDITION"
	Description string
	Fix         string
	Detail      string // "BadRequest", "ResourceInfo", "PreconditionFailure", ""
	Retryable   bool
	Sentinel    bool
}

// Adapter is a resource a runtime-go store keeps (service.v1.adapter).
type Adapter struct {
	Role     string // "Webhook", "Delivery", "FeedCursor", "IdempotencyKey"
	Resource *Resource
	// Fields maps each conventional field to the resource's field; a field
	// the resource lacks is absent.
	Fields map[string]*Field
	// StateEnum is the enum of the "state" field, nil when there is none.
	StateEnum *Enum
	// Enum values a state field maps from, by conventional suffix
	// ("PENDING", "PAUSED", "IN_FLIGHT").
	States map[string]*EnumValue
}
