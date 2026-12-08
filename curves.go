package main

// Extra hybrid post-quantum key exchange names for the `curves` option
// of the tls directive / TLS connection policies.
//
// Caddy only maps x25519mlkem768 today, although Go's crypto/tls (from
// Go 1.26) also implements SecP256r1MLKEM768 and SecP384r1MLKEM1024.
// Upstream PR https://github.com/caddyserver/caddy/pull/8497 adds the
// names below to caddytls.SupportedCurves. Until a Caddy release
// includes it, this file adds them from the main package: Go runs this
// init before caddycmd.Main loads any config, and both the Caddyfile
// adapter and TLS connection policy provisioning look curve names up in
// that map.
//
// Names that are already present are left alone, so this is a no-op once
// Caddy ships the PR. Delete this file (and curves_test.go) once the
// Caddy version in go.mod includes caddyserver/caddy#8497.

import (
	"crypto/tls"

	"github.com/caddyserver/caddy/v2/modules/caddytls"
)

// extraCurves are the curve names this build adds when Caddy lacks them.
var extraCurves = map[string]tls.CurveID{
	"secp256r1mlkem768":  tls.SecP256r1MLKEM768,
	"secp384r1mlkem1024": tls.SecP384r1MLKEM1024,
}

func init() {
	registerExtraCurves(caddytls.SupportedCurves)
}

// registerExtraCurves adds every name from extraCurves that supported does
// not already contain, and never overwrites an existing entry.
func registerExtraCurves(supported map[string]tls.CurveID) {
	for name, id := range extraCurves {
		if _, ok := supported[name]; !ok {
			supported[name] = id
		}
	}
}
