// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/spec"
)

// errors renders the error reasons of p: a constant and a constructor of a
// tonic::Status for each, and which are retryable.
func (t *Target) errors(b *strings.Builder, p *spec.Package) {
	if len(p.Errors) == 0 {
		return
	}
	fmt.Fprintf(b, "pub const ERROR_DOMAIN: &str = %s;\n", q(p.Errors[0].Domain))
	var retry []string
	for _, e := range p.Errors {
		for _, r := range e.Reasons {
			code := r.Code
			if code == "Canceled" {
				code = "Cancelled"
			}
			fmt.Fprintf(b, "pub const REASON_%s: &str = %s;\n", r.Name, q(r.Name))
			params := "what: impl Into<String>"
			field, resType, resName := `""`, `""`, `""`
			switch r.Detail {
			case "BadRequest":
				params = "field: &str, " + params
				field = "field"
			case "ResourceInfo", "PreconditionFailure":
				params = "resource_type: &str, name: &str, " + params
				resType = "resource_type"
				resName = "name"
			}
			fmt.Fprintf(b, "pub fn new_%s(%s) -> tonic::Status { servicex::detailed_reason(tonic::Code::%s,ERROR_DOMAIN,%s,what.into(),servicex::ReasonDetail {fix:%s,field:%s,resource_type:%s,name:%s}) }\n", ident(r.GoName), params, code, q(r.Name), q(r.Fix), field, resType, resName)
			if r.Retryable {
				retry = append(retry, q(r.Name))
			}
		}
	}
	fmt.Fprintf(b, "pub fn retryable(reason:&str)->bool { %s.contains(&reason) }\n", "["+strings.Join(retry, ",")+"]")
}
