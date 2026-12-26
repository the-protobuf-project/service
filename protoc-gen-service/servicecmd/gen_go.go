// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import "github.com/the-protobuf-project/service/protoc-gen-service/internal/gogen"

// init registers the generator of lang=go (registry.go).
func init() { registerGenerator("go", generateGo) }

// generateGo renders the Go files of the model of the run (internal/gogen).
func generateGo(r *run) error {
	return gogen.Generate(gogen.Input{
		Gen:     r.gen,
		Write:   r.out.write,
		Names:   r.goNames,
		Model:   r.model,
		Version: resolveVersion(),
		Store:   r.params.store,
		Cache:   r.params.cache,
		App:     r.params.app,

		GoModule:    r.params.goModule,
		CacheModule: r.params.cacheModule,
	})
}
