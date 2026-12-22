package e2e_test

import (
	"testing"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
	"google.golang.org/protobuf/proto"

	shopv1 "example.com/shop/v1"
)

// TestOption reads (service.v1.method) back from a proto of this module.
func TestOption(t *testing.T) {
	m := shopv1.File_shop_v1_shop_proto.Services().ByName("ShopService").Methods().ByName("GetItem").Options()
	if !proto.HasExtension(m, servicepbv1.E_Method) {
		t.Fatal("GetItem has no (service.v1.method)")
	}
	got := proto.GetExtension(m, servicepbv1.E_Method).(*servicepbv1.MethodOptions)
	if !got.GetCustom() {
		t.Fatalf("GetItem's (service.v1.method) = %v, want custom: true", got)
	}
}
