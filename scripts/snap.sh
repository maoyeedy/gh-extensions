#!/usr/bin/env bash
# Capture the live TUI of one extension with VHS for layout review.
#
# Usage: snap.sh gh-<name> [COLSxROWS...] [--out DIR] [--font N] [--keys K]
# Writes <name>-<cols>x<rows>.txt (last frame is the screen as plain text,
# exact columns) and .png (colour) per size. Default sizes: 160x45 80x24.
# Default --out is a fresh temp dir, printed at the end. Uses the installed
# extension and your real account, so run `just install gh-<name>` first.
# --keys types K after the first load (e.g. f to filter to public rows).
# Needs ttyd, plus resvg when the patched vhs-go is installed; falls back to
# upstream vhs otherwise.
set -eu

# Prefer the patched fork: its SVG path keeps exact colours and text attributes.
svg=0
if command -v vhs-go >/dev/null 2>&1; then
  svg=1
  command -v resvg >/dev/null || { echo "snap: resvg not on PATH (needed for vhs-go)" >&2; exit 1; }
fi

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ext=$("$here/_ext-validate.sh" "$1")
shift
name=${ext#gh-}

sizes=()
out=""
font=14
keys=""
while [ $# -gt 0 ]; do
  case "$1" in
    --out) out=$2; shift 2 ;;
    --font) font=$2; shift 2 ;;
    --keys) keys=$2; shift 2 ;;
    *x*) sizes+=("$1"); shift ;;
    *) echo "snap: unknown argument: $1" >&2; exit 2 ;;
  esac
done
[ ${#sizes[@]} -gt 0 ] || sizes=(160x45 80x24)
# mktemp on every platform; only MSYS/Cygwin converts to a native path so
# Windows tools (magick in readme-shots.sh) can read the printed directory.
# WSL and Linux keep the /tmp path untouched.
[ -n "$out" ] || out=$(mktemp -d)
case $(uname -s) in
  MINGW*|MSYS*|CYGWIN*) out=$(cygpath -m "$out") ;;
esac
mkdir -p "$out"

# Ready marker per extension: text that appears only after the remote load.
# VHS regexes cannot contain a slash, even in a class.
case "$name" in
  gists) ready='[0-9]+-[0-9]+.[0-9]+' ;;
  stars) ready='Repos [(][0-9]+[)]' ;;
  repos) ready='pushed ' ;;
  *) ready='ctrl.q quit' ;;
esac

for size in "${sizes[@]}"; do
  cols=${size%x*}
  rows=${size#*x}
  base="$name-$size"
  # VHS rejects absolute Windows paths in Output/Screenshot, so run in $out.
  svg_line=""
  shot_line="Screenshot $base.png"
  if [ "$svg" -eq 1 ]; then
    svg_line="Output $base.svg"
    shot_line=""
  fi
  cat >"$out/$base.tape" <<EOF
Output $base.txt
$svg_line
Set Shell "bash"
Set FontSize $font
Set Columns $cols
Set Rows $rows
Set CursorBlink false
Wait
Sleep 1s
# Leading spaces: the first keystroke is sometimes dropped on Windows.
Type "   gh $name"
Enter
Wait+Screen@30s /$ready/
$([ -n "$keys" ] && printf 'Type "%s"\nPageUp 5\nSleep 3s\nWait+Screen@30s /%s/\n' "$keys" "$ready")
Sleep 2s
$shot_line
Sleep 1s
EOF
  if [ "$svg" -eq 1 ]; then
    (cd "$out" && vhs-go --svg-static --svg-no-cursor "$base.tape" >/dev/null)
    # resvg renders the single final frame at the capture's natural size.
    resvg_err=$(resvg "$out/$base.svg" "$out/$base.png" 2>&1) || {
      printf '%s\n' "$resvg_err" >&2
      exit 1
    }
    if [ -n "$resvg_err" ]; then
      printf '%s\n' "$resvg_err" | grep -v -E 'The @keyframes rule is not supported|mstmc\.ttf' >&2 || true
    fi
    rm -f "$out/$base.svg"
  else
    (cd "$out" && vhs "$base.tape" >/dev/null)
  fi
  rm -f "$out/$base.tape"
  # VHS can exit before the screenshot is written; fail loudly instead.
  [ -s "$out/$base.png" ] || { echo "snap: no $base.png in $out" >&2; exit 1; }
done

echo "$out"
