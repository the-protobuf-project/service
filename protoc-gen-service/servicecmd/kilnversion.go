// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// minKiln is the oldest kiln the plugin runs with: the oldest one its output
// is proven with. The baseline and kiln plugin test pass with kiln 0.4.2, 0.4.3
// and 0.4.4 with this abi/go (v0.4.4), so the floor is not the kiln the abi/go
// belongs to. 0.4.2 brought what the plugin needs: gonames refuses as
// protoc-gen-go does (kiln#78), and linked proto directories work in kiln
// plugin test (kiln#76). A kiln that is older, or whose version cannot be
// read, is refused before anything is read from its graph.
var minKiln = [3]int{0, 4, 2}

// checkKiln refuses a kiln older than minKiln. The version is the one in the
// Context: the one kiln sent when it runs the plugin, and the one of the
// kiln the plugin ran itself under protoc and buf (KILN or PATH).
func checkKiln(g *plugin.Gen) error {
	c, err := g.Context()
	if err != nil {
		return err
	}
	return checkKilnVersion(c.GetKilnVersion(), g.Attached())
}

// checkKilnVersion judges version, as kiln reports it (kiln --version).
//
// An empty version is accepted when the Context was attached to the request
// (attached): "kiln plugin test" and plugintest send the Context with no
// version, so that golden files do not change with kiln's, and no real kiln
// does that. When the plugin ran kiln itself, an empty version means a kiln
// that does not say what it is, which cannot be told from an old one, and is
// refused.
//
// Semantic versioning decides the rest: a leading "v" and build metadata
// ("+meta") are ignored; a pre-release of a later version ("0.5.0-dev")
// passes, since it is after 0.4.2; a pre-release of 0.4.2 itself
// ("0.4.2-rc.1") is before it and is refused, and so is a source build of
// kiln ("0.0.0-dev"), which cannot show it has the fix. A version that is not
// numbers joined by dots is refused as unreadable.
func checkKilnVersion(version string, attached bool) error {
	need := fmt.Sprintf("%d.%d.%d", minKiln[0], minKiln[1], minKiln[2])
	if version == "" {
		if attached {
			return nil
		}
		return fmt.Errorf("service: kiln reports no version, and this plugin needs kiln %s or later; install a release of kiln (or set KILN to one)", need)
	}
	core, pre, ok := parseKilnVersion(version)
	if !ok {
		return fmt.Errorf("service: cannot read the version %q of kiln, and this plugin needs kiln %s or later", version, need)
	}
	for i := range core {
		if core[i] != minKiln[i] {
			if core[i] > minKiln[i] {
				return nil
			}
			return tooOld(need, version)
		}
	}
	if pre != "" {
		return tooOld(need, version)
	}
	return nil
}

// tooOld is the refusal of a kiln that is older than minKiln.
func tooOld(need, found string) error {
	return fmt.Errorf("service: this plugin needs kiln %s or later, and found kiln %s; upgrade kiln", need, found)
}

// parseKilnVersion splits "v1.2.3-pre+meta" into its numbers and its
// pre-release ("pre"); ok is false when it is not that.
func parseKilnVersion(s string) (core [3]int, pre string, ok bool) {
	s = strings.TrimPrefix(s, "v")
	s, _, _ = strings.Cut(s, "+")
	s, pre, _ = strings.Cut(s, "-")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return core, "", false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p != strconv.Itoa(n) {
			return core, "", false
		}
		core[i] = n
	}
	return core, pre, true
}
