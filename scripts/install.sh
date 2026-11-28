#!/usr/bin/env bash
# Build and re-register local extensions with gh.
#
# Usage: install.sh [all|gh-<name>...]
# Without arguments, prints each extension and whether gh has it installed,
# distinguishing a working-tree install from a remote release install.
# Every selected extension is built before any registration is removed, so a
# build failure leaves existing installs untouched.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

# Tab-separated "<short name>\t<remote repo>" rows; the remote field is empty
# for a working-tree install.
installed_entries() {
  gh extension list | awk -F '\t' '/^gh / { sub(/^gh /, "", $1); print $1 "\t" $2 }'
}

# Prints the remote repo for an installed extension and succeeds, prints
# nothing and succeeds for a working-tree install, and fails when not installed.
installed_remote() {
  local entries=$1 short=$2 name source
  while IFS=$'\t' read -r name source; do
    if [[ $name == "$short" ]]; then
      printf '%s' "$source"
      return 0
    fi
  done <<< "$entries"
  return 1
}

show_state() {
  local dir name short source entries status
  entries=$(installed_entries)
  for dir in gh-*/; do
    [[ -f ${dir}main.go ]] || continue
    name="${dir%/}"
    short="${name#gh-}"
    if source=$(installed_remote "$entries" "$short"); then
      if [[ -n $source ]]; then
        status="remote install: $source"
      else
        status="installed (local)"
      fi
    else
      status="not installed"
    fi
    printf '%-12s %s\n' "$name" "$status"
  done
}

if (( $# == 0 )); then
  show_state
  exit 0
fi

selected=$("$here/_ext-validate.sh" "$@")
"$here/build.sh" $selected

entries=$(installed_entries)
for ext in $selected; do
  short="${ext#gh-}"
  if source=$(installed_remote "$entries" "$short") && [[ -n $source ]]; then
    printf 'warning: gh %s is installed from %s; replacing it with the working tree\n' \
      "$short" "$source" >&2
  fi
  gh extension remove "$short" >/dev/null 2>&1 || true
  (cd "$ext" && gh extension install .)
done
