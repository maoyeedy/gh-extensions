#!/usr/bin/env bash
# Resolve extension arguments to repository directories.
#
# Usage: _ext-validate.sh [all|gh-<name>...]
# Prints one directory name per line, in argument order, without duplicates.
# "all" expands to every gh-*/main.go directory. An unknown value prints the
# valid set on stderr and exits 2.
set -eu

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"

extensions() {
  local dir
  for dir in gh-*/; do
    [[ -f ${dir}main.go ]] || continue
    printf '%s\n' "${dir%/}"
  done
}

valid_list() {
  local list
  list=$(extensions | paste -sd ',' -)
  printf '%s' "${list//,/, }"
}

selected=""

add() {
  case " $selected " in
    *" $1 "*) ;;
    *) selected="${selected:+$selected }$1" ;;
  esac
}

for arg in "$@"; do
  case "$arg" in
    all)
      while IFS= read -r dir; do
        add "$dir"
      done < <(extensions)
      ;;
    *)
      if [[ $arg != gh-* || $arg == */* || $arg == *[[:space:]]* ]] || [[ ! -f $arg/main.go ]]; then
        echo "error: unknown extension '$arg' (valid: all, $(valid_list))" >&2
        exit 2
      fi
      add "$arg"
      ;;
  esac
done

if [[ -z $selected ]]; then
  echo "error: no extensions found matching gh-*/main.go" >&2
  exit 1
fi

printf '%s\n' $selected
