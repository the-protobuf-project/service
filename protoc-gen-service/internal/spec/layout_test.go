// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/kiln/abi/go/plugintest"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/layout"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// fake is a layout of one schema: every message has a repository of its own
// name, except the ones in none.
type fake struct{ none map[string]bool }

func (f fake) Repository(message string) (layout.Repository, bool, error) {
	if f.none[message] {
		return layout.Repository{}, false, nil
	}
	name := message[strings.LastIndex(message, ".")+1:]
	return layout.Repository{Database: "bookings", Dir: "bookings", Schema: "booking", Package: "booking", Table: name}, true, nil
}

func (fake) Repositories() ([]layout.Repository, error) {
	return []layout.Repository{
		{Database: "bookings", Dir: "bookings", Schema: "booking", Package: "booking", Table: "Hold"},
		{Database: "bookings", Dir: "bookings", Schema: "booking", Package: "booking", Table: "Reservation"},
		{Database: "archive", Dir: "archive", Schema: "docs", Package: "docs", Table: "Document"},
	}, nil
}

// modelWith builds the model of the booking case with the layout l.
func modelWith(t *testing.T, l layout.Layout) *spec.Model {
	t.Helper()
	param, err := os.ReadFile("../../testdata/booking/params")
	if err != nil {
		t.Fatal(err)
	}
	req := plugintest.Request(t, "../../testdata/booking/proto", strings.TrimSpace(string(param)))
	var m *spec.Model
	plugintest.Generate(t, plugin.Options{}, req, func(g *plugin.Gen) (err error) {
		m, _, err = buildWith(g, func(o *spec.Options) { o.Layout = l })
		return err
	})
	return m
}

// TestLayoutFillsTheRepositories: with a layout, a resource has the package and
// the interface the layout names, and the model lists the repositories of the
// run, sorted, once each.
func TestLayoutFillsTheRepositories(t *testing.T) {
	m := modelWith(t, fake{})
	hold := m.Packages[0].Services[0].Resources[0]
	if got := hold.Repository; got.Path != "example.com/gen/repository/bookings/booking" || got.Name != "booking" {
		t.Errorf("Repository = %+v", got)
	}
	if hold.RepoInterface != "HoldRepository" {
		t.Errorf("RepoInterface = %q", hold.RepoInterface)
	}
	var paths []string
	for _, r := range m.Repositories {
		paths = append(paths, r.Path)
	}
	want := "example.com/gen/repository/archive/docs example.com/gen/repository/bookings/booking"
	if got := strings.Join(paths, " "); got != want {
		t.Errorf("Repositories = %q, want %q", got, want)
	}
	if !strings.Contains(spec.Dump(m, true), "\nrepositories: 2\n") {
		t.Errorf("the dump has no repositories section:\n%s", spec.Dump(m, true))
	}
}

// TestLayoutRefusesAResource: a message the layout builds no repository for is no
// resource a server serves, with the old plugin's warning.
func TestLayoutRefusesAResource(t *testing.T) {
	m := modelWith(t, fake{none: map[string]bool{"acme.booking.v1.Hold": true}})
	holds := m.Packages[0].Services[0]
	for _, meth := range holds.Methods {
		if meth.Proto.Name == "GetHold" && meth.Kind != spec.Custom {
			t.Errorf("GetHold is %s, want Custom", meth.Kind)
		}
	}
	found := false
	for _, w := range m.Warnings {
		found = found || strings.HasPrefix(w, "acme.booking.v1.Holds.GetHold looks like a standard Get method but stays custom: "+
			"protoc-gen-store generates no repository for acme.booking.v1.Hold")
	}
	if !found {
		t.Errorf("no warning for GetHold: %q", m.Warnings)
	}
}
