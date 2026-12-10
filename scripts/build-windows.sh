#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION=$(sed -n 's/^const version = "\(.*\)"$/\1/p' main.go)
if [ -z "$VERSION" ]; then
	echo "could not read const version from main.go" >&2
	exit 1
fi

mkdir -p installer/payloads distro

for arch in amd64 arm64; do
	echo "==> purrfetch.exe ($arch)"
	GOOS=windows GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" \
		-o "installer/payloads/purrfetch-$arch.exe" .
	echo "==> setup.exe ($arch)"
	GOOS=windows GOARCH="$arch" CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -H=windowsgui -X main.installVersion=$VERSION" \
		-o "distro/purrfetch-$VERSION-windows-$arch-setup.exe" ./installer
done

for arch in amd64 arm64; do
	name="purrfetch-$VERSION-windows-$arch"
	out="distro/$name"
	rm -rf "$out"
	mkdir -p "$out"
	cp "installer/payloads/purrfetch-$arch.exe" "$out/purrfetch.exe"
	cp "installer/payloads/purrfetch-$arch.exe" "$out/purr.exe"
	cp README.md LICENSE NOTICE "$out/"
	rm -f "distro/$name.zip"
	(cd distro && zip -qr "$name.zip" "$name")
done

bash ./scripts/sync-docs.sh
echo "built Windows binaries, setups and zips for $VERSION"
