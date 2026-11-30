#!/usr/bin/env bash
# Regenerate README screenshots into gh-<name>/assets/screenshot.png.
#
# Usage: readme-shots.sh [all|gh-<name>...]
# Captures the installed extension against your real account at 120x32, so
# gists presses f (public) and repos presses fss (public, sorted by stars).
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

command -v oxipng >/dev/null || { echo "readme-shots: oxipng not on PATH" >&2; exit 1; }
command -v magick >/dev/null || { echo "readme-shots: magick not on PATH" >&2; exit 1; }

# Upstream VHS rasterises text with subpixel antialiasing, so its 1x capture
# has coloured fringing on every glyph edge. Capture at 2x and resample down
# ourselves: averaging the subpixel channels turns the fringes into clean
# greyscale antialiasing and keeps the file small. The patched vhs-go SVG path
# (used when installed) renders real glyphs and has no fringing to average.
capture_font=32

# GitHub caps README images at the ~890 px column, so a file is only as crisp
# as it is oversampled relative to that. 2.5x survives the downscale on 1x
# screens and stays sharp on hidpi, which is what most readers have.
target_width=2225

# 60 px is VHS's default margin at its 1x font; keep the frame proportional.
target_pad=$((target_width * 60 / 1348))
target_content=$((target_width - 2 * target_pad))

selected=$("$here/_ext-validate.sh" "${@:-all}")

for ext in $selected; do
  name=${ext#gh-}
  keys=""
  case "$name" in
    gists) keys=f ;;
    repos) keys=fss ;;
  esac
  tmp=$("$here/snap.sh" "$ext" 120x32 --font $capture_font --keys "$keys" | tail -n 1)
  mkdir -p "$ext/assets"
  shot=$ext/assets/screenshot.png
  raw=$tmp/$name-120x32.png

  # The margin colour comes from the capture so this stays theme-agnostic.
  bg=$(magick "$raw" -format '%[pixel:p{2,2}]' info:)
  w=$(magick identify -format '%w' "$raw")
  h=$(magick identify -format '%h' "$raw")
  content=$tmp/content.png
  magick "$raw" \
    -crop "$((w - 120))x$((h - 120))+60+60" +repage \
    -filter Lanczos -resize "${target_content}x" +repage \
    "$content"
  ch=$(magick identify -format '%h' "$content")
  # -dither None is deliberate: the default dither leaves the same speckle in
  # flat areas that a lossy codec would, and a terminal has no gradients to
  # band anyway.
  magick "$content" \
    -background "$bg" -gravity center -extent "${target_width}x$((ch + 2 * target_pad))" \
    -colors 256 -dither None -define png:compression-level=9 \
    "$shot"
  rm -f "$content"
  oxipng -q -o max -Z --strip safe "$shot"
  rm -rf "$tmp" 2>/dev/null || true
  echo "$shot"
done
