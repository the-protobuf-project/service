package e2e_test

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
)

// want is what a run of the plugin ends with, in ONE place.
//
// protoc-gen-service has no generator yet: a valid run reads the graph from
// kiln and ends with exit status 1 and this text, for lang=go. When the
// generators exist, tighten this test to what a user gets: run the same
// command through service_compile (protoc-gen-service/bazel:defs.bzl, see
// shop_service in BUILD.bazel) with outs naming the generated files, and
// compare them to golden files with a diff test. Then delete want and the
// error expectation below; do not weaken it to "runs at all" in the meantime.
var want = struct{ stderr string }{
	stderr: "service: the kiln port has no generator for lang=go yet",
}

// path resolves a runfile named by an environment variable of BUILD.bazel.
func path(t *testing.T, rf *runfiles.Runfiles, env string) string {
	t.Helper()
	p, err := rf.Rlocation(os.Getenv(env))
	if err != nil || p == "" {
		t.Fatalf("%s=%q is not in the runfiles: %v", env, os.Getenv(env), err)
	}
	return p
}

// TestPluginRuns runs protoc with protoc-gen-service on shop.proto, which
// the plugin takes through kiln, and checks how it ends.
func TestPluginRuns(t *testing.T) {
	rf, err := runfiles.New()
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	cmd := exec.Command(path(t, rf, "PROTOC"),
		"--descriptor_set_in="+path(t, rf, "DESCRIPTOR_SET"),
		"--plugin=protoc-gen-service="+path(t, rf, "PLUGIN"),
		"--service_out=go_module=example.com/shop/service:"+out,
		"shop/v1/shop.proto")
	// The plugin runs kiln, the one the module pins, with no cache to write.
	cmd.Env = append(os.Environ(), "KILN="+path(t, rf, "KILN"), "KILN_PLUGIN_CACHE=off")
	said, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() == 0 {
		t.Fatalf("protoc = %v, want a non-zero exit; output:\n%s", err, said)
	}
	if !strings.Contains(string(said), want.stderr) {
		t.Fatalf("protoc said:\n%s\nwant it to contain %q", said, want.stderr)
	}
}
