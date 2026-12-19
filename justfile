# gh-extensions tasks. `just --list` is the menu.
# Recipe bodies live in scripts/, named after their recipe.

set shell := ["bash", "-cu"]

[private]
default:
    just --list

# format all Go files (gofumpt, goimports, golines)
fmt:
    go tool golangci-lint fmt

# run tests for all packages or a target pattern
[positional-arguments]
test target='./...':
    go test "$@"

# run go vet across the workspace
vet:
    go vet ./...

# build one or all extension binaries (all | gh-<name>)
[positional-arguments]
build ext='all':
    scripts/build.sh "$@"

# build and re-register extensions (all | gh-<name>...); no arg lists state
[positional-arguments]
install *args:
    scripts/install.sh "$@"

# vet, then golangci-lint --fix
lint: vet
    go tool golangci-lint run --fix

# verify docs/tui/hierarchy.md statecharts against each extension's tui package
tuimap:
    go -C tools/tuimap test ./...
    go -C tools/tuimap run . -root ../.. check docs/tui/hierarchy.md

# warn/error when UI glyphs are missing from JetBrains Mono (skips if font absent)
[positional-arguments]
font-glyphs *args:
    go -C tools/fontglyphs test ./...
    go -C tools/fontglyphs run . -root ../.. "$@"

# run tests with the race detector (needs gcc on PATH; cgo is enabled for this run only)
[positional-arguments]
race target='./...':
    CGO_ENABLED=1 go test -race "$@"

# capture the live TUI as text + PNG for layout review (gh-<name> [COLSxROWS...] [--out DIR])
[positional-arguments]
snap ext *args:
    scripts/snap.sh "$@"

# regenerate README screenshots into gh-<name>/assets (all | gh-<name>...)
[positional-arguments]
readme-shots *args:
    scripts/readme-shots.sh "$@"

# test + vet + build all extensions, then the TUI hierarchy guard
check: test vet build tuimap

# full verification gate before committing: every check once, all failures in one report
[script("bash", "-u")]
gate:
    status=0
    for step in test build tuimap; do
      printf '==> just %s\n' "$step" >&2
      just "$step" || status=1
    done
    exit "$status"
