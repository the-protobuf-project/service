package main

import (
	"path/filepath"
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

func collect(f protoreflect.FileDescriptor, add func(string)) {
	p := string(f.Package())
	add(p)
	for _, s := range strings.Split(p, ".") {
		add(s)
	}
	path := f.Path()
	add(path)
	add(filepath.Base(path))
	add(strings.TrimSuffix(filepath.Base(path), ".proto"))
	msgs := f.Messages()
	for i := 0; i < msgs.Len(); i++ {
		message(msgs.Get(i), add)
	}
	enums := f.Enums()
	for i := 0; i < enums.Len(); i++ {
		enum(enums.Get(i), add)
	}
	svcs := f.Services()
	for i := 0; i < svcs.Len(); i++ {
		s := svcs.Get(i)
		add(string(s.Name()))
		ms := s.Methods()
		for j := 0; j < ms.Len(); j++ {
			add(string(ms.Get(j).Name()))
		}
	}
}

func enum(e protoreflect.EnumDescriptor, add func(string)) {
	add(string(e.Name()))
	vs := e.Values()
	for i := 0; i < vs.Len(); i++ {
		add(string(vs.Get(i).Name()))
	}
}

func message(m protoreflect.MessageDescriptor, add func(string)) {
	add(string(m.Name()))
	fs := m.Fields()
	for i := 0; i < fs.Len(); i++ {
		add(string(fs.Get(i).Name()))
	}
	oneofs := m.Oneofs()
	for i := 0; i < oneofs.Len(); i++ {
		add(string(oneofs.Get(i).Name()))
	}
	// The compiled options hold the extension as an unknown or dynamic
	// message: round-trip them through the generated type to read it.
	if raw, err := proto.Marshal(m.Options()); err == nil {
		opts := &descriptorpb.MessageOptions{}
		if proto.Unmarshal(raw, opts) == nil {
			if r, ok := proto.GetExtension(opts, annotations.E_Resource).(*annotations.ResourceDescriptor); ok && r != nil {
				resource(r, add)
			}
		}
	}
	nm := m.Messages()
	for i := 0; i < nm.Len(); i++ {
		message(nm.Get(i), add)
	}
	ne := m.Enums()
	for i := 0; i < ne.Len(); i++ {
		enum(ne.Get(i), add)
	}
}

func resource(r *annotations.ResourceDescriptor, add func(string)) {
	add(r.GetType())
	for _, s := range strings.SplitN(r.GetType(), "/", 2) {
		add(s)
	}
	add(r.GetSingular())
	add(r.GetPlural())
	for _, pat := range r.GetPattern() {
		add(pat)
		for _, seg := range strings.Split(pat, "/") {
			add(strings.Trim(seg, "{}"))
		}
	}
}
