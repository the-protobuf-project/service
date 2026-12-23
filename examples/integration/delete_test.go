// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"

	"testing"

	"google.golang.org/grpc/codes"

	"github.com/the-protobuf-project/runtime-go/grpc/servicex"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/directory/v1"
	"github.com/the-protobuf-project/service/examples/generated/repository/acme/directory"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/directory/v1/directoryv1svc"
)

// TestDeleteUndelete covers AIP-135 and AIP-164: soft delete, show_deleted,
// undelete, allow_missing and the etag guard.
func TestDeleteUndelete(t *testing.T) {
	s, c := organizations(t), ctx(t)
	org := must(s.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "acme", Organization: &directoryv1.Organization{DisplayName: "Acme"}}))

	_, err := s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName(), Etag: "stale"})
	wantStatus(t, err, codes.Aborted, servicex.ReasonConcurrentModification)
	must(s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName(), ValidateOnly: true}))
	if got := must(s.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: org.GetName()})); got.GetDeleteTime() != nil {
		t.Fatal("validate_only deleted")
	}
	must(s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName(), Etag: org.GetEtag()}))

	got := must(s.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: org.GetName()}))
	if got.GetDeleteTime() == nil {
		t.Fatal("a soft delete keeps the record, with a delete_time")
	}
	if n := len(must(s.ListOrganizations(c, &directoryv1.ListOrganizationsRequest{})).GetOrganizations()); n != 0 {
		t.Fatalf("List shows %d deleted organizations", n)
	}
	if n := len(must(s.ListOrganizations(c, &directoryv1.ListOrganizationsRequest{ShowDeleted: true})).GetOrganizations()); n != 1 {
		t.Fatalf("show_deleted shows %d", n)
	}
	_, err = s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName()})
	wantStatus(t, err, codes.NotFound, servicex.ReasonNotFound)
	must(s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: "organizations/never", AllowMissing: true}))

	back := must(s.UndeleteOrganization(c, &directoryv1.UndeleteOrganizationRequest{Name: org.GetName()}))
	if back.GetDeleteTime() != nil {
		t.Fatal("undelete left delete_time")
	}
	_, err = s.UndeleteOrganization(c, &directoryv1.UndeleteOrganizationRequest{Name: org.GetName()})
	wantStatus(t, err, codes.AlreadyExists, servicex.ReasonAlreadyExists)
}

// racingHooks writes the organization from BeforeDelete, after the server checked the request's etag and before the repository
// writes: a concurrent writer landing in exactly that window.
type racingHooks struct {
	directoryv1svc.NopOrganizationsHooks
	repos directory.OrganizationRepository
}

func (h racingHooks) BeforeDeleteOrganization(ctx context.Context, name string, _ bool) error {
	_, err := h.repos.Update(ctx, &directoryv1.Organization{Name: name, DisplayName: "raced"}, []string{"display_name"})
	return err
}

// TestEtagGuardsTheWrite: the request's etag reaches the repository's write
// (repox.IfMatch), so a write landing after the server's own check is caught
// there -- the delete is refused with ABORTED and the record left as it is.
func TestEtagGuardsTheWrite(t *testing.T) {
	repos := directory.New(open(t))
	s := directoryv1svc.NewOrganizationsServer(directoryv1svc.OrganizationsRepositories{Organizations: repos.Organizations}, racingHooks{repos: repos.Organizations})
	c := ctx(t)
	org := must(s.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "acme", Organization: &directoryv1.Organization{DisplayName: "Acme"}}))

	_, err := s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName(), Etag: org.GetEtag()})
	wantStatus(t, err, codes.Aborted, servicex.ReasonConcurrentModification)
	got := must(s.GetOrganization(c, &directoryv1.GetOrganizationRequest{Name: org.GetName()}))
	if got.GetDeleteTime() != nil || got.GetDisplayName() != "raced" {
		t.Fatalf("the raced delete went through: %v", got)
	}

	// Without an etag the delete is unguarded, as before.
	must(s.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: org.GetName()}))
}
