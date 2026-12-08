// Command caddy is a stock Caddy build with the Route53 DNS provider
// plugin compiled in, plus the extra hybrid ML-KEM curve names from
// curves.go.
package main

import (
	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	// Standard Caddy modules, as in the official build.
	_ "github.com/caddyserver/caddy/v2/modules/standard"

	// DNS provider for ACME DNS-01 challenges via AWS Route53.
	_ "github.com/caddy-dns/route53"
)

func main() {
	caddycmd.Main()
}
