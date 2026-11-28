# gh-extensions tasks. `just --list` is the menu.
# Recipes are one-liners or [script] blocks; use `all | gh-gists | gh-star-lists` for `build`.

[windows]
set shell := ["pwsh", "-NoLogo", "-NoProfile", "-CommandWithArgs"]

goexe := `go env GOEXE`

[private]
default:
    just --list

# format imports over every Go file
fmt:
    go tool goimports -w .

# run tests for all packages or a target pattern
test target='./...':
    go test {{ target }}

# run go vet across the workspace
vet:
    go vet ./...

# build one or all extension binaries (all | gh-gists | gh-star-lists)
[script]
build ext='all':
    goexe="{{ goexe }}"
    case "{{ ext }}" in
      all)
        go build -o "./gh-gists/gh-gists${goexe}" ./gh-gists
        go build -o "./gh-star-lists/gh-star-lists${goexe}" ./gh-star-lists
        ;;
      gh-gists|gh-star-lists)
        go build -o "./{{ ext }}/{{ ext }}${goexe}" "./{{ ext }}"
        ;;
      *)
        echo "error: unknown extension '{{ ext }}' (valid: all, gh-gists, gh-star-lists)" >&2
        exit 2
        ;;
    esac

# build and re-register a local extension (gh-gists | gh-star-lists)
[script]
install ext:
    ext="{{ ext }}"
    case "$ext" in
      gh-gists|gh-star-lists) ;;
      *)
        echo "error: unknown extension '$ext' (valid: gh-gists, gh-star-lists)" >&2
        exit 2
        ;;
    esac
    just build "$ext"
    short="${ext#gh-}"
    gh extension remove "$short" 2>/dev/null || true
    cd "$ext"
    gh extension install .

# vet, then golangci-lint --fix
lint:
    go vet ./...
    golangci-lint run --fix

# point git at .githooks (once per clone)
hooks:
    git config core.hooksPath .githooks

# run .githooks/pre-commit over every tracked file
hooks-check:
    bash .githooks/pre-commit --all-files

# test + vet + build all extensions
check: test vet build
