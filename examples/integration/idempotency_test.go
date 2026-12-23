// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/wrapperspb"

	"github.com/the-protobuf-project/runtime-go/grpc/idempotency"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/idempotency/v1"
	"github.com/the-protobuf-project/service/examples/generated/repository/acme/requestkeys"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/idempotency/v1/idempotencyv1svc"
)

// TestIdempotency runs runtime-go's idempotency interceptor over the
// generated idempotency.Store: a request_id replayed returns the first
// response without running the handler again.
func TestIdempotency(t *testing.T) {
	conn, c := open(t), ctx(t)
	store := &idempotencyv1svc.IdempotencyStore{Keys: requestkeys.New(conn).IdempotencyKeys}
	intercept := idempotency.Interceptor(store, idempotency.Options{Domain: "booking.acme.example"})

	runs := 0
	handler := func(context.Context, any) (any, error) {
		runs++
		return wrapperspb.String("first"), nil
	}
	info := &grpc.UnaryServerInfo{FullMethod: "/acme.booking.v1.Reservations/CreateReservation"}
	// Any request declaring a string request_id opts in; the key message
	// itself has one.
	withID := func(id string) any { return &idempotencyv1.IdempotencyKey{RequestId: id} }

	first := must(intercept(c, withID("7f9c2a52-1b9e-4d3f-9a8e-0c1d2e3f4a5b"), info, handler))
	again := must(intercept(c, withID("7f9c2a52-1b9e-4d3f-9a8e-0c1d2e3f4a5b"), info, handler))
	if runs != 1 {
		t.Fatalf("the handler ran %d times for one request_id", runs)
	}
	if first.(*wrapperspb.StringValue).GetValue() != again.(*wrapperspb.StringValue).GetValue() {
		t.Fatalf("the replay returned %v, want %v", again, first)
	}
}
