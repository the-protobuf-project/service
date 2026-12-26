// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import (
	"fmt"
	"strings"
)

// hooks are the hook methods r's generated methods call, in a stable order.
func hooks(r *resourceView) []hookView {
	ctx := "ctx context.Context"
	var out []hookView
	add := func(doc, name, params string) {
		out = append(out, hookView{Doc: doc, Name: name + r.GoName, Params: params})
	}
	if r.HookCreate || r.HookUpdate {
		add(fmt.Sprintf("Validate%s checks the %s about to be written, after the standard checks: a reference that must name a live resource, a rule between fields. paths is the update mask (empty: every field), nil on create.", r.GoName, strings.ReplaceAll(r.Singular, "_", " ")),
			"Validate", fmt.Sprintf("%s, op servicex.Op, m *%s, paths []string", ctx, r.PB))
	}
	if r.HookParent {
		add(fmt.Sprintf("ParentCheck%s checks the parent the %s is created or listed under, after its shape is checked: that it exists and is live, say. A List parent may hold AIP-159 wildcards.", r.GoName, strings.ReplaceAll(r.Singular, "_", " ")),
			"ParentCheck", fmt.Sprintf("%s, op servicex.Op, parent string", ctx))
	}
	if r.HookCreate {
		add(fmt.Sprintf("BeforeCreate%s runs last before a create is written (or, with validate_only, returned): m has its name, when the caller chose one, and no server-owned field.", r.GoName),
			"BeforeCreate", fmt.Sprintf("%s, parent string, m *%s", ctx, r.PB))
		add(fmt.Sprintf("AfterCreate%s runs after a create is written; an error fails the call, though the record stays.", r.GoName),
			"AfterCreate", fmt.Sprintf("%s, m *%s", ctx, r.PB))
	}
	if r.HookUpdate {
		add(fmt.Sprintf("BeforeUpdate%s runs last before an update is written (or previewed).", r.GoName),
			"BeforeUpdate", fmt.Sprintf("%s, m *%s, paths []string", ctx, r.PB))
		add(fmt.Sprintf("AfterUpdate%s runs after an update is written.", r.GoName),
			"AfterUpdate", fmt.Sprintf("%s, m *%s", ctx, r.PB))
	}
	if r.HookDelete {
		add(fmt.Sprintf("BeforeDelete%s runs before a delete; returning an error refuses it -- a parent that still has children, say. force is the request's force (AIP-135), false when it has none.", r.GoName),
			"BeforeDelete", fmt.Sprintf("%s, name string, force bool", ctx))
		add(fmt.Sprintf("AfterDelete%s runs after a delete.", r.GoName),
			"AfterDelete", fmt.Sprintf("%s, name string", ctx))
	}
	if r.HookUndelete {
		add(fmt.Sprintf("BeforeUndelete%s runs before an undelete; returning an error refuses it -- a parent that is itself deleted, say.", r.GoName),
			"BeforeUndelete", fmt.Sprintf("%s, name string", ctx))
	}
	return out
}
