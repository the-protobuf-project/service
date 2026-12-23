// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// adapters renders the store adapters of p: the spec of each role and the
// stores the roles make together.
func (t *Target) adapters(b *strings.Builder, p *spec.Package) error {
	roles := map[string]*spec.Adapter{}
	for _, a := range p.Adapters {
		if roles[a.Role] != nil {
			return fmt.Errorf("service: duplicate Rust adapter role %s in %s", a.Role, p.ProtoPackage)
		}
		roles[a.Role] = a
		keys := []string{}
		for k := range a.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(b, "const %s_SPEC: servicex::AdapterSpec = servicex::AdapterSpec { message:%s, collection:%s, parent:%s, fields:&[", strings.ToUpper(naming.Snake(a.Role)), q(string(a.Resource.Message.Desc.FullName())), q(a.Resource.Collection()), q(func() string {
			if a.Resource.Parented {
				return a.Resource.Segments[0].Collection + "/-"
			}
			return ""
		}()))
		for _, k := range keys {
			fmt.Fprintf(b, "(%s,%s,%t),", q(k), q(string(a.Fields[k].Desc.Name())), outputOnly(a.Fields[k]))
		}
		b.WriteString("], states:&[")
		keys = nil
		for k := range a.States {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(b, "(%s,%d,%s),", q(k), a.States[k].Desc.Number(), q(string(a.States[k].Desc.Name())))
		}
		b.WriteString("] };\n")
	}
	if a := roles["IdempotencyKey"]; a != nil {
		if a.Resource.Parented {
			return fmt.Errorf("service: Rust idempotency keys must be top-level resources")
		}
		typ := t.typ(a.Resource.Message)
		fmt.Fprintf(b, "pub type IdempotencyStore = servicex::IdempotencyStore<%s>;\npub fn idempotency_store(keys:std::sync::Arc<dyn servicex::Repository<%s>>,options:servicex::Options)->IdempotencyStore {servicex::IdempotencyStore{keys,options,spec:IDEMPOTENCY_KEY_SPEC}}\n", typ, typ)
	}
	w, d, c := roles["Webhook"], roles["Delivery"], roles["FeedCursor"]
	if w != nil || d != nil || c != nil {
		if w == nil || d == nil || c == nil {
			return fmt.Errorf("service: Rust event adapter requires webhook, delivery and feed cursor in one package")
		}
		if w.Resource.Parented || c.Resource.Parented {
			return fmt.Errorf("service: Rust webhook and cursor adapters require top-level resources")
		}
		wt, dt, ct := t.typ(w.Resource.Message), t.typ(d.Resource.Message), t.typ(c.Resource.Message)
		fmt.Fprintf(b, "pub type EventStore = servicex::EventStore<%s,%s,%s>;\npub fn event_store(webhooks:std::sync::Arc<dyn servicex::Repository<%s>>,deliveries:std::sync::Arc<dyn servicex::Repository<%s>>,cursors:std::sync::Arc<dyn servicex::Repository<%s>>,options:servicex::Options)->EventStore {servicex::EventStore{webhooks,deliveries,cursors,options,webhook_spec:WEBHOOK_SPEC,delivery_spec:DELIVERY_SPEC,cursor_spec:FEED_CURSOR_SPEC}}\n", wt, dt, ct, wt, dt, ct)
	}
	return nil
}

// outputOnly reports whether f is google.api.field_behavior OUTPUT_ONLY, from
// kiln's graph.
func outputOnly(f *spec.Field) bool { return slices.Contains(f.IR.Behavior, "output_only") }
