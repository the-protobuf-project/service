// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package rustgen

import (
	"fmt"
	"strings"

	"github.com/the-protobuf-project/kiln/abi/go/naming"
)

// envPrefix is the prefix of the environment variables of the application
// name: NAME_.
func envPrefix(name string) string {
	return strings.ToUpper(strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(name)) + "_"
}

// appRelease is NAME.release.toml, the defaults compiled into the binary.
func appRelease(name string) string {
	return fmt.Sprintf(`# Production configuration for %[1]s: production-safe, non-secret topology,
# compiled into the binary. Secrets stay blank here and come from %[2]s
# environment variables at deploy time.

[app]
name = %[1]q
version = "v0.1.0"
description = %[3]q

[server]
# development, debug, staging or production.
environment = "production"
enable_http = true
enable_health = true
enable_mcp = true
experimental_http3 = false
# How long a stop waits for in-flight requests; 0 = the runtime's default.
shutdown_timeout_seconds = 20

[server.grpc]
host = "0.0.0.0"
port = 50051

[server.http]
host = "0.0.0.0"
port = 8080

[server.mcp]
host = "0.0.0.0"
port = 8081
# stdio, streamable-http or sse.
transport = "streamable-http"
path = "/mcp"
stateless = true

[server.cors]
enabled = false
allowed_origins = []
max_age_seconds = 600

[server.tls]
cert_file = ""
key_file = ""
`, name, envPrefix(name), naming.GoName(name))
}

// appDev is NAME.dev.toml, the development profile.
func appDev(name string) string {
	return fmt.Sprintf(`# Local development profile for %[1]s, over the release defaults: from
# %[1]s.dev.toml in the working directory when present, or embedded with
# %[2]sPROFILE=dev. Keys set here win; the rest fall through.

[server]
environment = "debug"
`, name, envPrefix(name))
}
