// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"regexp"
	"runtime/debug"
	"strings"
)

// version is set by -ldflags "-X main.version=..." at release.
var version = ""

// devVersion is what a build that names no release reports and stamps.
const devVersion = "dev"

// resolveVersion returns the build version to stamp into generated files and
// to print for --version. See releaseVersion for the rules.
func resolveVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		bi = nil
	}
	return releaseVersion(version, bi)
}

// releaseVersion decides the version of a build from what the build carries:
// the linker's -X main.version (ldflags) and the build info bi (nil when the
// binary has none). Only two things name a release:
//
//   - ldflags, which goreleaser sets from the tag ("0.9.0"), and
//   - a module version with no VCS settings, which is what `go install
//     MODULE/protoc-gen-service@v0.9.0` builds from the module proxy.
//
// Every other build is "dev": a build made in a VCS checkout (the build info
// has vcs.* settings) is a development build whatever tag sits on HEAD, since
// Go stamps a checkout with the tag, a pseudo-version, or "+dirty", all of
// which would make the generated files, and so the golden tests, differ with
// the commit and the state of the tree. A test binary and a Bazel build have
// no VCS settings and report "(devel)" or nothing, so they are "dev" too. A
// version is spelled with a leading "v" (see canonicalVersion), so a banner
// does not flip between goreleaser's "0.9.0" and `go install`'s "v0.9.0".
func releaseVersion(ldflags string, bi *debug.BuildInfo) string {
	if ldflags != "" {
		return canonicalVersion(ldflags)
	}
	if bi == nil || hasVCS(bi) {
		return devVersion
	}
	v := bi.Main.Version
	if v == "" || v == "(devel)" || pseudoVersion.MatchString(v) || strings.Contains(v, "+dirty") {
		return devVersion
	}
	return canonicalVersion(v)
}

// hasVCS reports whether the toolchain recorded version control information
// in the build, as it does for a build in a checkout (unless -buildvcs=false).
func hasVCS(bi *debug.BuildInfo) bool {
	for _, s := range bi.Settings {
		if strings.HasPrefix(s.Key, "vcs.") {
			return true
		}
	}
	return false
}

// canonicalVersion prefixes a numeric version with "v" ("0.2.1" -> "v0.2.1",
// "0.2.1+dirty" -> "v0.2.1+dirty"), leaving one already prefixed, and a
// non-numeric one ("dev"), as it is.
func canonicalVersion(v string) string {
	if v != "" && v[0] >= '0' && v[0] <= '9' {
		return "v" + v
	}
	return v
}

// pseudoVersion matches the timestamp-and-hash part of a Go pseudo-version.
var pseudoVersion = regexp.MustCompile(`\d{14}-[0-9a-f]{12}`)
