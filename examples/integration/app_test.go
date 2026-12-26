// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/the-protobuf-project/runtime-go/grpc/servicex"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/booking/v1"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/calendar/v1"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/directory/v1"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/booking/v1/bookingv1svc"
	"github.com/the-protobuf-project/service/examples/generated/service/app/database"
	"github.com/the-protobuf-project/service/examples/generated/service/app/server"
)

// TestShellRefusesAnIncompleteProvision: a custom method with no Logic stops
// the assembly, naming every one missing, rather than serving UNIMPLEMENTED.
func TestShellRefusesAnIncompleteProvision(t *testing.T) {
	_, _, err := server.NewGRPCServer(&database.Connection{PgSQLConn: open(t).Gorm}, nil)
	if err == nil {
		t.Fatal("an empty provision was accepted")
	}
	for _, want := range []string{"Logic.Holds", "Logic.Reservations", "Logic.Calendars", "Logic.Events", "Logic.Activity"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %s: %v", want, err)
		}
	}
}

// TestShellServes assembles acme through the generated shell -- repositories,
// hooks, logic, the run-wide translator, the interceptor chain and every
// package's registration -- and calls it as a client does.
func TestShellServes(t *testing.T) {
	created := 0
	srv, svc, err := server.NewGRPCServer(&database.Connection{PgSQLConn: open(t).Gorm}, provision(&created))
	if err != nil {
		t.Fatal(err)
	}
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	c := ctx(t)

	orgs := directoryv1.NewOrganizationsClient(conn)
	must(orgs.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "acme", Organization: &directoryv1.Organization{DisplayName: "Acme"}}))
	if created != 1 {
		t.Fatalf("the provisioned hook ran %d times", created)
	}
	// The run-wide translator renders the generated servers' own reasons.
	_, err = orgs.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: "organizations/none"})
	wantStatus(t, err, codes.NotFound, servicex.ReasonNotFound)

	cals := calendarv1.NewCalendarsClient(conn)
	must(cals.CreateCalendar(c, &calendarv1.CreateCalendarRequest{CalendarId: "rooms", Calendar: &calendarv1.Calendar{DisplayName: "Rooms"}}))
	if busy := must(cals.QueryFreeBusy(c, &calendarv1.QueryFreeBusyRequest{Name: "calendars/rooms"})).GetBusy(); busy != 5 {
		t.Fatalf("the Logic's QueryFreeBusy says %d", busy)
	}
	_, err = cals.QueryFreeBusy(c, &calendarv1.QueryFreeBusyRequest{Name: "calendars/full"})
	st := wantStatus(t, err, codes.FailedPrecondition, bookingv1svc.ReasonCapacityExhausted)
	if domainOf(st) != "calendar.acme.example" {
		t.Errorf("domain %q, want the Calendars service's", domainOf(st))
	}

	holds := bookingv1.NewHoldsClient(conn)
	_, err = holds.ReleaseHold(c, &bookingv1.ReleaseHoldRequest{Name: "holds/h"})
	wantStatus(t, err, codes.FailedPrecondition, bookingv1svc.ReasonHoldNotActive)

	if svc.Calendars == nil || svc.Dispatcher == nil || svc.Purger == nil {
		t.Fatal("the assembly left a server, the dispatcher or the purger unbuilt")
	}
}

// TestShellPurges: the generated purger removes a record soft-deleted longer
// ago than the retention, and leaves a live one.
func TestShellPurges(t *testing.T) {
	_, svc, err := server.NewGRPCServer(&database.Connection{PgSQLConn: open(t).Gorm}, provision(new(int)))
	if err != nil {
		t.Fatal(err)
	}
	c, orgs := ctx(t), svc.Organizations
	must(orgs.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "gone", Organization: &directoryv1.Organization{DisplayName: "Gone"}}))
	must(orgs.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "kept", Organization: &directoryv1.Organization{DisplayName: "Kept"}}))
	must(orgs.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: "organizations/gone"}))

	n, err := server.NewPurger(svc.Repos, 0, nil).Sweep(c)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("purged %d records, want 1", n)
	}
	_, err = orgs.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: "organizations/gone"})
	wantStatus(t, err, codes.NotFound, servicex.ReasonNotFound)
	must(orgs.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: "organizations/kept"}))
}
