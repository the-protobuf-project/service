// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/golden"

	"github.com/the-protobuf-project/service/plugin/generator"
)

// TestFeedsWatch checks that every resource with a change feed also gets an
// in-process watch: a runtime-go events.Watch over the resource's own names,
// re-reading through its repository, for the app shell to register with
// Connection.Observe (service#22).
func TestFeedsWatch(t *testing.T) {
	dir := filepath.Join("testdata", "cases", "booking")
	req := golden.BuildRequest(t, dir)
	p, err := protogen.Options{}.New(req)
	if err != nil {
		t.Fatal(err)
	}
	if err := protokit.RunPlugin(p, protokit.Options{Target: generator.TargetName}, casePlugin(dir)); err != nil {
		t.Fatal(err)
	}
	var feeds string
	for _, f := range p.Response().GetFile() {
		if strings.HasSuffix(f.GetName(), "/feeds.svc.go") {
			feeds = f.GetContent()
		}
	}
	if feeds == "" {
		t.Fatal("the booking case generated no feeds.svc.go")
	}
	for _, want := range []string{
		`func HoldWatch\(repo \w+\.HoldRepository\) \*events.Watch\[\*bookingv1.Hold\]`,
		`events.NewWatch\(events.WatchSpec\[\*bookingv1.Hold\]\{\s+Pattern:\s+"organizationalUnits/\*/holds/\*",\s+Get:\s+repo.Get,\s+NotFound:\s+repox.IsNotFound,`,
		`func ReservationWatch\(repo \w+\.ReservationRepository\) \*events.Watch\[\*bookingv1.Reservation\]`,
		`Pattern:\s+"organizationalUnits/\*/reservations/\*"`,
	} {
		if !regexp.MustCompile(want).MatchString(feeds) {
			t.Errorf("feeds.svc.go lacks %s", want)
		}
	}
}
