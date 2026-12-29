# caddy-route53-pq

A [Caddy](https://caddyserver.com/) container image with:

- the [Route53 DNS provider](https://github.com/caddy-dns/route53), for ACME
  DNS-01 challenges (wildcard certificates, hosts not reachable from the
  internet),
- the [CrowdSec bouncer](https://github.com/hslatman/caddy-crowdsec-bouncer),
  to block IPs that CrowdSec has banned and to inspect requests with its
  AppSec (WAF) component, and
- two extra hybrid post-quantum key exchange names for the `curves` option:
  `secp384r1mlkem1024` and `secp256r1mlkem768`.

```
ghcr.io/lazzurs/caddy-route53-pq:latest
```

It is otherwise the official `caddy:<version>-alpine` image with only
`/usr/bin/caddy` replaced, so the layout is the same: Caddyfile at
`/etc/caddy/Caddyfile`, state in `/data` and `/config`, same ports and
command. Images are built for `linux/amd64` and `linux/arm64`.

## Why

Go 1.26's `crypto/tls` implements three hybrid ML-KEM key exchanges:
`X25519MLKEM768`, `SecP256r1MLKEM768` and `SecP384r1MLKEM1024`. Caddy
currently only accepts a name for the first one in its `curves` option, so
you cannot restrict a site to, or allow, the NIST-curve hybrids.
[caddyserver/caddy#8497](https://github.com/caddyserver/caddy/pull/8497)
adds them upstream. Until a Caddy release includes it, this build registers
the names itself (see [`curves.go`](curves.go)); it does not patch Caddy's
source.

## Tags

| Tag | Meaning |
| --- | --- |
| `latest` | Newest release |
| `vX.Y.Z`, `X.Y.Z` | A specific release of this image |
| `X.Y` | Newest patch release of a minor version |
| `caddy-<version>` | Newest release built on that Caddy version, e.g. `caddy-2.11.9` |

Releases are cut automatically from conventional commits on `main`.
Dependency updates (Caddy, the plugins, base images) ship as patch
releases.

## Example Caddyfile

```caddyfile
example.com {
	tls {
		dns route53
		protocols tls1.3
		curves secp384r1mlkem1024 x25519mlkem768 secp384r1
		key_type p384
	}
	reverse_proxy app:8080
}
```

- `protocols tls1.3`: the hybrid groups are TLS 1.3 only.
- `curves`: the key exchanges the server accepts. Go chooses among them with
  its own preference order (post-quantum hybrids first, then groups the
  client already sent a key share for), so the order in the Caddyfile does
  not set a preference. Leaving a classical group such as `secp384r1` in
  the list keeps clients without ML-KEM working.
- `key_type p384`: an ECDSA P-384 certificate key.

The `tls` subdirective also accepts `secp256r1mlkem768`.

## AWS credentials

Do not put access keys in the Caddyfile. With no keys given, `dns route53`
uses the AWS SDK default credential chain, so any of these work:

- environment variables: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` (and
  `AWS_SESSION_TOKEN` for temporary credentials), for example from an env
  file or your orchestrator's secret store;
- a shared credentials file mounted read-only, pointed to by
  `AWS_SHARED_CREDENTIALS_FILE` (optionally `AWS_PROFILE` or
  `dns route53 { profile name }`);
- an instance profile, ECS task role, or IRSA / EKS Pod Identity when
  running on AWS.

```sh
docker run -d --name caddy \
  -p 80:80 -p 443:443 -p 443:443/udp \
  -v ./Caddyfile:/etc/caddy/Caddyfile:ro \
  -v ./aws-credentials:/run/secrets/aws-credentials:ro \
  -e AWS_SHARED_CREDENTIALS_FILE=/run/secrets/aws-credentials \
  -v caddy_data:/data -v caddy_config:/config \
  ghcr.io/lazzurs/caddy-route53-pq:latest
```

Setting `hosted_zone_id` in the `dns route53` block skips the zone lookup.
See the [plugin's README](https://github.com/caddy-dns/route53) for all
options.

### Least-privilege IAM policy

Replace `Z0123456789EXAMPLE` with your hosted zone ID. Record changes are
limited to `TXT` records named `_acme-challenge.*`, which is all DNS-01 needs.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "FindZoneAndWaitForChanges",
      "Effect": "Allow",
      "Action": [
        "route53:ListHostedZones",
        "route53:ListHostedZonesByName",
        "route53:GetChange"
      ],
      "Resource": "*"
    },
    {
      "Sid": "ReadRecords",
      "Effect": "Allow",
      "Action": "route53:ListResourceRecordSets",
      "Resource": "arn:aws:route53:::hostedzone/Z0123456789EXAMPLE"
    },
    {
      "Sid": "ChangeAcmeChallengeTxtOnly",
      "Effect": "Allow",
      "Action": "route53:ChangeResourceRecordSets",
      "Resource": "arn:aws:route53:::hostedzone/Z0123456789EXAMPLE",
      "Condition": {
        "ForAllValues:StringLike": {
          "route53:ChangeResourceRecordSetsNormalizedRecordNames": ["_acme-challenge.*"]
        },
        "ForAllValues:StringEquals": {
          "route53:ChangeResourceRecordSetsRecordTypes": ["TXT"]
        }
      }
    }
  ]
}
```

## CrowdSec

The bouncer does nothing until you configure it. It needs a running
[CrowdSec](https://docs.crowdsec.net/) with a bouncer key
(`cscli bouncers add caddy`), and its AppSec component if you use `appsec`.

```caddyfile
{
	order crowdsec first
	order appsec after crowdsec

	crowdsec {
		api_url http://crowdsec:8080
		api_key {$CROWDSEC_API_KEY:unset}
		appsec_url http://crowdsec:7422
		appsec_max_body_bytes 1048576
		appsec_fail_open
	}
}

example.com {
	crowdsec
	appsec
	reverse_proxy app:8080
}
```

- The `order` lines are required: Caddy has no default position for plugin
  directives.
- `:unset` lets Caddy start when the variable is missing. The plugin refuses
  an empty key. With a wrong key Caddy serves traffic without IP blocking.
- `appsec_fail_open` lets requests through when AppSec is unreachable. The
  default is to block them.
- AppSec rejects JSON bodies with more than about 1000 values, and a few
  AppSec blocks get the client IP banned. Leave `appsec` off sites that take
  large uploads or bulk JSON.
- Add your own networks to a CrowdSec allowlist (`cscli allowlists`), or a
  misbehaving local client can get itself banned.
- Only the HTTP handlers are included, not the layer 4 matcher.

## Verifying

With OpenSSL 3.5 or later, offer only the hybrid you want to test:

```sh
openssl s_client -connect example.com:443 -tls1_3 -groups SecP384r1MLKEM1024 </dev/null 2>/dev/null \
  | grep -i 'negotiated'
```

It should report `SecP384r1MLKEM1024`. With `-groups X25519` the handshake
should fail if X25519 is not in your `curves` list.

### Client support

Browsers (Chrome, Firefox, Safari, Edge) offer `X25519MLKEM768`, so keep it
in the list if browsers should get a post-quantum key exchange.
`SecP384r1MLKEM1024` is currently offered by, for example, Go 1.26 clients
and OpenSSL 3.5 when configured to. A client that supports none of the
listed groups fails the handshake, so keep a classical fallback unless you
mean to exclude such clients.

## Building locally

```sh
go test ./...
docker build -t caddy-route53-pq .
```

CI also runs an end-to-end handshake test (`e2e/`) against the built
image: offering only `SecP384r1MLKEM1024` or only `X25519MLKEM768` must
negotiate that group, while X25519-only and TLS 1.2 clients must be
rejected.

## When Caddy ships the new names

Once a Caddy release includes
[caddyserver/caddy#8497](https://github.com/caddyserver/caddy/pull/8497),
`curves.go` becomes a no-op (it only adds names that are missing). Delete
`curves.go` and `curves_test.go` at that point; the image then is just
Caddy plus the plugins.

## Verifying the image

Releases carry SLSA build provenance and an SBOM, and the image is signed
with cosign (keyless, GitHub OIDC):

```sh
gh attestation verify oci://ghcr.io/lazzurs/caddy-route53-pq:latest --owner lazzurs

cosign verify ghcr.io/lazzurs/caddy-route53-pq:latest \
  --certificate-identity-regexp '^https://github.com/lazzurs/caddy-route53-pq/.github/workflows/release.yml@refs/heads/main$' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## License

Apache-2.0. Caddy and the Route53 and CrowdSec plugins are Apache-2.0
licensed by their respective authors.
