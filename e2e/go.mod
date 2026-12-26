// e2e is a Bazel module of its own (MODULE.bazel) that depends on tpp_service
// as a user's module would; bazel test builds it. Its tests import
// example.com/shop/v1, which exists only as a go_proto_library there, so
// this file keeps the directory out of the root Go module.
module github.com/the-protobuf-project/service/e2e

go 1.27.0
