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

# verify local go and golangci-lint match the pinned CI versions
tool-check:
    scripts/tool-check.sh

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

# test + vet + build all extensions
check: test vet build
