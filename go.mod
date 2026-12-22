// protoc-gen-service: the service.v1 vocabulary and the generator that emits
// the AIP standard-method service layer over protoc-gen-store's generated
// repositories.
//
// The dependency set is a statement of what this plugin is allowed to know:
//
//	protokit   the neutral IR engine, pinned, so the database and schema names
//	           this plugin derives for a resource are the ones protoc-gen-store
//	           derived when it wrote that resource's repository.
//	store      plugin/entity, the shared layout reader, imported rather than
//	           reimplemented for the same reason; and, in tests only, the store
//	           generator itself, to prove agreement and compile the two outputs
//	           together.
//
//	kiln/abi/go  the ABI of protoc-gen-service/ (the kiln port): the plugin
//	           entry point, kiln's graph and facts, naming and the header.
//
// plugin/pb/servicepbv1 is the one Go home of service.v1, so the Buf SDK
// package of service.v1 is not a dependency: a binary that links both panics
// at init (store#87).
//
// Notably absent: runtime-go. This plugin emits code that imports
// runtime-go/grpc (the registration helpers); it does not link against it.
module github.com/the-protobuf-project/service

go 1.27.0

require (
	buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go v1.36.12-20260825204119-511051f7f437.2
	github.com/the-protobuf-project/kiln/abi/go v0.4.1
	github.com/the-protobuf-project/protokit v1.4.3
	github.com/the-protobuf-project/store v1.10.1
	google.golang.org/genproto/googleapis/api v0.0.0-20261110000943-09e21b237f2c
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/agnivade/levenshtein v1.2.2 // indirect
	github.com/bufbuild/protocompile v0.14.1 // indirect
	github.com/the-protobuf-project/store/plugin/entity v0.1.0 // indirect
	github.com/the-protobuf-project/telemetry/telemetry-go v1.4.0 // indirect
	github.com/vektah/gqlparser/v2 v2.5.64 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261110000943-09e21b237f2c // indirect
	google.golang.org/grpc v1.85.0 // indirect
)
