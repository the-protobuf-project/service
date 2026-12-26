// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// q quotes s as a Rust string literal.
func q(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 32 || r == 127 {
				fmt.Fprintf(&b, `\u{%x}`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ident is s as a Rust identifier: snake_case, a keyword as a raw identifier
// (and crate, self and super with an underscore, which cannot be raw).
func ident(s string) string { return naming.RustIdent(naming.Snake(s)) }

// wellKnown are the messages of google.protobuf that prost maps to Rust types
// of their own.
var wellKnown = map[string]string{
	"google.protobuf.Empty":       "()",
	"google.protobuf.DoubleValue": "f64",
	"google.protobuf.FloatValue":  "f32",
	"google.protobuf.Int64Value":  "i64",
	"google.protobuf.UInt64Value": "u64",
	"google.protobuf.Int32Value":  "i32",
	"google.protobuf.UInt32Value": "u32",
	"google.protobuf.BoolValue":   "bool",
	"google.protobuf.StringValue": "String",
	"google.protobuf.BytesValue":  "Vec<u8>",
}

// typ is the Rust type prost generates for m: a path under the proto module
// by its proto package and the messages it is nested in.
func (t *Target) typ(m *spec.Message) string {
	if w, ok := wellKnown[m.FullName]; ok {
		return w
	}
	pkg := string(m.Desc.ParentFile().Package())
	if pkg == "google.protobuf" {
		return "prost_types::" + m.Go.Name
	}
	parts := strings.Split(m.FullName, ".")
	out := t.Settings.ProtoModule
	for _, s := range strings.Split(pkg, ".") {
		out += "::" + ident(s)
	}
	for _, s := range parts[len(strings.Split(pkg, ".")) : len(parts)-1] {
		out += "::" + ident(s)
	}
	return out + "::" + naming.GoName(parts[len(parts)-1])
}

// arr is ss as a Rust slice of string literals.
func arr(ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = q(s)
	}
	return "&[" + strings.Join(out, ",") + "]"
}

// field is f's Rust field name, empty for no field.
func field(f *spec.Field) string {
	if f == nil {
		return ""
	}
	return ident(f.Name)
}

// hasPresence reports whether prost gives f an Option: kiln's IR says
// "optional" for a field with explicit presence, and a member of a oneof has
// presence too.
func hasPresence(f *spec.Field) bool {
	return f.IR.Cardinality == "optional" || f.IR.Oneof != ""
}

// scalar is the value of f in the request, def when there is no f.
func scalar(f *spec.Field, def string) string {
	if f == nil {
		return def
	}
	v := "req." + field(f)
	if hasPresence(f) {
		v += ".unwrap_or_default()"
	}
	return v
}

// borrowed is f in the request as a &str-like borrow.
func borrowed(f *spec.Field) string {
	if f == nil {
		return `""`
	}
	if hasPresence(f) {
		return "req." + field(f) + ".as_deref().unwrap_or_default()"
	}
	return "&req." + field(f)
}
