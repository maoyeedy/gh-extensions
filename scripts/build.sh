#!/usr/bin/env bash
# Build extension binaries into gh-<name>/gh-<name><GOEXE>.
#
# Usage: build.sh [all|gh-<name>...]
# GOEXE comes from `go env`, so the Windows binary keeps its .exe suffix
# without pinning a platform name. CGO_ENABLED=0 matches the release workflow so
# local binaries have the same linkage; it is set here, not globally, because a
# user-level 0 would break cgo projects and `go test -race`.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

selected=$("$here/_ext-validate.sh" "$@")
goexe=$(go env GOEXE)

for ext in $selected; do
  CGO_ENABLED=0 go build -o "./$ext/$ext$goexe" "./$ext"
done
