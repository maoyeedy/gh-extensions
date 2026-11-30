// Command tuimap checks the TUI statecharts in docs/tui/hierarchy.md against
// the code they describe. Every `## gh-<name>` section must pin its diagram to
// that extension's internal/tui vocabulary: states to pane and modalKind
// constants, search flags, and modal constructors; transition labels to the
// tuikit.NewBinding hints in keys.go. The check fails in both directions, so
// the doc cannot gain a mode or key the code lacks, nor lose one it has.
//
// The statechart grammar is a strict ASCII subset of mermaid stateDiagram-v2
// (docs/tui/hierarchy.md > Statechart conventions), so what passes the check
// also renders on GitHub.
//
// Per-key documentation lives in each extension's README key table, not in the
// statechart, which stays a mode map: every binding hint must have a row there
// and every documented key must be a real binding. A gh-<name> directory with a
// keymap also needs its `## gh-<name>` section, so a new extension cannot skip
// the diagram.
//
// Usage (it is its own module, so run it with go -C):
//
//	go -C tools/tuimap run . -root ../.. check docs/tui/hierarchy.md
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func main() {
	args, root := os.Args[1:], "."
	if len(args) >= 2 && args[0] == "-root" {
		args, root = args[2:], args[1]
	}
	if err := run(args, root); err != nil {
		fmt.Fprintln(os.Stderr, "tuimap:", err)
		os.Exit(1)
	}
}

func run(args []string, root string) error {
	if len(args) != 2 || args[0] != "check" {
		return errors.New("usage: tuimap check DOC")
	}
	rel, sections, err := parseDoc(filepath.Join(root, args[1]), args[1])
	if err != nil {
		return err
	}
	if len(sections) == 0 {
		return fmt.Errorf("%s: no `## gh-<name>` sections", rel)
	}
	var problems []string
	documented := map[string]bool{}
	for _, sec := range sections {
		documented[sec.ext] = true
		state, err := extractState(filepath.Join(root, sec.ext, "internal", "tui"))
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", sec.ext, err))
			continue
		}
		problems = append(problems, checkSection(sec, state)...)
		problems = append(problems, checkReadme(root, sec.ext, state)...)
	}
	exts, err := extensionDirs(root)
	if err != nil {
		return err
	}
	for _, ext := range exts {
		if !documented[ext] {
			problems = append(problems, fmt.Sprintf(
				"%s: extension has no `## %s` section in %s", ext, ext, rel))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return fmt.Errorf("hierarchy doc drift:\n  %s", strings.Join(problems, "\n  "))
}

// extensionDirs lists the gh-<name> directories that carry a tui keymap, so a
// new extension cannot exist without a doc section and a README key table.
func extensionDirs(root string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(root, "gh-*", "internal", "tui", "keys.go"))
	if err != nil {
		return nil, err
	}
	exts := make([]string, 0, len(matches))
	for _, m := range matches {
		exts = append(exts, filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(m)))))
	}
	return exts, nil
}

// section is one `## gh-<name>` slice of the doc: a legend table and a
// statechart describing that extension's modes.
type section struct {
	ext     string
	legend  []legendRow
	diagram *diagram
}

type legendRow struct {
	state   string
	anchors []string
}

// diagram is a parsed statechart: leaf states (Go identifiers), the composite
// wrapper, and labeled edges. [*] and the composite are not leaf states.
type diagram struct {
	composite        string
	compositeInitial int
	leafInitials     []string
	initialEdges     []initialEdge
	edges            []edge
	states           map[string]bool
}

type initialEdge struct {
	dst  string
	line int
}

type edge struct {
	src, dst, label string
	line            int
}

type srcLine struct {
	n    int
	text string
}

// parseDoc splits the doc into gh-<name> sections, each with exactly one
// legend table and one mermaid block. Prose and other headings are ignored.
func parseDoc(path, rel string) (string, []*section, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return rel, nil, err
	}
	var (
		sections   []*section
		cur        *section
		tableLines []srcLine
		fence      []srcLine
		fenceLang  string
		fenceStart int
	)
	finalize := func() error {
		if cur == nil {
			return nil
		}
		if len(tableLines) == 0 {
			return fmt.Errorf("%s: %s: section has no legend table", rel, cur.ext)
		}
		if cur.diagram == nil {
			return fmt.Errorf("%s: %s: section has no mermaid statechart", rel, cur.ext)
		}
		legend, err := parseLegend(tableLines, rel)
		if err != nil {
			return err
		}
		cur.legend = legend
		sections = append(sections, cur)
		cur = nil
		tableLines = nil
		return nil
	}
	for n, text := range strings.Split(string(raw), "\n") {
		line := strings.TrimSpace(text)
		if fenceLang != "" {
			if line == "```" {
				if fenceLang == "mermaid" {
					if cur == nil {
						return rel, nil, fmt.Errorf(
							"%s: line %d: mermaid block outside a gh-<name> section",
							rel,
							fenceStart,
						)
					}
					if cur.diagram != nil {
						return rel, nil, fmt.Errorf(
							"%s: line %d: %s already has a statechart",
							rel,
							fenceStart,
							cur.ext,
						)
					}
					d, err := parseDiagram(fence, rel, fenceStart)
					if err != nil {
						return rel, nil, err
					}
					cur.diagram = d
				}
				fenceLang, fence = "", nil
				continue
			}
			fence = append(fence, srcLine{n: n + 1, text: line})
			continue
		}
		switch {
		case strings.HasPrefix(line, "```"):
			fenceLang = strings.TrimSpace(strings.TrimPrefix(line, "```"))
			fenceStart = n + 1
			if cur != nil && fenceLang != "mermaid" {
				return rel, nil, fmt.Errorf(
					"%s: line %d: only mermaid blocks belong in a gh-<name> section",
					rel,
					fenceStart,
				)
			}
		case strings.HasPrefix(line, "#"):
			if err := finalize(); err != nil {
				return rel, nil, err
			}
			if ext := headingExt(line); ext != "" {
				for _, s := range sections {
					if s.ext == ext {
						return rel, nil, fmt.Errorf(
							"%s: line %d: duplicate section for %s",
							rel,
							n+1,
							ext,
						)
					}
				}
				cur = &section{ext: ext}
			}
		case cur != nil && strings.HasPrefix(line, "|"):
			tableLines = append(tableLines, srcLine{n: n + 1, text: line})
		}
	}
	if fenceLang != "" {
		return rel, nil, fmt.Errorf("%s: line %d: unterminated fenced block", rel, fenceStart)
	}
	if err := finalize(); err != nil {
		return rel, nil, err
	}
	return rel, sections, nil
}

// headingExt returns the extension name of a `## gh-<name>` heading, or "".
func headingExt(line string) string {
	rest, ok := strings.CutPrefix(line, "## gh-")
	if !ok || rest == "" || !isExtTail(rest) {
		return ""
	}
	return "gh-" + rest
}

// isExtTail accepts lowercase kebab-case tails such as gists, repo-settings.
func isExtTail(s string) bool {
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '-':
			if i == 0 || i == len(s)-1 || s[i-1] == '-' {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// parseLegend reads the `State | Go anchor | Meaning` table. The Meaning cell
// is prose for humans; the anchors cell is the machine-checked part.
func parseLegend(lines []srcLine, rel string) ([]legendRow, error) {
	header := tableCells(lines[0].text)
	if len(header) != 3 || header[0] != "State" || header[1] != "Go anchor" ||
		header[2] != "Meaning" {
		return nil, fmt.Errorf(
			"%s: line %d: legend header must be `| State | Go anchor | Meaning |`",
			rel,
			lines[0].n,
		)
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("%s: line %d: legend has no separator row", rel, lines[0].n)
	}
	for _, cell := range tableCells(lines[1].text) {
		if cell != strings.Repeat("-", len(cell)) || cell == "" {
			return nil, fmt.Errorf(
				"%s: line %d: legend row 2 must be the separator",
				rel,
				lines[1].n,
			)
		}
	}
	var rows []legendRow
	for _, line := range lines[2:] {
		cells := tableCells(line.text)
		if len(cells) < 2 {
			return nil, fmt.Errorf(
				"%s: line %d: legend row needs State and Go anchor cells",
				rel,
				line.n,
			)
		}
		if !isIdent(cells[0]) {
			return nil, fmt.Errorf(
				"%s: line %d: legend state %q must be a Go identifier",
				rel,
				line.n,
				cells[0],
			)
		}
		row := legendRow{state: cells[0]}
		for a := range strings.FieldsSeq(strings.ReplaceAll(cells[1], ",", " ")) {
			if !isIdent(a) {
				return nil, fmt.Errorf(
					"%s: line %d: legend anchor %q must be a Go identifier",
					rel,
					line.n,
					a,
				)
			}
			row.anchors = append(row.anchors, a)
		}
		if len(row.anchors) == 0 {
			return nil, fmt.Errorf(
				"%s: line %d: legend state %s has no Go anchor",
				rel,
				line.n,
				row.state,
			)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// parseDiagram enforces the strict statechart subset. Anything outside the
// subset fails the check instead of rendering differently on GitHub.
func parseDiagram(lines []srcLine, rel string, start int) (*diagram, error) {
	var content []srcLine
	for _, line := range lines {
		if line.text == "" || strings.HasPrefix(line.text, "%%") {
			continue
		}
		content = append(content, line)
	}
	if len(content) == 0 || content[0].text != "stateDiagram-v2" {
		return nil, fmt.Errorf(
			"%s: line %d: first line of the block must be stateDiagram-v2",
			rel,
			start,
		)
	}
	d := &diagram{states: map[string]bool{}}
	compositeOpen, seenDirection := false, false
	for _, line := range content[1:] {
		switch {
		case line.text == "direction LR":
			if seenDirection {
				return nil, fmt.Errorf("%s: line %d: direction LR appears twice", rel, line.n)
			}
			seenDirection = true
		case strings.HasPrefix(line.text, "state ") && strings.HasSuffix(line.text, "{"):
			id := strings.TrimSpace(
				strings.TrimSuffix(strings.TrimPrefix(line.text, "state "), "{"),
			)
			if !isIdent(id) {
				return nil, fmt.Errorf(
					"%s: line %d: composite id %q must be an identifier",
					rel,
					line.n,
					id,
				)
			}
			if compositeOpen || d.composite != "" {
				return nil, fmt.Errorf(
					"%s: line %d: at most one composite state per statechart",
					rel,
					line.n,
				)
			}
			d.composite, compositeOpen = id, true
		case line.text == "}":
			if !compositeOpen {
				return nil, fmt.Errorf("%s: line %d: `}` without `state <id> {`", rel, line.n)
			}
			compositeOpen = false
		default:
			if err := d.addEdge(line, rel); err != nil {
				return nil, err
			}
		}
	}
	if compositeOpen {
		return nil, fmt.Errorf("%s: line %d: composite state is not closed", rel, start)
	}
	// Classify initial edges once the composite is known: at most one may
	// target the composite (the document-level start into the app); the one
	// true start targets a leaf state.
	for _, init := range d.initialEdges {
		if d.composite != "" && init.dst == d.composite {
			d.compositeInitial++
			continue
		}
		d.leafInitials = append(d.leafInitials, init.dst)
		d.states[init.dst] = true
	}
	return d, nil
}

// addEdge parses one transition line. Edges carry a `: <label>` whose first
// token is checked against keys.go hints by checkSection; the initial edge
// carries no label.
func (d *diagram) addEdge(line srcLine, rel string) error {
	src, rest, ok := strings.Cut(line.text, " --> ")
	if !ok || src == "" || rest == "" {
		return fmt.Errorf(
			"%s: line %d: unsupported statechart line %q (allowed: direction LR, state <id> {, }, [*] --> <state>, <src> --> <dst> : <label>)",
			rel,
			line.n,
			line.text,
		)
	}
	dst, label, hasLabel := strings.Cut(rest, " : ")
	switch {
	case src == "[*]":
		if hasLabel {
			return fmt.Errorf("%s: line %d: initial transition carries no label", rel, line.n)
		}
		if !isIdent(dst) {
			return fmt.Errorf(
				"%s: line %d: initial state %q must be an identifier",
				rel,
				line.n,
				dst,
			)
		}
		d.initialEdges = append(d.initialEdges, initialEdge{dst: dst, line: line.n})
		return nil
	case dst == "[*]":
		if !hasLabel || label == "" {
			return fmt.Errorf("%s: line %d: transition to [*] needs a `: <label>`", rel, line.n)
		}
		if src != d.composite && !isIdent(src) {
			return fmt.Errorf("%s: line %d: source %q must be an identifier", rel, line.n, src)
		}
		if src != d.composite {
			d.states[src] = true
		}
	default:
		if src == d.composite || dst == d.composite {
			return fmt.Errorf(
				"%s: line %d: the composite may only source the `--> [*]` quit edge",
				rel,
				line.n,
			)
		}
		if !isIdent(src) || !isIdent(dst) {
			return fmt.Errorf("%s: line %d: %s and %s must be identifiers", rel, line.n, src, dst)
		}
		if !hasLabel || label == "" {
			return fmt.Errorf("%s: line %d: transition needs a `: <label>`", rel, line.n)
		}
		d.states[src] = true
		d.states[dst] = true
	}
	d.edges = append(d.edges, edge{src: src, dst: dst, label: label, line: line.n})
	return nil
}

// extState is the mode vocabulary extracted from one extension's tui package.
type extState struct {
	bindings   []binding
	panes      []string
	modalKinds []string
	searches   []string
	ctors      []string
	declared   map[string]bool
}

type binding struct {
	field, hint string
	keys        []string
}

// extractState parses the extension's internal/tui Go sources (tests
// excluded) and collects the identifiers the statechart is pinned to. It
// expects the repo's idioms: an iota const block typed `pane` or `modalKind`,
// a `var keys = keyMap{...}` of tuikit.NewBinding calls, bool fields ending
// in SearchActive on the model, and new*Modal constructors.
func extractState(dir string) (*extState, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", filepath.ToSlash(dir), err)
	}
	st := &extState{declared: map[string]bool{}}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, fmt.Errorf("could not parse %s: %w", name, err)
		}
		if err := collectFile(st, file); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	if len(st.bindings) == 0 {
		return nil, errors.New("no `var keys = keyMap{...}` bindings found")
	}
	return st, nil
}

func collectFile(st *extState, file *ast.File) error {
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			st.declared[decl.Name.Name] = true
			name := decl.Name.Name
			if strings.HasPrefix(name, "new") && strings.HasSuffix(name, "Modal") &&
				len(name) > len("newModal") {
				st.ctors = append(st.ctors, name)
			}
		case *ast.GenDecl:
			if err := collectDecl(st, decl); err != nil {
				return err
			}
		}
	}
	return nil
}

func collectDecl(st *extState, gen *ast.GenDecl) error {
	switch gen.Tok {
	case token.CONST:
		var kind string
		if len(gen.Specs) > 0 {
			if first, ok := gen.Specs[0].(*ast.ValueSpec); ok && first.Type != nil {
				if id, ok := first.Type.(*ast.Ident); ok {
					kind = id.Name
				}
			}
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				st.declared[name.Name] = true
				switch kind {
				case "pane":
					st.panes = append(st.panes, name.Name)
				case "modalKind":
					st.modalKinds = append(st.modalKinds, name.Name)
				}
			}
		}
	case token.VAR:
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Values) == 0 {
				continue
			}
			for _, name := range vs.Names {
				st.declared[name.Name] = true
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok || len(lit.Elts) == 0 {
				continue
			}
			ident, ok := lit.Type.(*ast.Ident)
			if !ok || ident.Name != "keyMap" {
				continue
			}
			for _, elt := range lit.Elts {
				b, err := keyMapBinding(elt)
				if err != nil {
					return err
				}
				st.bindings = append(st.bindings, b)
			}
		}
	case token.TYPE:
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st.declared[ts.Name.Name] = true
			strukt, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range strukt.Fields.List {
				for _, name := range field.Names {
					st.declared[name.Name] = true
					if ts.Name.Name == "model" && strings.HasSuffix(name.Name, "SearchActive") {
						st.searches = append(st.searches, name.Name)
					}
				}
			}
		}
	}
	return nil
}

// keyMapBinding extracts `Field: tuikit.NewBinding(keys, "hint", ...)` from one
// composite-literal element; the hint is what statechart labels must use.
func keyMapBinding(elt ast.Expr) (binding, error) {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok {
		return binding{}, errors.New("keys.go: want `Field: tuikit.NewBinding(...)`")
	}
	key, ok := kv.Key.(*ast.Ident)
	if !ok {
		return binding{}, errors.New("keys.go: binding key must be a field name")
	}
	call, ok := kv.Value.(*ast.CallExpr)
	if !ok {
		return binding{}, fmt.Errorf("keys.go: keys.%s must call tuikit.NewBinding", key.Name)
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "NewBinding" {
		return binding{}, fmt.Errorf("keys.go: keys.%s must call tuikit.NewBinding", key.Name)
	}
	if len(call.Args) < 2 {
		return binding{}, fmt.Errorf(
			"keys.go: keys.%s: tuikit.NewBinding needs a hint argument",
			key.Name,
		)
	}
	lit, ok := call.Args[1].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return binding{}, fmt.Errorf("keys.go: keys.%s: hint must be a string literal", key.Name)
	}
	hint, err := strconv.Unquote(lit.Value)
	if err != nil {
		return binding{}, fmt.Errorf("keys.go: keys.%s: hint: %w", key.Name, err)
	}
	keys, err := bindingKeys(call.Args[0])
	if err != nil {
		return binding{}, fmt.Errorf("keys.go: keys.%s: %w", key.Name, err)
	}
	return binding{field: key.Name, hint: hint, keys: keys}, nil
}

// bindingKeys collects the key names from a binding's first argument, the
// `[]string{...}` of tea key names (aliases included, unlike the hint).
func bindingKeys(expr ast.Expr) ([]string, error) {
	lit, ok := expr.(*ast.CompositeLit)
	if !ok {
		return nil, errors.New("tuikit.NewBinding keys must be a []string literal")
	}
	var keys []string
	for _, elt := range lit.Elts {
		bl, ok := elt.(*ast.BasicLit)
		if !ok || bl.Kind != token.STRING {
			return nil, errors.New("tuikit.NewBinding keys must be string literals")
		}
		k, err := strconv.Unquote(bl.Value)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// checkReadme pins one extension's `## Keybindings` table to keys.go. Per-key
// documentation lives there, so both directions are its contract: a binding
// the user cannot look up, and a documented key that no binding handles.
func checkReadme(root, ext string, st *extState) []string {
	rel := filepath.ToSlash(filepath.Join(ext, "README.md"))
	docKeys, err := readmeKeys(filepath.Join(root, ext, "README.md"))
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", ext, err)}
	}
	documented := map[string]bool{}
	for _, k := range docKeys {
		documented[k] = true
	}
	// The hint is what the ? overlay and the README show the user, so it must
	// be documented; the raw key names are what tea matches, so a documented
	// key may be either form (pgdn is the hint for the pgdown key, ctrl+c is a
	// Quit alias beside the ctrl+q hint).
	known := map[string]bool{}
	for _, b := range st.bindings {
		for _, k := range b.keys {
			known[k] = true
		}
		for _, k := range hintTokens(b.hint) {
			known[k] = true
		}
	}
	var (
		problems []string
		reported = map[string]bool{}
	)
	for _, b := range st.bindings {
		for _, k := range hintTokens(b.hint) {
			if documented[k] || reported[k] {
				continue
			}
			reported[k] = true
			problems = append(problems, fmt.Sprintf(
				"%s: %s: binding keys.%s: key %q has no row in the key table",
				ext, rel, b.field, k))
		}
	}
	for _, k := range docKeys {
		if known[k] || reported[k] {
			continue
		}
		reported[k] = true
		problems = append(problems, fmt.Sprintf(
			"%s: %s: key %q is not handled by any keys.go binding", ext, rel, k))
	}
	return problems
}

// hintTokens splits a binding hint into the keys it names: "up/k" and
// "enter/o" pair an alias with its key, and "/" and "?" stand alone.
func hintTokens(hint string) []string {
	var tokens []string
	for _, k := range strings.Split(hint, "/") {
		if k = strings.TrimSpace(k); k != "" {
			tokens = append(tokens, k)
		}
	}
	if len(tokens) == 0 && hint != "" {
		return []string{hint}
	}
	return tokens
}

// readmeKeys returns every key named in the first column of a README's
// `## Keybindings` table: one entry per backticked token, split on "/" so a
// cell may pair an alias (`ctrl+q` / `ctrl+c`).
func readmeKeys(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var (
		inTable bool
		keys    []string
	)
	for line := range strings.SplitSeq(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			inTable = line == "## Keybindings"
			continue
		}
		if !inTable || !strings.HasPrefix(line, "|") {
			continue
		}
		cells := tableCells(line)
		if len(cells) == 0 {
			continue
		}
		for _, span := range backtickSpans(cells[0]) {
			keys = append(keys, hintTokens(span)...)
		}
	}
	if len(keys) == 0 {
		return nil, errors.New("no `## Keybindings` table row found")
	}
	return keys, nil
}

// backtickSpans returns the `code` spans of a markdown table cell.
func backtickSpans(cell string) []string {
	var spans []string
	for {
		start := strings.IndexByte(cell, '`')
		if start < 0 {
			return spans
		}
		cell = cell[start+1:]
		end := strings.IndexByte(cell, '`')
		if end < 0 {
			return spans
		}
		spans = append(spans, cell[:end])
		cell = cell[end+1:]
	}
}

// modalAnswerKeys are the raw keys modal handlers accept without going
// through keyMap: confirm answers and the repo-details open action.
var modalAnswerKeys = []string{"y", "n", "n/esc", "enter"}

// isSearchState reports whether a state is a search bar (search, listSearch,
// repoSearch): its handler commits on raw enter.
func isSearchState(state string) bool {
	return strings.HasPrefix(state, "search") || strings.HasSuffix(state, "Search")
}

// checkSection pins one statechart to one extension's vocabulary.
func checkSection(sec *section, st *extState) []string {
	var problems []string
	d := sec.diagram
	hints := map[string]string{}
	for _, b := range st.bindings {
		if _, ok := hints[b.hint]; !ok {
			hints[b.hint] = b.field
		}
	}

	legendStates := map[string]bool{}
	anchors := map[string]bool{}
	for _, row := range sec.legend {
		legendStates[row.state] = true
		for _, a := range row.anchors {
			anchors[a] = true
		}
		if !d.states[row.state] {
			problems = append(problems, fmt.Sprintf(
				"%s: legend state %s has no transitions in the statechart", sec.ext, row.state))
		}
	}
	for state := range d.states {
		if !legendStates[state] {
			problems = append(problems, fmt.Sprintf(
				"%s: statechart state %s is not in the legend table", sec.ext, state))
		}
	}
	for _, p := range st.panes {
		if !d.states[p] {
			problems = append(problems, fmt.Sprintf(
				"%s: pane constant %s is not a state in the statechart", sec.ext, p))
		}
	}
	for _, k := range st.modalKinds {
		if strings.HasSuffix(k, "None") {
			continue // zero value: no dialog is open
		}
		if !d.states[k] {
			problems = append(problems, fmt.Sprintf(
				"%s: modalKind %s is not a state in the statechart", sec.ext, k))
		}
	}
	for _, f := range st.searches {
		if state := strings.TrimSuffix(f, "Active"); !d.states[state] {
			problems = append(problems, fmt.Sprintf(
				"%s: model field %s has no %s state in the statechart", sec.ext, f, state))
		}
	}
	for a := range anchors {
		if !st.declared[a] {
			problems = append(problems, fmt.Sprintf(
				"%s: legend anchor %s does not exist in %s/internal/tui", sec.ext, a, sec.ext))
		}
	}
	for _, ctor := range st.ctors {
		if !anchors[ctor] {
			problems = append(problems, fmt.Sprintf(
				"%s: modal constructor %s anchors no legend state", sec.ext, ctor))
		}
	}

	for _, e := range d.edges {
		if e.label == "" {
			continue
		}
		token := strings.Fields(e.label)[0]
		if hints[token] != "" {
			continue
		}
		// Modal answers, detail-modal actions, and the raw search-commit key
		// are handled in their own key handlers, not by keymap bindings; their
		// grammar lives in docs/tui/modals.md and docs/tui/interaction.md.
		switch {
		case strings.HasPrefix(e.src, "modal") && slices.Contains(modalAnswerKeys, token),
			isSearchState(e.src) && token == "enter":
		default:
			problems = append(problems, fmt.Sprintf(
				"%s: transition label %q on line %d is not a keys.go binding hint",
				sec.ext,
				token,
				e.line,
			))
		}
	}

	if len(d.leafInitials) != 1 {
		problems = append(problems, fmt.Sprintf(
			"%s: statechart must have exactly one initial transition, has %d",
			sec.ext,
			len(d.leafInitials),
		))
	}
	if d.compositeInitial > 1 {
		problems = append(problems, fmt.Sprintf(
			"%s: statechart has %d initial transitions into the composite, want at most one",
			sec.ext,
			d.compositeInitial,
		))
	}
	if len(d.leafInitials) == 1 {
		adj := map[string][]string{}
		for _, e := range d.edges {
			if d.states[e.src] && d.states[e.dst] {
				adj[e.src] = append(adj[e.src], e.dst)
			}
		}
		seen := map[string]bool{d.leafInitials[0]: true}
		queue := []string{d.leafInitials[0]}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, next := range adj[cur] {
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
		for state := range d.states {
			if !seen[state] {
				problems = append(problems, fmt.Sprintf(
					"%s: state %s is unreachable from the initial state", sec.ext, state))
			}
		}
	}
	return problems
}

// tableCells splits a markdown table row into trimmed non-empty cells.
func tableCells(line string) []string {
	var cells []string
	for cell := range strings.SplitSeq(line, "|") {
		if cell = strings.TrimSpace(cell); cell != "" {
			cells = append(cells, cell)
		}
	}
	return cells
}

// isIdent accepts Go identifiers (state and anchor names must be findable in
// the code, so anything else is a doc typo).
func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}
