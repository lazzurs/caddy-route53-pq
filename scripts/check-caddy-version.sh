#!/bin/sh
# Fails unless the Caddy module version in go.mod matches the tag of the
# official caddy base image in the Dockerfile. Dependabot updates the two
# through different ecosystems; this stops them silently drifting apart.
set -eu

cd "$(dirname "$0")/.."

mod=$(awk '$1 == "github.com/caddyserver/caddy/v2" { print $2; exit }' go.mod)
mod=${mod#v}

img=$(sed -n 's/^FROM caddy:\([0-9][0-9.]*\)-alpine.*/\1/p' Dockerfile)

if [ -z "$mod" ] || [ -z "$img" ]; then
	echo "could not read versions: go.mod=${mod:-?} Dockerfile=${img:-?}" >&2
	exit 1
fi

if [ "$mod" != "$img" ]; then
	echo "Caddy version mismatch: go.mod has v$mod, Dockerfile base image is caddy:$img-alpine" >&2
	echo "Bump both together (the Dependabot 'caddy' group normally does)." >&2
	exit 1
fi

echo "Caddy version $mod matches (go.mod and base image)"
