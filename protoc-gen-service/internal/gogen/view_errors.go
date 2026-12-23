// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import "github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"

type errorsFile struct {
	Banner  string
	Package string
	Imports []string
	Domain  string
	Reasons []*spec.ErrorReason
	Enums   []string // full names, for the doc comment
	Proto   string
	// Store adds the repositories' reference errors to NewTranslator.
	Store bool
}

func (g *generator) errorsFileView(pkg *spec.Package) (*errorsFile, error) {
	if len(pkg.Errors) == 0 {
		return nil, nil
	}
	im := g.newImports()
	im.use("github.com/the-protobuf-project/runtime-go/grpc/problem", "problem")
	im.use("google.golang.org/grpc/codes", "codes")
	im.use(servicexImport, "servicex")
	if g.Store {
		im.use(repoxImport, "repox") // not checked until SEAM(P4)
	}
	f := &errorsFile{Package: pkg.GoPackage, Domain: pkg.Errors[0].Domain, Proto: pkg.ProtoPackage, Store: g.Store}
	for _, e := range pkg.Errors {
		f.Enums = append(f.Enums, e.Enum.FullName)
		f.Reasons = append(f.Reasons, e.Reasons...)
	}
	for _, r := range f.Reasons {
		if r.Sentinel {
			im.std("errors")
		}
	}
	lines, err := im.lines(pkg.Dir + "/errors.svc.go")
	if err != nil {
		return nil, err
	}
	f.Imports = lines
	return f, nil
}
