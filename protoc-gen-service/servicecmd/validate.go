// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package servicecmd

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/service/protoc-gen-service/internal/config"
)

// errCacheWithoutStore refuses cache=true without store=true, in either
// language.
var errCacheWithoutStore = fmt.Errorf("service: cache=true requires store=true: the generated cache wiring " +
	"wraps protoc-gen-store's repositories, which only store=true servers persist through; a handler-model " +
	"server (the default) reads through whatever its handlers call, so cache there, or add store=true")

// validate refuses the parameters that no graph is needed to refuse, with the
// texts and in the order of the old plugin: the config is read first
// ("service: read config PATH: ..."), then the cache check, then the Rust
// checks for lang=rust, then the language itself, then the Go checks. An
// empty value of a defaulted parameter takes its default first.
func (p *params) validate() error {
	cfg, err := config.Load(p.config)
	if err != nil {
		return err
	}
	p.cfg = cfg
	if p.cache && !p.store {
		return errCacheWithoutStore
	}
	switch p.lang {
	case "rust":
		return p.validateRust()
	case "go":
		return p.validateGo()
	}
	return fmt.Errorf("service: unsupported lang %q (use go or rust)", p.lang)
}

func (p *params) validateRust() error {
	for _, d := range []struct{ v, def *string }{
		{&p.rustProtoModule, ptr("crate::pb")}, {&p.rustServiceModule, ptr("crate::service")},
		{&p.rustServicexModule, ptr("grpc::servicex")}, {&p.rustRepositoryModule, ptr("crate::repository")},
		{&p.rustDatabase, ptr("postgres")},
	} {
		if *d.v == "" {
			*d.v = *d.def
		}
	}
	switch p.rustDatabase {
	case "postgres", "mysql", "sqlite", "d1":
	default:
		if p.store {
			return fmt.Errorf("service: rust_database=%s: want postgres, mysql, sqlite or d1", p.rustDatabase)
		}
	}
	for _, v := range []string{p.rustProtoModule, p.rustServiceModule, p.rustServicexModule, p.rustRepositoryModule} {
		if !validModule(v) {
			return fmt.Errorf("service: invalid Rust module path %q", v)
		}
	}
	return nil
}

func (p *params) validateGo() error {
	if p.app != "" && !p.store {
		return fmt.Errorf("service: app=%s needs store=true for Go: the Go application shell opens the database and "+
			"builds every server over protoc-gen-store's repositories; add store=true, or build the handler-model "+
			"servers (New<S>Server over <S>Handlers) into a process of your own", p.app)
	}
	if p.cache && p.cacheModule == "" {
		return fmt.Errorf("service: cache=true needs the cache_module opt: the Go import path of protoc-gen-cache's " +
			"output (e.g. cache_module=github.com/me/gen/cache), whose list caches the generated wiring builds")
	}
	if p.goModule == "" {
		return fmt.Errorf("service: the go_module opt is required: the Go import path of this plugin's out " +
			"directory (e.g. go_module=github.com/me/gen/service), which the generated servers import servicex by")
	}
	if p.store && p.repositoryModule == "" {
		return fmt.Errorf("service: the repository_module opt is required: the Go import path of " +
			"protoc-gen-store's repository output (its go_module opt, e.g. repository_module=github.com/me/gen/repository); " +
			"store=true servers persist through the repositories under it")
	}
	if p.packageSuffix == "" {
		p.packageSuffix = "svc"
	}
	return nil
}

func ptr(s string) *string { return &s }

// validModule reports whether s is a Rust module path: identifiers joined by
// "::".
func validModule(s string) bool {
	for _, part := range strings.Split(s, "::") {
		if part == "" {
			return false
		}
		for i, c := range part {
			if !moduleRune(i, c) {
				return false
			}
		}
	}
	return true
}

// moduleRune reports whether c may be the i-th character of an identifier:
// a letter or "_", and from the second character a digit too.
func moduleRune(i int, c rune) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9'
}
