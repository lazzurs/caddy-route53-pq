// Command caddy is a stock Caddy build with the Route53 DNS provider and
// CrowdSec bouncer plugins compiled in, plus the extra hybrid ML-KEM curve
// names from curves.go.
package main

import (
	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	// Standard Caddy modules, as in the official build.
	_ "github.com/caddyserver/caddy/v2/modules/standard"

	// DNS provider for ACME DNS-01 challenges via AWS Route53.
	_ "github.com/caddy-dns/route53"

	// CrowdSec bouncer: IP decisions from the CrowdSec Local API, and request
	// inspection by its AppSec (WAF) component. Both do nothing unless
	// configured.
	_ "github.com/hslatman/caddy-crowdsec-bouncer/appsec"
	_ "github.com/hslatman/caddy-crowdsec-bouncer/http"
)

func main() {
	caddycmd.Main()
}
