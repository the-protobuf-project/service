// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/the-protobuf-project/runtime-go/database/repox"
	"github.com/the-protobuf-project/runtime-go/events"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/activity/v1"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/calendar/v1"
	"github.com/the-protobuf-project/service/examples/generated/repository/acme/calendar"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/calendar/v1/calendarv1svc"
	"github.com/the-protobuf-project/service/examples/generated/service/app/database"
	"github.com/the-protobuf-project/service/examples/generated/service/app/server"
)

// watchLogic serves WatchCalendar from the generated in-process watch
// (calendarv1svc.EventWatch): subscribe, then send the snapshot, then every
// change as it lands, until the client hangs up. A stream that fell behind
// ends UNAVAILABLE; the client subscribes again and replaces what it holds
// with the new snapshot.
type watchLogic struct {
	logic
	events calendar.EventRepository
	watch  *events.Watch[*calendarv1.Event]
}

func (l watchLogic) WatchCalendar(req *activityv1.WatchCalendarRequest, stream grpc.ServerStreamingServer[activityv1.WatchCalendarResponse]) error {
	ctx := stream.Context()
	names, overflowed, cancel := l.watch.Subscribe(ctx) // before the snapshot, so nothing slips between
	defer cancel()
	if err := l.snapshot(ctx, req.GetCalendar(), stream); err != nil {
		return err
	}
	for name := range names {
		if overflowed() { // names were dropped: the client resubscribes and replaces its state
			return status.Error(codes.Unavailable, "the watch fell behind; subscribe again")
		}
		if !strings.HasPrefix(name, req.GetCalendar()+"/") {
			continue
		}
		u, err := l.watch.Read(ctx, name) // what is stored, not what was attempted
		if err != nil {
			return err
		}
		if err := stream.Send(watchResponse(u)); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// snapshot sends every event of the calendar as it is now.
func (l watchLogic) snapshot(ctx context.Context, cal string, stream grpc.ServerStreamingServer[activityv1.WatchCalendarResponse]) error {
	for token := ""; ; {
		page, next, err := l.events.List(ctx, cal, repox.ListInput{PageToken: token})
		if err != nil {
			return err
		}
		for _, e := range page {
			if err := stream.Send(watchResponse(events.Update[*calendarv1.Event]{Name: e.GetName(), Record: e})); err != nil {
				return err
			}
		}
		if next == "" {
			return nil
		}
		token = next
	}
}

func watchResponse(u events.Update[*calendarv1.Event]) *activityv1.WatchCalendarResponse {
	change := events.Deleted
	if !u.Deleted {
		change = repox.Lifecycle(u.Record.GetCreateTime(), u.Record.GetUpdateTime(), nil)
	}
	return &activityv1.WatchCalendarResponse{Event: u.Name, Change: change}
}

// TestWatchStreamsWritesAsTheyLand serves WatchCalendar over the generated
// EventWatch, registered on the shell's connection, and sees the snapshot,
// then an update and a delete made through the API, and nothing of another
// calendar.
func TestWatchStreamsWritesAsTheyLand(t *testing.T) {
	provider := func(d *server.Deps) (server.Provision, error) {
		w := calendarv1svc.EventWatch(d.Repos.Calendar.Events)
		d.Conn.Observe(w)
		l := logic{repos: d.Repos}
		return server.Provision{Logic: server.Logic{
			Holds: l, Reservations: l, Calendars: l, Events: l,
			Activity: watchLogic{logic: l, events: d.Repos.Calendar.Events, watch: w},
		}}, nil
	}
	srv, _, err := server.NewGRPCServer(&database.Connection{PgSQLConn: open(t).Gorm}, provider)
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

	cals, evs := calendarv1.NewCalendarsClient(conn), calendarv1.NewEventsClient(conn)
	for _, id := range []string{"rooms", "other"} {
		must(cals.CreateCalendar(c, &calendarv1.CreateCalendarRequest{CalendarId: id, Calendar: &calendarv1.Calendar{DisplayName: id}}))
	}
	create := func(parent, id string) {
		must(evs.CreateEvent(c, &calendarv1.CreateEventRequest{Parent: parent, EventId: id,
			Event: &calendarv1.Event{Summary: id, StartTime: timestamppb.Now()}}))
	}
	create("calendars/rooms", "standup")

	watchCtx, hangUp := context.WithCancel(c)
	defer hangUp()
	stream := must(activityv1.NewActivityClient(conn).WatchCalendar(watchCtx, &activityv1.WatchCalendarRequest{Calendar: "calendars/rooms"}))
	next := func() string {
		t.Helper()
		msg := must(stream.Recv())
		return msg.GetEvent() + " " + msg.GetChange()
	}
	if got := next(); got != "calendars/rooms/events/standup created" {
		t.Fatalf("the snapshot sent %q", got)
	}

	create("calendars/other", "elsewhere")
	must(evs.UpdateEvent(c, &calendarv1.UpdateEventRequest{
		Event:      &calendarv1.Event{Name: "calendars/rooms/events/standup", Summary: "Standup, moved"},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"summary"}},
	}))
	if got := next(); got != "calendars/rooms/events/standup updated" {
		t.Fatalf("after an update the stream sent %q", got)
	}
	must(evs.DeleteEvent(c, &calendarv1.DeleteEventRequest{Name: "calendars/rooms/events/standup"}))
	if got := next(); got != "calendars/rooms/events/standup deleted" {
		t.Fatalf("after a delete the stream sent %q", got)
	}

	hangUp()
	if _, err := stream.Recv(); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("the stream did not end when the client hung up: %v", err)
	}
}
