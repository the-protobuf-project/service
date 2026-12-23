// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import "github.com/the-protobuf-project/service/protoc-gen-service/internal/rustgen"

// The Rust generator registers itself for lang=rust (internal/rustgen).
func init() { registerGenerator("rust", generateRust) }

// generateRust writes the Rust files of the model of the run.
func generateRust(r *run) error {
	p := r.params
	return rustgen.Generate(r.gen, r.model, rustgen.Settings{
		ProtoModule:      p.rustProtoModule,
		ServiceModule:    p.rustServiceModule,
		ServicexModule:   p.rustServicexModule,
		App:              p.app,
		Store:            p.store,
		Cache:            p.cache,
		RepositoryModule: p.rustRepositoryModule,
		Database:         p.rustDatabase,
		CDN:              p.rustCDN,
		Write:            r.out.write,
	}, resolveVersion())
}
