#!/usr/bin/env bash
# Regenerate README screenshots into gh-<name>/assets/screenshot.png.
#
# Usage: readme-shots.sh [all|gh-<name>...]
# Captures the installed extension against your real account at 120x32, so
# check each image for private repo or secret gist names before committing.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

selected=$("$here/_ext-validate.sh" "${@:-all}")

for ext in $selected; do
  name=${ext#gh-}
  tmp=$("$here/snap.sh" "$ext" 120x32 --font 16 | tail -n 1)
  mkdir -p "$ext/assets"
  mv "$tmp/$name-120x32.png" "$ext/assets/screenshot.png"
  rm -rf "$tmp"
  echo "$ext/assets/screenshot.png"
done
