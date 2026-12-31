#!/usr/bin/env bash
# Capture the live TUI of one extension with VHS for layout review.
#
# Usage: snap.sh gh-<name> [COLSxROWS...] [--out DIR] [--font N] [--keys K]
#        [--theme latte|mocha] [--bin PATH]
# Writes <name>-<cols>x<rows>.txt and .png per size. Default sizes: 160x45 80x24.
# Default --out is a fresh temp dir, printed at the end. Without --bin it uses
# the installed extension and your real account, so run `just install gh-<name>`
# first; with --bin it runs that executable (for the demo build).
# --keys types K after the first load. --theme picks the palette and TUI_COLORS.
set -eu

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ext=$("$here/_ext-validate.sh" "$1")
shift
name=${ext#gh-}

sizes=()
out=""
font=14
keys=""
theme=latte
bin=""
while [ $# -gt 0 ]; do
  case "$1" in
    --out) out=$2; shift 2 ;;
    --font) font=$2; shift 2 ;;
    --keys) keys=$2; shift 2 ;;
    --theme) theme=$2; shift 2 ;;
    --bin) bin=$2; shift 2 ;;
    *x*) sizes+=("$1"); shift ;;
    *) echo "snap: unknown argument: $1" >&2; exit 2 ;;
  esac
done
[ ${#sizes[@]} -gt 0 ] || sizes=(160x45 80x24)
case "$theme" in
  latte) vhs_theme='Catppuccin Latte'; colors='#4c4f69,#eff1f5' ;;
  mocha) vhs_theme='Catppuccin Mocha'; colors='#cdd6f4,#1e1e2e' ;;
  *) echo "snap: unknown theme: $theme" >&2; exit 2 ;;
esac

command -v vhs >/dev/null || { echo "snap: vhs not on PATH" >&2; exit 1; }
[ -n "$out" ] || out=$(mktemp -d)
case $(uname -s) in
  MINGW*|MSYS*|CYGWIN*) out=$(cygpath -m "$out") ;;
esac
mkdir -p "$out"

# Ready marker per extension: the search field's placeholder, drawn on the
# first frame after the colour wait. VHS regexes cannot contain a slash.
case "$name" in
  gists) ready='Search gists' ;;
  repos) ready='Search repositories' ;;
  stars) ready='Search lists' ;;
  *) echo "snap: no ready marker for $name" >&2; exit 2 ;;
esac

if [ -n "$bin" ]; then
  case $(uname -s) in
    MINGW*|MSYS*|CYGWIN*) bin=$(cygpath -m "$bin") ;;
  esac
  start="NO_COLOR= TUI_COLORS='$colors' '$bin'"
else
  start="NO_COLOR= TUI_COLORS='$colors' gh $name"
fi

padding=$((font * 3 / 4))

for size in "${sizes[@]}"; do
  cols=${size%x*}
  rows=${size#*x}
  base="$name-$size"
  # VHS rejects absolute Windows paths in Output/Screenshot, so run in $out.
  cat >"$out/$base.tape" <<EOF
Output $base.txt
Set Shell "bash"
Set FontSize $font
Set Columns $cols
Set Rows $rows
Set Theme "$vhs_theme"
Set Padding $padding
Set CursorBlink false
Wait
Sleep 600ms
# Leading spaces: the first keystroke is sometimes dropped on Windows.
Type "   $start"
Enter
Wait+Screen@30s /$ready/
Sleep 2s
$([ -n "$keys" ] && printf 'Type "%s"\nPageUp 5\nSleep 2s\n' "$keys")
Screenshot $base.png
Sleep 1s
EOF
  (cd "$out" && vhs "$base.tape" >/dev/null)
  rm -f "$out/$base.tape"
  [ -s "$out/$base.png" ] || { echo "snap: no $base.png in $out" >&2; exit 1; }
done

echo "$out"
