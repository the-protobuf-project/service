// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"

	"github.com/the-protobuf-project/service/examples/generated/go/acme/booking/v1"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/booking/v1/bookingv1svc"
)

// TestErrorReasons checks the translator generated from the proto's
// error_domain enum.
func TestErrorReasons(t *testing.T) {
	tr := bookingv1svc.NewTranslator()
	st := wantStatus(t, tr.ToStatus(errors.Join(bookingv1svc.ErrCapacityExhausted)), codes.FailedPrecondition, bookingv1svc.ReasonCapacityExhausted)
	if domainOf(st) != bookingv1svc.ErrorDomain {
		t.Errorf("domain %q", domainOf(st))
	}
	wantStatus(t, tr.ToStatus(bookingv1svc.NewHoldNotActive("booking.acme.example/Hold", "organizationalUnits/o/holds/h", "hold h is released")),
		codes.FailedPrecondition, bookingv1svc.ReasonHoldNotActive)
	wantStatus(t, tr.ToStatus(bookingv1svc.NewHoldNotFound("reservation.hold", "hold h does not exist")),
		codes.InvalidArgument, bookingv1svc.ReasonHoldNotFound)
	wantStatus(t, tr.ToStatus(bookingv1svc.ErrEngineBusy), codes.ResourceExhausted, bookingv1svc.ReasonEngineBusy)
	if !bookingv1svc.Retryable(bookingv1svc.ReasonEngineBusy) || bookingv1svc.Retryable(bookingv1svc.ReasonHoldNotActive) {
		t.Error("Retryable disagrees with the proto")
	}
}

// TestServerTranslatesDeclaredReasons checks that a generated server renders
// its package's declared reasons with their codes by default: a logic error
// wrapping ErrEngineBusy is RESOURCE_EXHAUSTED ENGINE_BUSY without the caller
// passing servicex.WithTranslator.
func TestServerTranslatesDeclaredReasons(t *testing.T) {
	srv := bookingv1svc.NewHoldsServer(bookingv1svc.HoldsRepositories{}, nil).WithLogic(busyHolds{})
	_, err := srv.ReleaseHold(context.Background(), &bookingv1.ReleaseHoldRequest{Name: "organizationalUnits/o/holds/h"})
	st := wantStatus(t, err, codes.ResourceExhausted, bookingv1svc.ReasonEngineBusy)
	if domainOf(st) != "booking.acme.example" {
		t.Errorf("domain %q", domainOf(st))
	}
}

// busyHolds is a HoldsLogic whose engine is always busy.
type busyHolds struct{}

func (busyHolds) ReleaseHold(context.Context, *bookingv1.ReleaseHoldRequest) (*bookingv1.Hold, error) {
	return nil, fmt.Errorf("release: %w", bookingv1svc.ErrEngineBusy)
}
