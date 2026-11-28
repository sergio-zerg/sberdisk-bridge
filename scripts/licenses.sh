#!/bin/sh
# Collects the licenses of every Go dependency built into the release binaries
# into build/licenses/{tools,rclone} (used by .goreleaser.yaml). MIT, BSD and
# Apache require shipping their notices; for MPL-2.0 and LGPL-3.0 packages
# (rclone's hashicorp and SMB dependencies) go-licenses also copies their
# source. Dependencies differ by OS, so the three release targets are merged.
set -eu
cd "$(dirname "$0")/.."

self=github.com/sergio-zerg/sberdisk-bridge
out="$PWD/build/licenses"
rm -rf "$out"

# go-licenses reads the standard library from GOROOT, which must be the Go the
# binaries are built with: build the tool first, then point it at that GOROOT.
bin="${TMPDIR:-/tmp}/sberdisk-bridge-tools"
GOBIN="$bin" go install github.com/google/go-licenses/v2@v2.0.1
gl="$bin/go-licenses"
export GOROOT="$(go env GOROOT)" CGO_ENABLED=0

collect() { # collect <module dir> <packages> <name> [--ignore <prefix>]...
	dir=$1 pkgs=$2 name=$3
	shift 3
	for os in linux darwin windows; do
		tmp="$out/.tmp-$name-$os"
		(cd "$dir" && GOOS=$os $gl save "$pkgs" --save_path="$tmp" --ignore "$self" "$@" 2>/dev/null) ||
			{ echo "go-licenses failed for $name on $os; rerun without 2>/dev/null to see why" >&2; exit 1; }
		# go-licenses writes read-only files; make them writable first, or the
		# next OS's copy cannot overwrite a license both OSes share.
		chmod -R u+w "$tmp"
		mkdir -p "$out/$name"
		cp -R "$tmp/." "$out/$name/"
		rm -rf "$tmp"
	done
}

collect . ./cmd/... tools

# bazil.org/fuse (rclone mount on Linux) uses the X11-Lucent license, which
# go-licenses does not classify, so its notice is copied by hand.
collect rclone ./cmd/rclone-sberdisk rclone --ignore bazil.org/fuse
fuse="$(cd rclone && go list -m -f '{{.Dir}}' bazil.org/fuse)"
mkdir -p "$out/rclone/bazil.org/fuse"
cp "$fuse/LICENSE" "$out/rclone/bazil.org/fuse/LICENSE"

# One text file with every notice of the CLI and MCP server dependencies, for
# the MCP server's container image (Dockerfile.mcp).
find "$out/tools" -type f \( -iname 'LICENSE*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \) | sort |
	while IFS= read -r f; do
		printf '==> %s <==\n\n' "${f#"$out/tools/"}"
		cat "$f"
		printf '\n\n'
	done >"$out/tools-notices.txt"

echo "licenses: $(find "$out" -type f | wc -l | tr -d ' ') files in $out"
