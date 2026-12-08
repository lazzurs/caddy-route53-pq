# Security policy

## Supported versions

Only the latest release (`latest` tag) receives fixes. Dependency updates
for Caddy, the Route53 plugin, Go and the base images are applied weekly and
released automatically.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub's
[private vulnerability reporting](https://github.com/lazzurs/caddy-route53-pq/security/advisories/new)
rather than in a public issue.

Vulnerabilities in Caddy itself or in the Route53 plugin should go to those
projects:

- Caddy: https://github.com/caddyserver/caddy/security/policy
- caddy-dns/route53: https://github.com/caddy-dns/route53

This repository only adds the build, the curve name registration in
`curves.go`, and the container packaging.
