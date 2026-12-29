# Security policy

## Supported versions

Only the latest release (`latest` tag) receives fixes. Dependency updates
for Caddy, the Route53 and CrowdSec plugins, Go and the base images are applied weekly and
released automatically.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub's
[private vulnerability reporting](https://github.com/lazzurs/caddy-route53-pq/security/advisories/new)
rather than in a public issue.

Vulnerabilities in Caddy itself or in the plugins should go to those
projects:

- Caddy: https://github.com/caddyserver/caddy/security/policy
- caddy-dns/route53: https://github.com/caddy-dns/route53
- CrowdSec bouncer: https://github.com/hslatman/caddy-crowdsec-bouncer

This repository only adds the build, the curve name registration in
`curves.go`, and the container packaging.
