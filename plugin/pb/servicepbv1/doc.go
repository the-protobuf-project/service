// Package servicepbv1 is the service.v1 option vocabulary at its GitHub import
// path. It forwards to the Buf SDK package, which owns the registration.
package servicepbv1

//go:generate go run ../../../internal/aliasgen -pkg servicepbv1 -out aliases.go buf.build/gen/go/the-protobuf-project/service/protocolbuffers/go/service/v1
