// Package servicepbv1 is the Go package of the service.v1 protos in
// ../../../protobuf/service/v1: the option vocabulary (annotations.proto and
// service.proto). Every *.pb.go file here is protoc-gen-go output; this file
// and link_test.go are the only ones written by hand.
//
// It is the one Go home of service.v1. Do not use the Buf SDK package
// buf.build/gen/go/the-protobuf-project/service/protocolbuffers/go/service/v1:
// it registers the same files and extensions, so a binary that links both
// panics at init (store#87). link_test.go fails if any binary of this module
// links both. Code generated with buf managed mode reaches this package
// through a go_package override.
//
// Regenerate with "go generate ./plugin/pb/..." with protoc on PATH.
// protoc-gen-go is built from the google.golang.org/protobuf version in
// go.mod, into ../../../bin (git-ignored). The header of each file names the
// protoc that wrote it, so a different protoc version shows as a diff of that
// one line.
package servicepbv1

//go:generate go build -o ../../../bin/protoc-gen-go google.golang.org/protobuf/cmd/protoc-gen-go
//go:generate protoc -I ../../../protobuf --plugin=protoc-gen-go=../../../bin/protoc-gen-go --go_out=. --go_opt=module=github.com/the-protobuf-project/service/plugin/pb/servicepbv1 service/v1/annotations.proto service/v1/service.proto
