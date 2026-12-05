package servicepbv1_test

// Regression tests for store#87: the option stubs must be registered with
// protobuf-go once, by the Buf-generated package, however a binary imports them.

import (
	"os"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	servicev1 "buf.build/gen/go/the-protobuf-project/service/protocolbuffers/go/service/v1"

	"github.com/the-protobuf-project/service/plugin/pb/servicepbv1"
)

// TestOneRegistration holds the GitHub import path and the Buf SDK path in one
// binary. Before the fix, init panicked with "file ... is already registered"
// before any test could run.
func TestOneRegistration(t *testing.T) {
	if servicepbv1.E_Adapter != servicev1.E_Adapter {
		t.Errorf("servicepbv1.E_Adapter and servicev1.E_Adapter are different extensions")
	}
}

// normalize drops go_package, the one option the BSR rewrites when it
// generates the SDK (to its own buf.build/gen/go path).
func normalize(f *descriptorpb.FileDescriptorProto) *descriptorpb.FileDescriptorProto {
	f = proto.Clone(f).(*descriptorpb.FileDescriptorProto)
	if f.Options != nil {
		f.Options.GoPackage = nil
		if proto.Size(f.Options) == 0 {
			f.Options = nil
		}
	}
	return f
}

// TestPinnedSDKMatchesProtos checks that the Buf SDK version pinned in go.mod
// was generated from the protos in this repository. CI sets STUBS_IMAGE to the
// output of `buf build protobuf --exclude-source-info -o image.binpb`.
func TestPinnedSDKMatchesProtos(t *testing.T) {
	path := os.Getenv("STUBS_IMAGE")
	if path == "" {
		t.Skip("STUBS_IMAGE not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var image descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(raw, &image); err != nil {
		t.Fatal(err)
	}
	want := map[string]*descriptorpb.FileDescriptorProto{}
	for _, f := range image.GetFile() {
		f.ProtoReflect().SetUnknown(nil) // buf's own image metadata
		want[f.GetName()] = f
	}
	prefixes := []string{"service/v1/"}
	seen := 0
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		ours := false
		for _, p := range prefixes {
			ours = ours || strings.HasPrefix(fd.Path(), p)
		}
		if !ours {
			return true
		}
		seen++
		w, ok := want[fd.Path()]
		if !ok {
			t.Errorf("%s is in the pinned SDK but not in protobuf/", fd.Path())
		} else if got := protodesc.ToFileDescriptorProto(fd); !proto.Equal(normalize(got), normalize(w)) {
			t.Errorf("%s differs from protobuf/. Push the protos (buf push), then: go get buf.build/gen/go/the-protobuf-project/service/protocolbuffers/go@<commit> && go generate ./plugin/pb/...", fd.Path())
		}
		delete(want, fd.Path())
		return true
	})
	for name := range want {
		for _, p := range prefixes {
			if strings.HasPrefix(name, p) {
				t.Errorf("%s is in protobuf/ but not in the pinned SDK; push it and update go.mod", name)
			}
		}
	}
	if seen == 0 {
		t.Fatal("no forwarded files are registered")
	}
}
