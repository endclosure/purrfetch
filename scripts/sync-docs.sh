#!/usr/bin/env bash
# Keep docs/*.html on the version in main.go: the header pill, sidebar,
# chips, release links and the download sizes of the assets in distro/.
set -euo pipefail
cd "$(dirname "$0")/.."

version=$(sed -n 's/^const version = "\(.*\)"$/\1/p' main.go | head -n1)
if [ -z "$version" ]; then
	echo "sync-docs: could not read const version from main.go" >&2
	exit 1
fi

# The version the pages currently show, taken from the header pill.
old=$(sed -n 's/.*class="version-pill">\([0-9][0-9.]*\)<.*/\1/p' docs/index.html | head -n1)

if [ -n "$old" ] && [ "$old" != "$version" ]; then
	# Every occurrence is the bare number, including "v1.6.1" in URLs and
	# "purrfetch-1.6.1-linux-amd64.tar.gz" in download names.
	OLD="$old" NEW="$version" perl -pi -e 's/\Q$ENV{OLD}\E/$ENV{NEW}/g' docs/*.html
	echo "sync-docs: docs $old -> $version"
else
	echo "sync-docs: docs already on $version"
fi

file_size() {
	if stat -c%s "$1" >/dev/null 2>&1; then
		stat -c%s "$1"
	else
		stat -f%z "$1"
	fi
}

# Refresh the "tar.gz · 1.7 MB" style labels from the built artifacts, so the
# download cards match the release they point at.
update_size() {
	asset=$1
	label=$2
	if [ ! -f "distro/$asset" ]; then
		return 0
	fi
	mb=$(awk -v b="$(file_size "distro/$asset")" 'BEGIN { printf "%.1f", b / 1048576 }')
	ASSET="$asset" TEXT="$label · $mb MB" perl -0pi -e '
		my $asset = quotemeta $ENV{ASSET};
		s{(href="[^"]*/$asset">\s*<span><strong>[^<]*</strong><small>)[^<]*(</small>)}{$1 . $ENV{TEXT} . $2}ge;
	' docs/*.html
	echo "sync-docs: $asset -> $mb MB"
}

update_size "purrfetch-$version-linux-amd64.tar.gz" "tar.gz"
update_size "purrfetch-$version-linux-arm64.tar.gz" "tar.gz"
update_size "purrfetch-$version-windows-amd64-setup.exe" "setup.exe"
update_size "purrfetch-$version-windows-arm64-setup.exe" "setup.exe"

# Release links that still point at another tag were missed by the rewrite.
stale=$(grep -ohE "releases/download/v[0-9]+\.[0-9]+\.[0-9]+" docs/*.html |
	sed 's|.*/v||' | grep -vxF "$version" | sort -u | tr '\n' ' ' || true)
if [ -n "${stale// /}" ]; then
	echo "sync-docs: note, other version-like strings in the pages (check by hand): $stale" >&2
fi
