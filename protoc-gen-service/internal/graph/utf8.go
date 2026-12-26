// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import "github.com/the-protobuf-project/kiln/abi/go/irv1"

// Unverified reports whether parsers do not check the strings of field f to be
// UTF-8, so that generated code must not assume it: every string of proto2,
// and in an edition the ones under features.utf8_validation = NONE, set on the
// field or on its file. The answer is kiln's, resolved per element in the IR
// (irv1.Field.Unverified, kiln#70); it is never derived from the syntax or the
// edition of the file, or from the features option.
//
// For a map, kiln gives one answer for the field, not one for the keys and
// one for the values: it is true when the keys or the values are strings and
// are not checked, so a map<string, int32> and a map<int32, string> of such a
// file are both true. A field that is not a string, a map of strings or a
// repeated string is always false, as is a nil field.
func Unverified(f *irv1.Field) bool {
	return f != nil && f.Unverified
}
