#!/usr/bin/env bash
# Regenerate README screenshots into gh-<name>/assets/screenshot.png.
#
# Usage: readme-shots.sh [all|gh-<name>...]
# Captures the installed extension against your real account at 120x32, so
# gists and repos press f once to show public rows only.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

# Lossless recompress keeps images under the pre-commit 500 kB limit.
command -v oxipng >/dev/null || { echo "readme-shots: oxipng not on PATH" >&2; exit 1; }

selected=$("$here/_ext-validate.sh" "${@:-all}")

for ext in $selected; do
  name=${ext#gh-}
  keys=""
  case "$name" in gists | repos) keys=f ;; esac
  tmp=$("$here/snap.sh" "$ext" 120x32 --font 16 --keys "$keys" | tail -n 1)
  mkdir -p "$ext/assets"
  mv "$tmp/$name-120x32.png" "$ext/assets/screenshot.png"
  rm -rf "$tmp"
  oxipng -q -o 4 --strip safe "$ext/assets/screenshot.png"
  echo "$ext/assets/screenshot.png"
done
