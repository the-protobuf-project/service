// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

// fields reads the request fields a standard method of kind kind uses. The
// field named name, parent and so on is the one of that name and type.
func (b *builder) fields(s *Service, out *Method, kind Kind, r *Resource, res *Message) (*Method, error) {
	in := out.Proto.Input
	out.Name = strField(in, "name")
	out.Etag = strField(in, "etag")
	out.ValidateOnly = boolField(in, "validate_only")
	out.AllowMissing = boolField(in, "allow_missing")
	out.Force = boolField(in, "force")

	if (kind == List || kind == Create) && r.Parented {
		out.Parent = strField(in, "parent")
		if out.Parent == nil {
			b.warn("%s.%s stays custom: %s is nested (%s) and the request has no parent",
				s.FullName, out.Proto.GoName, r.Message.FullName, r.Pattern)
			return &Method{Proto: out.Proto}, nil
		}
	}
	switch kind {
	case List:
		out.PageSize = int32Field(in, "page_size")
		out.PageToken = strField(in, "page_token")
		out.Filter = strField(in, "filter")
		out.OrderBy = strField(in, "order_by")
		out.ShowDeleted = boolField(in, "show_deleted")
		if f := in.Field("read_mask"); f.IsMessage(fieldMaskName) {
			out.ReadMask = f
		}
	case Create, Update:
		out.Body = bodyField(in, res)
		if out.Body == nil {
			return &Method{Proto: out.Proto}, nil
		}
		if kind == Create {
			out.ID = strField(in, r.Singular+"_id")
		} else if f := in.Field("update_mask"); f.IsMessage(fieldMaskName) {
			out.UpdateMask = f
		}
	}
	out.Kind, out.Resource = kind, r
	return out, nil
}

const fieldMaskName = "google.protobuf.FieldMask"

// bodyField is the field of the request that holds the resource.
func bodyField(in, res *Message) *Field {
	for _, f := range in.Fields {
		if f.IsMessage(res.FullName) {
			return f
		}
	}
	return nil
}

func strField(m *Message, name string) *Field {
	if f := m.Field(name); f.IsString() {
		return f
	}
	return nil
}

func boolField(m *Message, name string) *Field {
	if f := m.Field(name); f.IsBool() {
		return f
	}
	return nil
}

func int32Field(m *Message, name string) *Field {
	if f := m.Field(name); f.IsInt32() {
		return f
	}
	return nil
}
