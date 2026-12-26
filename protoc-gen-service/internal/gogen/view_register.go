// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package gogen

import "github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"

func (g *generator) registerFileView(pkg *spec.Package) (*registerFile, error) {
	im := g.newImports()
	im.use("github.com/the-protobuf-project/runtime-go/grpc", "grpc")
	f := &registerFile{Package: pkg.GoPackage}
	for _, s := range pkg.Services {
		rs := registerService{GoName: s.GoName, Grpc: im.use(s.Grpc.Path, s.Grpc.Name), Standard: s.Standard()}
		if s.Gateway != nil {
			rs.Gateway = im.use(s.Gateway.Path, s.Gateway.Name)
			im.std("context")
		}
		if s.MCP != nil {
			rs.MCP = im.use(s.MCP.Path, s.MCP.Name)
			im.std("context")
		}
		f.Services = append(f.Services, rs)
	}
	lines, err := im.lines(pkg.Dir + "/register.svc.go")
	if err != nil {
		return nil, err
	}
	f.Imports = lines
	return f, nil
}
