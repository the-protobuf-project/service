// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

// view_adapters.go prepares the runtime-go store adapters of a package. Not
// checked until SEAM(P4): an adapter is generated with store=true only.

import (
	"slices"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

type adaptersFile struct {
	Banner  string
	Package string
	Imports []string
	Events  *eventStoreView
	Idem    *idemView
}

// fieldView is one mapped field of an adapter's record.
type fieldView struct {
	GoName     string // struct field, "PositionTime"
	Get        string // getter, "GetPositionTime()"
	Proto      string // proto name, "position_time"
	OutputOnly bool
}

type eventStoreView struct {
	WebhookPB, DeliveryPB, CursorPB       string
	WebhookRepo, DeliveryRepo, CursorRepo string
	Webhook, Delivery, Cursor             map[string]*fieldView
	PausedValue                           string // qualified enum value, "" when paused is a bool or absent
	Pending, Succeeded, Failed            string
	StateEnumName                         string // proto enum name, for filter literals
	PendingLit, SucceededLit, FailedLit   string
	CursorCollection                      string
	WebhookWildcard                       string // "webhooks/-"
	WebhookSoftDelete                     bool
	DeliveryRemove                        string
}

type idemView struct {
	PB, Repo       string
	Remove         string
	F              map[string]*fieldView
	InFlight, Done string
}

func fieldsOf(a *spec.Adapter) map[string]*fieldView {
	out := map[string]*fieldView{}
	for k, fd := range a.Fields {
		out[k] = &fieldView{GoName: fd.GoName, Get: getter(fd), Proto: fd.Name, OutputOnly: slices.Contains(fd.IR.Behavior, "output_only")}
	}
	return out
}

// removeOf is the repository call that removes one of r's records for good.
func removeOf(r *spec.Resource) string {
	if r.SoftDelete {
		return "Purge"
	}
	return "Delete"
}

func (g *generator) adaptersFileView(pkg *spec.Package) (*adaptersFile, []string, error) {
	if len(pkg.Adapters) == 0 {
		return nil, nil, nil
	}
	byRole := map[string]*spec.Adapter{}
	for _, a := range pkg.Adapters {
		byRole[a.Role] = a
	}
	im := g.newImports()
	im.std("context")
	im.use(repoxImport, "repox")
	f := &adaptersFile{Package: pkg.GoPackage}
	var warnings []string
	repo := func(r *spec.Resource) string {
		return im.use(r.Repository.Path, r.Repository.Name) + "." + r.RepoInterface
	}
	w, d, c := byRole["Webhook"], byRole["Delivery"], byRole["FeedCursor"]
	switch {
	case w != nil && d != nil && c != nil:
		im.use("github.com/the-protobuf-project/runtime-go/events", "events")
		im.std("time", "fmt")
		ev := &eventStoreView{
			WebhookPB: im.qualify(w.Resource.Message), DeliveryPB: im.qualify(d.Resource.Message), CursorPB: im.qualify(c.Resource.Message),
			WebhookRepo:       repo(w.Resource),
			DeliveryRepo:      repo(d.Resource),
			CursorRepo:        repo(c.Resource),
			Webhook:           fieldsOf(w),
			Delivery:          fieldsOf(d),
			Cursor:            fieldsOf(c),
			PausedValue:       im.value(w.States["PAUSED"]),
			Pending:           im.value(d.States["PENDING"]),
			Succeeded:         im.value(d.States["SUCCEEDED"]),
			Failed:            im.value(d.States["FAILED"]),
			PendingLit:        d.States["PENDING"].Name,
			SucceededLit:      d.States["SUCCEEDED"].Name,
			FailedLit:         d.States["FAILED"].Name,
			CursorCollection:  c.Resource.Collection(),
			WebhookWildcard:   d.Resource.Segments[0].Collection + "/-",
			WebhookSoftDelete: w.Resource.SoftDelete,
			DeliveryRemove:    removeOf(d.Resource),
		}
		if ev.Webhook["paused"] != nil {
			ev.PausedValue = ""
		}
		f.Events = ev
	case w != nil || d != nil || c != nil:
		warnings = append(warnings, "package "+pkg.ProtoPackage+" marks some but not all of the webhook, delivery and feed cursor roles; the events.Store adapter needs all three in one package, so none is generated")
	}
	if k := byRole["IdempotencyKey"]; k != nil {
		f.Idem = &idemView{
			PB:       im.qualify(k.Resource.Message),
			Repo:     repo(k.Resource),
			Remove:   removeOf(k.Resource),
			F:        fieldsOf(k),
			InFlight: im.value(k.States["IN_FLIGHT"]),
			Done:     im.value(k.States["DONE"]),
		}
		im.use("github.com/the-protobuf-project/runtime-go/grpc/idempotency", "idempotency")
	}
	if f.Events == nil && f.Idem == nil {
		return nil, warnings, nil
	}
	lines, err := im.lines(pkg.Dir + "/adapters.svc.go")
	if err != nil {
		return nil, nil, err
	}
	f.Imports = lines
	return f, warnings, nil
}
