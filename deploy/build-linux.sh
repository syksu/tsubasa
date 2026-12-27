#!/usr/bin/env bash
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
#
# Build static (CGO-free) tsubasa binaries for Linux amd64 servers.
# Usage: deploy/build-linux.sh
#
# Output: dist/amd64/tsubasa-{client,server,middle,tun}
# Static = no libc dependency, so they run on any glibc/musl x86-64 box.
set -euo pipefail
cd "$(dirname "$0")/.."

cmds=(tsubasa-client tsubasa-server tsubasa-middle tsubasa-tun)
ldflags="-s -w"   # strip symbols/debug for a smaller binary

out="dist/amd64"
mkdir -p "$out"
for cmd in "${cmds[@]}"; do
	echo "building $out/$cmd"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build -trimpath -ldflags "$ldflags" -o "$out/$cmd" "./cmd/$cmd"
done

echo
echo "done:"
find dist -type f -name 'tsubasa-*' -printf '  %p\t%s bytes\n' 2>/dev/null || ls -lR dist
