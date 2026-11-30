// Command toolscan lists the external commands that the repo's shell surface
// (justfile recipe bodies, scripts/*.sh, .githooks/*) invokes, and checks them
// against the declared tool manifest so the manifest cannot drift.
//
// Usage (it is its own module, so run it with go -C):
//
//	go -C tools/toolscan run . -root ../.. list           # command<TAB>first file
//	go -C tools/toolscan run . -root ../.. check MANIFEST # exit 1 on drift
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// builtins are bash builtins and keywords: part of the language, never on PATH.
var builtins = map[string]bool{
	".": true, ":": true, "[": true, "[[": true, "alias": true, "break": true,
	"builtin": true, "cd": true, "command": true, "continue": true,
	"declare": true, "echo": true, "eval": true, "exec": true, "exit": true,
	"export": true, "false": true, "getopts": true, "hash": true, "kill": true,
	"let": true, "local": true, "mapfile": true, "printf": true, "pwd": true,
	"read": true, "readarray": true, "return": true, "set": true, "shift": true,
	"source": true, "test": true, "trap": true, "true": true, "type": true,
	"typeset": true, "umask": true, "unset": true, "wait": true,
}

func main() {
	args, root := os.Args[1:], "."
	if len(args) >= 2 && args[0] == "-root" {
		args, root = args[2:], args[1]
	}
	if err := run(args, root, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "toolscan:", err)
		os.Exit(1)
	}
}

func run(args []string, root string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: toolscan list | check MANIFEST | sync")
	}
	used, err := scanRepo(root)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		for _, name := range sortedKeys(used) {
			fmt.Fprintf(out, "%s\t%s\n", name, used[name])
		}
		return nil
	case "check":
		if len(args) != 2 {
			return fmt.Errorf("usage: toolscan check MANIFEST")
		}
		declared, err := readManifest(filepath.Join(root, args[1]))
		if err != nil {
			return err
		}
		if err := check(used, declared, args[1]); err != nil {
			return err
		}
		return checkMise(root, declared, args[1])
	case "sync":
		if len(args) != 1 {
			return fmt.Errorf("usage: toolscan sync")
		}
		return syncMise(root, out)
	}
	return fmt.Errorf("unknown subcommand %q", args[0])
}

// tool is one manifest line.
type tool struct {
	tier string
	// indirect is set by via:<tool>: another tool runs it, so no script does.
	indirect bool
}

var tiers = map[string]bool{"base": true, "required": true, "optional": true}

// check fails when a used command is undeclared or a declared tool is unused.
func check(used map[string]string, declared map[string]tool, manifest string) error {
	var problems []string
	for _, name := range sortedKeys(used) {
		if _, ok := declared[name]; !ok {
			problems = append(problems,
				fmt.Sprintf("%s (used in %s) is not declared in %s", name, used[name], manifest))
		}
	}
	for name, t := range declared {
		if _, ok := used[name]; !ok && !t.indirect {
			problems = append(problems,
				fmt.Sprintf("%s is declared in %s but nothing invokes it", name, manifest))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("tool manifest drift:\n  %s", strings.Join(problems, "\n  "))
}

// checkMise fails when mise.toml pins a tool the manifest does not declare,
// or pins go or golangci-lint to another version than the repo's own pins
// (go.mod and .golangci-lint-version, which CI reads). No mise.toml is fine.
func checkMise(root string, declared map[string]tool, manifest string) error {
	pins, err := readMiseTools(filepath.Join(root, "mise.toml"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	want := repoPins(root)
	var problems []string
	stale := false
	for _, name := range sortedKeys(pins) {
		if _, ok := declared[name]; !ok {
			problems = append(
				problems,
				fmt.Sprintf("mise.toml pins %s, which %s does not declare", name, manifest),
			)
		}
		if w, ok := want[name]; ok && pins[name] != w {
			stale = true
			problems = append(
				problems,
				fmt.Sprintf("mise.toml pins %s %s, repo pins %s", name, pins[name], w),
			)
		}
	}
	if len(problems) == 0 {
		return nil
	}
	if stale {
		problems = append(problems, "run `just mise-sync` to rewrite the derived pins")
	}
	return fmt.Errorf("mise.toml drift:\n  %s", strings.Join(problems, "\n  "))
}

// repoPins returns the versions the repo itself owns, in go.mod and
// .golangci-lint-version; a missing file leaves its key out.
func repoPins(root string) map[string]string {
	want := map[string]string{}
	if v, err := firstField(filepath.Join(root, "go.mod"), "go"); err == nil {
		want["go"] = v
	}
	if b, err := os.ReadFile(filepath.Join(root, ".golangci-lint-version")); err == nil {
		want["golangci-lint"] = strings.TrimPrefix(strings.TrimSpace(string(b)), "v")
	}
	return want
}

// syncMise rewrites the [tools] pins repoPins owns, so every other byte of
// mise.toml (line endings, order, comments, hand-held pins) stays as it is. A
// pin the file does not carry is left absent: dropping one is a choice, not
// drift.
func syncMise(root string, out io.Writer) error {
	path := filepath.Join(root, "mise.toml")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	want := repoPins(root)
	lines := strings.Split(string(raw), "\n")
	var changed []string
	inTools := false
	for i, line := range lines {
		eol := ""
		if strings.HasSuffix(line, "\r") {
			line, eol = strings.TrimSuffix(line, "\r"), "\r"
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "" || strings.HasPrefix(trimmed, "#"):
		case strings.HasPrefix(trimmed, "["):
			inTools = trimmed == "[tools]"
		case inTools:
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			have := strings.Trim(strings.TrimSpace(val), "\"")
			w, ok := want[strings.Trim(strings.TrimSpace(key), "\"")]
			if !ok || have == w {
				continue
			}
			open := strings.Index(val, "\"")
			end := -1
			if open >= 0 {
				end = strings.Index(val[open+1:], "\"")
			}
			if end < 0 {
				continue // not a plain name = "version" pin
			}
			lines[i] = key + "=" + val[:open+1] + w + val[open+1+end:] + eol
			changed = append(changed, fmt.Sprintf("%s %s -> %s", strings.TrimSpace(key), have, w))
		}
	}
	if len(changed) == 0 {
		fmt.Fprintln(out, "mise.toml: pins already match go.mod and the lint pin")
		return nil
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return err
	}
	for _, c := range changed {
		fmt.Fprintf(out, "mise.toml: %s\n", c)
	}
	return nil
}

// readMiseTools returns the plain "name = \"version\"" entries of [tools].
func readMiseTools(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pins := map[string]string{}
	inTools := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "["):
			inTools = line == "[tools]"
		case inTools:
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				return nil, fmt.Errorf("%s: cannot read %q", path, line)
			}
			pins[strings.Trim(strings.TrimSpace(key), "\"")] = strings.Trim(
				strings.TrimSpace(val),
				"\"",
			)
		}
	}
	return pins, nil
}

// firstField returns the field after key on the first line starting "key ".
func firstField(path, key string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == key {
			return f[1], nil
		}
	}
	return "", fmt.Errorf("%s: no %q line", path, key)
}

// readManifest parses "<name> <tier> [via:<tool>] <purpose>" lines, skipping
// blanks and # comments.
func readManifest(path string) (map[string]tool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tools := make(map[string]tool)
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !tiers[fields[1]] {
			return nil, fmt.Errorf("%s:%d: want \"<name> base|required|optional ...\"", path, n)
		}
		t := tool{tier: fields[1]}
		t.indirect = len(fields) > 2 && strings.HasPrefix(fields[2], "via:")
		tools[fields[0]] = t
	}
	return tools, sc.Err()
}

// scanRepo maps each external command to the first file (sorted) invoking it.
func scanRepo(root string) (map[string]string, error) {
	var files []string
	for _, pattern := range []string{"scripts/*.sh", ".githooks/*"} {
		matches, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return nil, err
		}
		files = append(files, matches...)
	}
	sort.Strings(files)
	used := make(map[string]string)
	add := func(names []string, file string) {
		rel, _ := filepath.Rel(root, file)
		for _, n := range names {
			if _, seen := used[n]; !seen {
				used[n] = filepath.ToSlash(rel)
			}
		}
	}
	justfile := filepath.Join(root, "justfile")
	if src, err := os.ReadFile(justfile); err == nil {
		names, err := commands(recipeBodies(string(src)), "justfile")
		if err != nil {
			return nil, err
		}
		add(names, justfile)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		names, err := commands(string(src), path)
		if err != nil {
			return nil, err
		}
		add(names, path)
	}
	return used, nil
}

// recipeBodies keeps the indented recipe lines of a justfile as one script.
func recipeBodies(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			b.WriteString(strings.TrimSpace(line))
			b.WriteString("\n")
		}
	}
	return b.String()
}

// commands parses src as bash and returns the external command names it
// invokes: the literal first word of every call, plus the names probed with
// "command -v NAME". Builtins, functions defined in src, words with
// expansions, and path invocations (repo scripts) are excluded.
func commands(src, name string) ([]string, error) {
	file, err := syntax.NewParser().Parse(strings.NewReader(src), name)
	if err != nil {
		return nil, err
	}
	funcs := make(map[string]bool)
	syntax.Walk(file, func(n syntax.Node) bool {
		if fn, ok := n.(*syntax.FuncDecl); ok {
			funcs[fn.Name.Value] = true
		}
		return true
	})
	set := make(map[string]bool)
	keep := func(word string) {
		if word == "" || builtins[word] || funcs[word] || strings.ContainsAny(word, "/\\") {
			return
		}
		set[word] = true
	}
	syntax.Walk(file, func(n syntax.Node) bool {
		call, ok := n.(*syntax.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		first := call.Args[0].Lit()
		keep(first)
		if first == "command" && len(call.Args) >= 3 && call.Args[1].Lit() == "-v" {
			keep(call.Args[2].Lit())
		}
		return true
	})
	names := sortedKeys(set)
	return names, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
