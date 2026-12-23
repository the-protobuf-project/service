// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package layout

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// The names below are the store engine v1.4.3's, which abi/go/naming has no
// counterpart of. Those that abi/go/naming has are used from it.

// isVersion reports whether seg is an API version such as "v1" or "v1beta1":
// a "v" and a digit.
func isVersion(seg string) bool {
	return len(seg) >= 2 && seg[0] == 'v' && seg[1] >= '0' && seg[1] <= '9'
}

// stripVersion drops a trailing API version from an underscore-joined schema
// name: "bookstore_v1" is "bookstore". A name that is only a version is kept.
func stripVersion(schema string) string {
	parts := strings.Split(schema, "_")
	if len(parts) < 2 || !isVersion(parts[len(parts)-1]) {
		return schema
	}
	return strings.Join(parts[:len(parts)-1], "_")
}

// schemaDomain is the last underscore segment of a schema name, with any
// trailing versions dropped: "acme_calendar_v1" is "calendar".
func schemaDomain(schema string) string {
	parts := strings.Split(schema, "_")
	for len(parts) > 1 && isVersion(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	return parts[len(parts)-1]
}

// maxIdentifier is the longest name Postgres keeps whole.
const maxIdentifier = 63

// fit returns s when it fits in maxIdentifier bytes, else its first bytes and
// a hash of the whole, so that two long names with one beginning stay apart.
func fit(s string) string {
	if len(s) <= maxIdentifier {
		return s
	}
	sum := sha1.Sum([]byte(s))
	tag := "_" + hex.EncodeToString(sum[:])[:8]
	return s[:maxIdentifier-len(tag)] + tag
}

// schemaTable is the schema and the table name a google.api.resource type
// gives: "bookstore.v1/Book" is "bookstore_v1" and "books". nameOverride
// replaces the table name when the type has a schema part.
func schemaTable(resourceType, nameOverride string) (schema, table string) {
	parts := strings.SplitN(resourceType, "/", 2)
	if len(parts) != 2 {
		return "public", naming.SnakePlural(resourceType)
	}
	schema = strings.ReplaceAll(strings.ToLower(parts[0]), ".", "_")
	table = naming.SnakePlural(parts[1])
	if nameOverride != "" {
		table = nameOverride
	}
	return schema, table
}

// simpleName is the last element of a full name.
func simpleName(full string) string {
	return full[strings.LastIndexByte(full, '.')+1:]
}

// scopedName is the name of the message full of the package pkg with the
// names of the messages enclosing it before it: "Outer.Inner" is "OuterInner".
func scopedName(full, pkg string) string {
	rest := full
	if pkg != "" {
		rest = strings.TrimPrefix(full, pkg+".")
	}
	return strings.ReplaceAll(rest, ".", "")
}

// squash lowercases an identifier and drops its underscores, so that
// "promo_code" and "promocode" are one word.
func squash(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "_", "")
}

// wellKnown are the messages with a column of their own, and freeform those
// kept as one JSON column: no table is built from a field of them
// (the store engine's types.Relationalizable).
var wellKnown = map[string]bool{
	"google.protobuf.Timestamp": true, "google.protobuf.Duration": true,
	"google.protobuf.DoubleValue": true, "google.protobuf.FloatValue": true,
	"google.protobuf.Int32Value": true, "google.protobuf.UInt32Value": true,
	"google.protobuf.Int64Value": true, "google.protobuf.UInt64Value": true,
	"google.protobuf.BoolValue": true, "google.protobuf.StringValue": true,
	"google.protobuf.BytesValue": true, "google.protobuf.FieldMask": true,
	"google.type.Date": true, "google.type.TimeOfDay": true, "google.type.DateTime": true,
	"google.type.Decimal": true, "google.type.LatLng": true, "google.type.Interval": true,
	"google.protobuf.Struct": true, "google.protobuf.Value": true,
	"google.protobuf.ListValue": true, "google.protobuf.Any": true, "google.protobuf.Empty": true,
}
