// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package integration

import (
	"context"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"

	"github.com/the-protobuf-project/runtime-go/grpc/servicex"
	"github.com/the-protobuf-project/service/examples/generated/go/acme/directory/v1"
	"github.com/the-protobuf-project/service/examples/generated/repository/acme/directory"
	"github.com/the-protobuf-project/service/examples/generated/service/acme/directory/v1/directoryv1svc"
)

// siteHooks is freebusy's tenancy rule as hooks: a site belongs to a live
// organization, and a site that still "has resources" cannot be deleted. It
// is all the hand-written code an organizational unit server needs.
type siteHooks struct {
	directoryv1svc.NopOrganizationalUnitsHooks
	orgs directory.OrganizationRepository
}

func (h siteHooks) ValidateOrganizationalUnit(ctx context.Context, _ servicex.Op, m *directoryv1.OrganizationalUnit, paths []string) error {
	if !servicex.Touches(paths, "organization") {
		return nil
	}
	org, err := h.orgs.Get(ctx, m.GetOrganization())
	switch {
	case servicex.IsNotFound(err):
		return servicex.Missing("ORGANIZATION_NOT_FOUND", "directory.acme.example/Organization", m.GetOrganization(),
			fmt.Sprintf("organization %q does not exist", m.GetOrganization()), "Create it first with CreateOrganization")
	case err != nil:
		return err
	case org.GetDeleteTime() != nil:
		return servicex.Blocked("ORGANIZATION_DELETED", "directory.acme.example/Organization", m.GetOrganization(),
			fmt.Sprintf("organization %q is deleted", m.GetOrganization()), "Restore it with UndeleteOrganization")
	}
	return nil
}

func (siteHooks) BeforeDeleteOrganizationalUnit(_ context.Context, name string, _ bool) error {
	if name == "organizationalUnits/busy" {
		return servicex.Blocked("SITE_HAS_RESOURCES", "directory.acme.example/OrganizationalUnit", name,
			"organizational unit "+name+" still has resources", "Delete or move them first")
	}
	return nil
}

func TestHooks(t *testing.T) {
	repos, c := directory.New(open(t)), ctx(t)
	orgs := directoryv1svc.NewOrganizationsServer(directoryv1svc.OrganizationsRepositories{Organizations: repos.Organizations}, nil)
	sites := directoryv1svc.NewOrganizationalUnitsServer(
		directoryv1svc.OrganizationalUnitsRepositories{OrganizationalUnits: repos.OrganizationalUnits},
		siteHooks{orgs: repos.Organizations})

	_, err := sites.CreateOrganizationalUnit(c, &directoryv1.CreateOrganizationalUnitRequest{
		OrganizationalUnitId: "riverside",
		OrganizationalUnit:   &directoryv1.OrganizationalUnit{DisplayName: "Riverside", Organization: "organizations/none"},
	})
	wantStatus(t, err, codes.NotFound, "ORGANIZATION_NOT_FOUND")

	must(orgs.CreateOrganization(c, &directoryv1.CreateOrganizationRequest{OrganizationId: "acme", Organization: &directoryv1.Organization{DisplayName: "Acme"}}))
	for _, id := range []string{"riverside", "busy"} {
		must(sites.CreateOrganizationalUnit(c, &directoryv1.CreateOrganizationalUnitRequest{
			OrganizationalUnitId: id,
			OrganizationalUnit:   &directoryv1.OrganizationalUnit{DisplayName: id, Organization: "organizations/acme"},
		}))
	}
	_, err = sites.DeleteOrganizationalUnit(c, &directoryv1.DeleteOrganizationalUnitRequest{Name: "organizationalUnits/busy"})
	wantStatus(t, err, codes.FailedPrecondition, "SITE_HAS_RESOURCES")

	must(orgs.DeleteOrganization(c, &directoryv1.DeleteOrganizationRequest{Name: "organizations/acme"}))
	_, err = sites.UpdateOrganizationalUnit(c, &directoryv1.UpdateOrganizationalUnitRequest{
		OrganizationalUnit: &directoryv1.OrganizationalUnit{Name: "organizationalUnits/riverside", Organization: "organizations/acme"},
	})
	wantStatus(t, err, codes.FailedPrecondition, "ORGANIZATION_DELETED")
	// A mask that leaves the organization alone does not consult it.
	must(sites.UpdateOrganizationalUnit(c, &directoryv1.UpdateOrganizationalUnitRequest{
		OrganizationalUnit: &directoryv1.OrganizationalUnit{Name: "organizationalUnits/riverside", DisplayName: "Riverside Court"},
	}))
}
