// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"fmt"

	"github.com/the-protobuf-project/runtime-go/grpc/servicex"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/booking/v1"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/calendar/v1"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/directory/v1"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/booking/v1/bookingv1svc"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/directory/v1/directoryv1svc"
	"github.com/the-protobuf-project/service/examples/generated/service/app/server"
)

// logic is the business logic acme's custom methods need: the application's
// half of the Provision, written over the Deps.
type logic struct{ repos server.Repositories }

func (logic) ReleaseHold(context.Context, *bookingv1.ReleaseHoldRequest) (*bookingv1.Hold, error) {
	return nil, servicex.Blocked(bookingv1svc.ReasonHoldNotActive, "booking.acme.example/Hold", "", "the hold is not active", "Create another")
}

func (logic) CreateReservation(context.Context, *bookingv1.CreateReservationRequest) (*bookingv1.Reservation, error) {
	return &bookingv1.Reservation{}, nil
}

// QueryFreeBusy fails with another package's sentinel, which the shell's
// translator renders because it knows every package's kinds.
func (l logic) QueryFreeBusy(ctx context.Context, req *calendarv1.QueryFreeBusyRequest) (*calendarv1.QueryFreeBusyResponse, error) {
	if req.GetName() == "calendars/full" {
		return nil, fmt.Errorf("calendar %s: %w", req.GetName(), bookingv1svc.ErrCapacityExhausted)
	}
	cal, err := l.repos.Calendar.Calendars.Get(ctx, req.GetName())
	if err != nil {
		return nil, servicex.NotFoundAs(err, "calendar.acme.example/Calendar", req.GetName())
	}
	return &calendarv1.QueryFreeBusyResponse{Busy: int32(len(cal.GetDisplayName()))}, nil
}

func (logic) ExpandEvent(context.Context, *calendarv1.ExpandEventRequest) (*calendarv1.ExpandEventResponse, error) {
	return &calendarv1.ExpandEventResponse{}, nil
}

// countingHooks counts the organizations created, through a provisioned hook.
type countingHooks struct {
	directoryv1svc.NopOrganizationsHooks
	created *int
}

func (h countingHooks) AfterCreateOrganization(context.Context, *directoryv1.Organization) error {
	*h.created++
	return nil
}

func provision(created *int) server.Provider {
	return func(d *server.Deps) (server.Provision, error) {
		l := logic{repos: d.Repos}
		return server.Provision{
			Hooks: server.Hooks{Organizations: countingHooks{created: created}},
			Logic: server.Logic{Holds: l, Reservations: l, Calendars: l, Events: l, Activity: l},
		}, nil
	}
}
