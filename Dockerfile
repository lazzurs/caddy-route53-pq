# syntax=docker/dockerfile:1

# Build stage: runs natively on the build host and cross-compiles for
# TARGETPLATFORM, so multi-arch builds need no emulation for Go.
FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine3.24@sha256:331a6c8bb44067c328e5bf9b1dece056b1583432ece8f14fd160166c12fc98ef AS build

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY main.go curves.go ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/caddy .

# Final stage: the official Caddy image, with only the binary swapped.
# This keeps its layout (/etc/caddy/Caddyfile, /config, /data, XDG_* env,
# exposed ports, CMD). The tag must match the caddyserver/caddy/v2 version
# in go.mod; scripts/check-caddy-version.sh enforces that in CI.
FROM caddy:2.11.9-alpine@sha256:003a97808e781aa9f7e75cc2f43d34d461099031faf5e20faefb9f61126836f0

COPY --from=build /out/caddy /usr/bin/caddy

# COPY drops file capabilities; restore the one the official image sets so
# a non-root caddy can still bind to ports below 1024.
RUN setcap cap_net_bind_service=+ep /usr/bin/caddy \
    && /usr/bin/caddy version

LABEL org.opencontainers.image.title="caddy-route53-pq" \
      org.opencontainers.image.description="Caddy with the Route53 DNS provider, the CrowdSec bouncer and hybrid ML-KEM (post-quantum) TLS curve names" \
      org.opencontainers.image.source="https://github.com/lazzurs/caddy-route53-pq" \
      org.opencontainers.image.url="https://github.com/lazzurs/caddy-route53-pq" \
      org.opencontainers.image.documentation="https://github.com/lazzurs/caddy-route53-pq#readme" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.vendor="caddy-route53-pq"
