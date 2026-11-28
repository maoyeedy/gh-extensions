#!/usr/bin/env bash
# Build and re-register local extensions with gh.
#
# Usage: install.sh [all|gh-<name>...]
# Without arguments, prints each extension and whether gh has it installed.
# Every selected extension is built before any registration is removed, so a
# build failure leaves existing installs untouched.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

installed_names() {
  gh extension list | sed -n 's/^gh[[:space:]]\{1,\}\([^[:space:]]*\).*/\1/p'
}

show_state() {
  local dir name short line status names
  names=$(installed_names)
  for dir in gh-*/; do
    [[ -f ${dir}main.go ]] || continue
    name="${dir%/}"
    short="${name#gh-}"
    status="not installed"
    while IFS= read -r line; do
      if [[ $line == "$short" ]]; then
        status="installed"
      fi
    done <<< "$names"
    printf '%-12s %s\n' "$name" "$status"
  done
}

if (( $# == 0 )); then
  show_state
  exit 0
fi

selected=$("$here/_ext-validate.sh" "$@")
"$here/build.sh" $selected

for ext in $selected; do
  gh extension remove "${ext#gh-}" >/dev/null 2>&1 || true
  (cd "$ext" && gh extension install .)
done
