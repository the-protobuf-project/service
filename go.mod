// protoc-gen-service: the service.v1 vocabulary and the generator that emits
// the AIP standard-method service layer over protoc-gen-store's generated
// repositories.
//
// The dependency set is a statement of what this plugin is allowed to know:
//
//	kiln/abi/go  the ABI of protoc-gen-service/ (a kiln plugin): the plugin
//	           entry point, kiln's graph and facts, naming and the header.
//
// The database and schema names this plugin derives for a resource are the
// ones protoc-gen-store derived when it wrote that resource's repository; the
// plugin computes them itself (protoc-gen-service/internal/layout), so the
// store is not a dependency, and neither is the engine it is built on.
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
	github.com/the-protobuf-project/kiln/abi/go v0.4.4
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)
