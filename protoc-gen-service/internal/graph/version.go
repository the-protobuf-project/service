// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package graph

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/factsv1"
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
)

// checkVersions fails when kiln sent the graph or the facts in a format this
// plugin does not read. It reads only the "version" member, which kiln writes
// first, so it does not scan the rest.
func checkVersions(g *plugin.Gen) error {
	c, err := g.Context()
	if err != nil {
		return err
	}
	if v, err := jsonVersion(c.GetIr()); err != nil || v != irv1.Version {
		return fmt.Errorf("kiln sent the graph as %q (%v); this plugin reads %s", v, err, irv1.Version)
	}
	if v, err := jsonVersion(c.GetFacts()); err != nil || v != factsv1.Version {
		return fmt.Errorf("kiln sent the facts as %q (%v); this plugin reads %s", v, err, factsv1.Version)
	}
	return nil
}

// jsonVersion returns the string member "version" of the JSON object data,
// skipping the members before it without decoding them.
func jsonVersion(data []byte) (string, error) {
	d := jsontext.NewDecoder(bytes.NewReader(data))
	if t, err := d.ReadToken(); err != nil || t.Kind() != '{' {
		return "", fmt.Errorf("not a JSON object")
	}
	for d.PeekKind() == '"' {
		name, err := d.ReadToken()
		if err != nil {
			return "", err
		}
		if name.String() != "version" {
			if err := d.SkipValue(); err != nil {
				return "", err
			}
			continue
		}
		v, err := d.ReadToken()
		if err != nil || v.Kind() != '"' {
			return "", fmt.Errorf("version is not a string")
		}
		return v.String(), nil
	}
	return "", fmt.Errorf("no version")
}
