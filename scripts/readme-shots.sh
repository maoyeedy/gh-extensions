#!/usr/bin/env bash
# Regenerate README screenshots in gh-<name>/assets from the demo build.
#
# Usage: readme-shots.sh [all|gh-<name>...]
# Builds each extension with -tags demo (invented data, a mix of states) into a
# temp dir, captures 130x34 at twice the font size in light and dark with VHS,
# and scales each down by half.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

for tool in magick oxipng; do
  command -v "$tool" >/dev/null || { echo "readme-shots: $tool not on PATH" >&2; exit 1; }
done

selected=$("$here/_ext-validate.sh" "${@:-all}")
tmp=$(mktemp -d)
case $(uname -s) in
  MINGW*|MSYS*|CYGWIN*) tmp=$(cygpath -m "$tmp"); goexe=.exe ;;
  *) goexe= ;;
esac
trap 'rm -rf "$tmp"' EXIT

for ext in $selected; do
  name=${ext#gh-}
  bin="$tmp/gh-$name$goexe"
  CGO_ENABLED=0 go build -tags demo -o "$bin" "./$ext"
  mkdir -p "$ext/assets"
  for theme in latte mocha; do
    dir=$tmp/${name}-$theme
    "$here/snap.sh" "$ext" 130x34 --font 32 --theme "$theme" --bin "$bin" --out "$dir" >/dev/null
    raw=$dir/$name-130x34.png
    if [ "$theme" = latte ]; then
      shot=$ext/assets/screenshot.png
    else
      shot=$ext/assets/screenshot-dark.png
    fi
    magick "$raw" -filter Lanczos -resize 50% +dither -dither None -colors 256 \
      -define png:compression-level=9 "$shot"
    oxipng -q -o max -Z --strip safe "$shot"
    echo "$shot"
  done
done
