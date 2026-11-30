#!/usr/bin/env bash
# Verify the local toolchain: every tool in scripts/dev-tools.txt is on PATH,
# and go and golangci-lint match what CI uses.
#
# Usage: tool-check.sh
# golangci-lint must equal the pin in .golangci-lint-version, because another
# version reports another set of issues. Go is authoritative in go.mod; a
# newer local Go is a note, an older one is an error.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

# Presence: every tool declared in scripts/dev-tools.txt. Base and required
# tools are errors; optional ones are reported with the recipe they unlock.
missing=0
while read -r name tier rest; do
  [[ -z $name || $name == \#* ]] && continue
  command -v "$name" >/dev/null 2>&1 && continue
  if [[ $rest == via:* ]]; then
    read -r _ rest <<< "$rest"
  fi
  case "$tier" in
    optional) printf 'note: optional %s not on PATH (%s)\n' "$name" "$rest" >&2 ;;
    *)
      printf 'error: %s %s not on PATH (%s)\n' "$tier" "$name" "$rest" >&2
      if [[ -f mise.toml ]] && grep -q "^$name = " mise.toml; then
        printf '  install: mise install (pinned in mise.toml)\n' >&2
      fi
      missing=1
      ;;
  esac
done < scripts/dev-tools.txt
if ((missing)); then
  exit 1
fi

pin_file=.golangci-lint-version
if [[ ! -f $pin_file ]]; then
  echo "error: $pin_file is missing" >&2
  exit 1
fi
pin=$(tr -d '[:space:]' < "$pin_file")
pin=${pin#v}

if ! command -v golangci-lint >/dev/null 2>&1; then
  printf 'error: golangci-lint not found on PATH; CI uses v%s\n' "$pin" >&2
  exit 1
fi

version_line=$(golangci-lint --version)
have=$(sed -n 's/.*version \([0-9][0-9.]*\) built with.*/\1/p' <<< "$version_line")

if [[ ${have:-} != "$pin" ]]; then
  printf 'error: golangci-lint %s does not match the pinned v%s\n' "${have:-unknown}" "$pin" >&2
  printf '  install: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b "$(go env GOPATH)/bin" v%s\n' "$pin" >&2
  exit 1
fi

version_lt() {
  local -a a b
  local i x y
  IFS=. read -r -a a <<< "$1"
  IFS=. read -r -a b <<< "$2"
  for i in 0 1 2; do
    x=${a[i]:-0}
    y=${b[i]:-0}
    ((10#$x < 10#$y)) && return 0
    ((10#$x > 10#$y)) && return 1
  done
  return 1
}

required=$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' go.mod)
have_go=$(go version | sed -n 's/^go version go\([0-9][0-9.]*\) .*/\1/p')

if [[ -n $required && -n $have_go && $have_go != "$required" ]]; then
  if version_lt "$have_go" "$required"; then
    printf 'error: go %s is older than go.mod requires %s\n' "$have_go" "$required" >&2
    exit 1
  fi
  printf 'note: go %s is newer than go.mod %s; CI builds with the module version\n' \
    "$have_go" "$required" >&2
fi

# No build-Go check: golangci-lint compares the Go family (M.m) it was built
# with against go.mod itself and exits when its own is lower, so linting already
# fails loudly. A patch-level gap cannot change results, because the go directive
# is a language version, and CI downloads the same binary anyway.
