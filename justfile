# gh-extensions tasks. `just --list` is the menu.
# Recipes are one-liners or [script] blocks; use `all | gh-<name>` for `build`.

[windows]
set shell := ["pwsh", "-NoLogo", "-NoProfile", "-CommandWithArgs"]

goexe := `go env GOEXE`

[private]
default:
    just --list

# format all Go files (gofumpt, goimports, golines)
fmt:
    golangci-lint fmt

# run tests for all packages or a target pattern
test target='./...':
    go test {{ target }}

# run go vet across the workspace
vet:
    go vet ./...

# build one or all extension binaries (all | gh-<name>)
[script]
build ext='all':
    goexe="{{ goexe }}"
    ext="{{ ext }}"
    if [ "$ext" = "all" ]; then
      built=0
      for d in ./gh-*; do
        [ -f "$d/main.go" ] || continue
        name="${d#./}"
        go build -o "./${name}/${name}${goexe}" "./${name}"
        built=$((built + 1))
      done
      if [ "$built" -eq 0 ]; then
        echo "error: no extensions found matching ./gh-*/main.go" >&2
        exit 1
      fi
      exit 0
    fi
    case "$ext" in
      gh-*)
        case "$ext" in
          */*) valid=false ;;
          *) [ -f "./${ext}/main.go" ] && valid=true || valid=false ;;
        esac
        ;;
      *) valid=false ;;
    esac
    if [ "$valid" != "true" ]; then
      valid_list=""
      for d in ./gh-*; do
        [ -f "$d/main.go" ] || continue
        valid_list="${valid_list:+${valid_list}, }${d#./}"
      done
      echo "error: unknown extension '${ext}' (valid: all, ${valid_list:-none})" >&2
      exit 2
    fi
    go build -o "./${ext}/${ext}${goexe}" "./${ext}"

# build and re-register a local extension (gh-<name>)
[script]
install ext:
    ext="{{ ext }}"
    case "$ext" in
      gh-*)
        case "$ext" in
          */*) valid=false ;;
          *) [ -f "./${ext}/main.go" ] && valid=true || valid=false ;;
        esac
        ;;
      *) valid=false ;;
    esac
    if [ "$valid" != "true" ]; then
      valid_list=""
      for d in ./gh-*; do
        [ -f "$d/main.go" ] || continue
        valid_list="${valid_list:+${valid_list}, }${d#./}"
      done
      echo "error: unknown extension '${ext}' (valid: ${valid_list:-none})" >&2
      exit 2
    fi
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
