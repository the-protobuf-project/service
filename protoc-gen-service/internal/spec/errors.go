// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/naming"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
	"github.com/the-protobuf-project/service/protoc-gen-service/internal/opts"
)

// rpcCodes maps google.rpc.Code names to grpc-go's codes constants.
var rpcCodes = map[string]string{
	"CANCELLED": "Canceled", "UNKNOWN": "Unknown", "INVALID_ARGUMENT": "InvalidArgument",
	"DEADLINE_EXCEEDED": "DeadlineExceeded", "NOT_FOUND": "NotFound", "ALREADY_EXISTS": "AlreadyExists",
	"PERMISSION_DENIED": "PermissionDenied", "RESOURCE_EXHAUSTED": "ResourceExhausted",
	"FAILED_PRECONDITION": "FailedPrecondition", "ABORTED": "Aborted", "OUT_OF_RANGE": "OutOfRange",
	"UNIMPLEMENTED": "Unimplemented", "INTERNAL": "Internal", "UNAVAILABLE": "Unavailable",
	"DATA_LOSS": "DataLoss", "UNAUTHENTICATED": "Unauthenticated",
}

var details = map[servicepbv1.ErrorReasonOptions_DetailKind]string{
	servicepbv1.ErrorReasonOptions_DETAIL_KIND_BAD_REQUEST:          "BadRequest",
	servicepbv1.ErrorReasonOptions_DETAIL_KIND_RESOURCE_INFO:        "ResourceInfo",
	servicepbv1.ErrorReasonOptions_DETAIL_KIND_PRECONDITION_FAILURE: "PreconditionFailure",
}

// errorEnum reads the error reasons of the enum ie, when it declares a domain.
func (b *builder) errorEnum(f *irv1.File, ie *irv1.Enum, pkgFor packageOf) error {
	do, err := opts.ErrorDomain(ie.Node)
	if err != nil || do == nil {
		return err
	}
	e, err := b.enum(ie.Name)
	if err != nil {
		return err
	}
	if do.GetDomain() == "" {
		return fmt.Errorf("service: %s: (service.v1.error_domain) needs a domain, the ErrorInfo domain its reasons are returned in (AIP-193), e.g. \"example.com\"", e.FullName)
	}
	ee := &ErrorEnum{Enum: e, Domain: do.GetDomain()}
	for _, v := range e.Values {
		if v.Number == 0 {
			continue
		}
		ro, err := opts.ErrorReason(v.IR.Node)
		if err != nil {
			return err
		}
		if ro == nil {
			return fmt.Errorf("service: %s: every reason of an error_domain enum needs (service.v1.error_reason) with at least a code", v.FullName)
		}
		code, ok := rpcCodes[ro.GetCode()]
		if !ok {
			return fmt.Errorf("service: %s: code %q is not a google.rpc.Code name (OK is not an error); use one such as \"FAILED_PRECONDITION\"", v.FullName, ro.GetCode())
		}
		name := valueSuffix(e, v)
		ee.Reasons = append(ee.Reasons, &ErrorReason{
			Name: name, GoName: naming.GoName(strings.ToLower(name)), Code: code, CodeName: ro.GetCode(),
			Description: ro.GetDescription(), Fix: ro.GetFix(), Detail: details[ro.GetDetail()],
			Retryable: ro.GetRetryable(), Sentinel: ro.GetSentinel(),
		})
	}
	pkg, err := pkgFor(f)
	if err != nil {
		return err
	}
	if len(pkg.Errors) > 0 && pkg.Errors[0].Domain != ee.Domain {
		return fmt.Errorf("service: %s: package %s declares error reasons in two domains (%s and %s); one package's NewTranslator speaks one domain, so move one enum to another package or give both the same domain",
			e.FullName, f.Package, pkg.Errors[0].Domain, ee.Domain)
	}
	pkg.Errors = append(pkg.Errors, ee)
	return nil
}
