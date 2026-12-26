// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

// The kind of a field is read from kiln's graph, per field, as it resolved
// it: the type, and the cardinality. Never from the syntax or the edition of
// the file.

// Singular reports whether f holds one value: not a list and not a map.
// Both "singular" and "optional" are one value.
func (f *Field) Singular() bool {
	return f != nil && (f.IR.Cardinality == "singular" || f.IR.Cardinality == "optional")
}

// Repeated reports whether f is a list. A map is not.
func (f *Field) Repeated() bool { return f != nil && f.IR.Cardinality == "repeated" }

// IsString reports whether f is a string that is not a list or a map.
func (f *Field) IsString() bool { return f.Singular() && f.IR.Type == "string" }

// IsBool reports whether f is a bool that is not a list or a map.
func (f *Field) IsBool() bool { return f.Singular() && f.IR.Type == "bool" }

// IsInt32 reports whether f is an int32 that is not a list or a map.
func (f *Field) IsInt32() bool { return f.Singular() && f.IR.Type == "int32" }

// IsEnum reports whether f is an enum that is not a list or a map.
func (f *Field) IsEnum() bool { return f.Singular() && f.IR.Type == "enum" }

// IsMessage reports whether f is a message of the full name full that is not
// a list or a map.
func (f *Field) IsMessage(full string) bool {
	return f.Singular() && f.IR.Type == "message" && f.IR.TypeName == full
}

// TypeName is the full name of the message or enum f holds, "" for a scalar.
func (f *Field) TypeName() string {
	if f == nil {
		return ""
	}
	return f.IR.TypeName
}
