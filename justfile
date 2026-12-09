# gh-extensions tasks. `just --list` is the menu.
# Recipe bodies live in scripts/, named after their recipe.

set shell := ["bash", "-cu"]

[private]
default:
    just --list

# format all Go files (gofumpt, goimports, golines)
fmt:
    golangci-lint fmt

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
lint: tool-check vet
    golangci-lint run --fix

# verify declared dev tools are on PATH and go/golangci-lint match CI pins
tool-check:
    scripts/tool-check.sh

# check scripts/dev-tools.txt against every command the justfile, scripts and hooks run
tools:
    go -C tools/toolscan test ./...
    go -C tools/toolscan run . -root ../.. check scripts/dev-tools.txt

# verify docs/tui/hierarchy.md statecharts against each extension's tui package
tuimap:
    go -C tools/tuimap test ./...
    go -C tools/tuimap run . -root ../.. check docs/tui/hierarchy.md

# warn/error when UI glyphs are missing from JetBrains Mono (skips if font absent)
font-glyphs:
    scripts/font-glyphs.sh

# rewrite the derived mise.toml pins (go, golangci-lint) from go.mod and the lint pin
mise-sync:
    go -C tools/toolscan run . -root ../.. sync

# bump the go directive in every module to the local toolchain version
bump-go:
    scripts/bump-go.sh
    just mise-sync

# run tests with the race detector (needs gcc on PATH; cgo is enabled for this run only)
[positional-arguments]
race target='./...':
    CGO_ENABLED=1 go test -race "$@"

# point git at .githooks (once per clone)
hooks:
    git config core.hooksPath .githooks

# run .githooks/pre-commit over every tracked file
hooks-check:
    bash .githooks/pre-commit --all-files

# capture the live TUI as text + PNG for layout review (gh-<name> [COLSxROWS...] [--out DIR])
[positional-arguments]
snap ext *args:
    scripts/snap.sh "$@"

# regenerate README screenshots into gh-<name>/assets (all | gh-<name>...)
[positional-arguments]
readme-shots *args:
    scripts/readme-shots.sh "$@"

# test + vet + build all extensions, then the dev-tool manifest and TUI hierarchy guards
check: test vet build tools tuimap

# full verification gate before committing: every check once, all failures in one report
[script("bash", "-u")]
gate:
    status=0
    for step in hooks-check test build tools tuimap; do
      printf '==> just %s\n' "$step" >&2
      just "$step" || status=1
    done
    exit "$status"
