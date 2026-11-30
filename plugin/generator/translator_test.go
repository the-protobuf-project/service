// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/golden"

	"github.com/the-protobuf-project/service/plugin/generator"
)

// TestServersTranslatePackageReasons checks that a server whose package
// declares error reasons renders them with their declared codes by default:
// its constructor's translator registers the package's Kinds() and declares
// its Reasons(), so a hook returning a sentinel gets its code without the
// caller passing servicex.WithTranslator. Both models are checked.
func TestServersTranslatePackageReasons(t *testing.T) {
	dir := filepath.Join("testdata", "cases", "booking")
	for _, store := range []bool{true, false} {
		settings := caseSettings(dir)
		settings.Store = store
		files := generate(t, dir, settings)
		withErrors := map[string]bool{}
		for name := range files {
			if strings.HasSuffix(name, "/errors.svc.go") {
				withErrors[filepath.Dir(name)] = true
			}
		}
		if len(withErrors) == 0 {
			t.Fatal("the booking case generated no errors.svc.go; the check would pass vacuously")
		}
		for name, content := range files {
			if !strings.Contains(content, "servicex.Apply(servicex.Options{Translator:") {
				continue
			}
			has := strings.Contains(content, "Kinds()...).Declare(Reasons()...)")
			if want := withErrors[filepath.Dir(name)]; has != want {
				t.Errorf("store=%v: %s: translator registers the package's reasons: %v, want %v", store, name, has, want)
			}
		}
	}
}

// generate runs the plugin over a case's protos with settings and returns
// the generated files by name.
func generate(t *testing.T, dir string, settings generator.Settings) map[string]string {
	t.Helper()
	p, err := protogen.Options{}.New(golden.BuildRequest(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := protokit.RunPlugin(p, protokit.Options{Target: generator.TargetName}, generator.Plugin(settings, nil, testVersions)); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range p.Response().GetFile() {
		out[f.GetName()] = f.GetContent()
	}
	return out
}
