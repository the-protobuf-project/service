// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// app_view.go is the template data of the application shell: the types the
// app_*.tmpl templates read. app_model.go builds them.

import "github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"

// appView is the data of every shell file.
type appView struct {
	Banner  string
	Imports []string

	Name  string // "acme"
	Env   string // "ACME_", the environment variable prefix
	Title string // "Acme"

	// Import paths of the shell's packages.
	Config, Telemetry, Database, Server, App string

	Repos    []appRepo
	Services []*appService
	Packages []*appPackage
	// Errors are the qualifiers of the packages that declare error reasons.
	Errors []string

	Webhooks *appWebhooks
	Idem     *appIdem
	Feeds    []string // "calendarv1svc.EventFeed(r.Calendar.Events)"
	Purge    []appPurge

	// ErrorDocs are the packages' error references, StandardReasons the
	// generated servers' own, for the run's errors.md.
	ErrorDocs       []*errorsFile
	StandardReasons []*spec.ErrorReason

	// Domain is the first service's ErrorInfo domain, for the shell's own
	// refusals (idempotency); EventSource its CloudEvents source.
	Domain, EventSource string
}

// appRepo is one repository package, opened on the shared connection.
type appRepo struct {
	Field string // Repositories field, "Calendar"
	Pkg   string // qualifier, "calendar"
}

// appService is one service the shell assembles and registers.
type appService struct {
	Field    string // Services, Hooks, Logic and Overrides field
	GoName   string
	FullName string
	Pkg      string // the generated package's qualifier, "calendarv1svc"
	Grpc     string // the gRPC stubs' qualifier
	// Generated reports a generated server; without one (every method
	// custom and streaming), Overrides must name the implementation.
	Generated bool
	Hooks     bool
	Logic     []string // its Logic methods, for the startup check's message
	Repos     string   // the <S>Repositories literal
	Domain    string
	// Cached is a service with a list-cached resource (cache=true): the
	// assembly wraps its repositories with Cached<S>Repositories.
	Cached bool
}

// appPackage is one generated package, registered through its RegisterAll.
type appPackage struct {
	Pkg      string
	Services []*appService
}

type appWebhooks struct {
	Store string // the EventStore literal
}

type appIdem struct {
	Store string
}

// appPurge is one soft-deletable resource the purger sweeps.
type appPurge struct {
	Kind string // "event"
	List string // "r.Calendar.Events.List(ctx, \"calendars/-\", in)"
	Repo string // "r.Calendar.Events"
}
