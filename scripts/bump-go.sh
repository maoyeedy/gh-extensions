#!/usr/bin/env bash
# Bump the go directive in every module to the toolchain running this script.
#
# Usage: bump-go.sh
# CI reads the root go.mod, so the workflows follow the bump automatically;
# tools/ modules are separate modules and carry their own directive.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

version=$(go env GOVERSION)
version=${version#go}
if [[ -z $version ]]; then
  echo "bump-go: go env GOVERSION is empty" >&2
  exit 1
fi

go mod edit -go="$version"
for module in tools/toolscan tools/tuimap; do
  go -C "$module" mod edit -go="$version"
done

printf 'go directive bumped to %s\n' "$version"
