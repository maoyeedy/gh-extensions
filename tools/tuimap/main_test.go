package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fx* are a minimal extension in the repo's idioms: pane and modalKind iota
// blocks, a `var keys = keyMap{...}` of tuikit.NewBinding calls, a
// SearchActive field, and new*Modal constructors. Extraction is syntax-only,
// so the import path never needs to exist.
const fxKeys = `package tui

import "example.com/tuikit"

type keyMap struct {
	Up     tuikit.Binding
	Down   tuikit.Binding
	Left   tuikit.Binding
	Right  tuikit.Binding
	Search tuikit.Binding
	Help   tuikit.Binding
	Open   tuikit.Binding
	Back   tuikit.Binding
	Quit   tuikit.Binding
}

var keys = keyMap{
	Up:     tuikit.NewBinding([]string{"up", "k"}, "up/k", "up", "move up"),
	Down:   tuikit.NewBinding([]string{"down", "j"}, "down/j", "down", "move down"),
	Left:   tuikit.NewBinding([]string{"left"}, "left", "list", "focus list"),
	Right:  tuikit.NewBinding([]string{"right"}, "right", "detail", "focus detail"),
	Search: tuikit.NewBinding([]string{"/"}, "/", "search", "search"),
	Help:   tuikit.NewBinding([]string{"?"}, "?", "help", "toggle help"),
	Open:   tuikit.NewBinding([]string{"enter", "o"}, "enter/o", "open", "open"),
	Back:   tuikit.NewBinding([]string{"esc"}, "esc", "back", "back"),
	Quit:   tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),
}
`

const fxModel = `package tui

type pane int

const (
	paneList pane = iota
	paneDetail
)

type model struct {
	activePane    pane
	searchActive bool
	modal         *modal
}
`

const fxModal = `package tui

type modalKind int

const (
	modalNone modalKind = iota
	modalHelp
	modalConfirmDelete
)

type modal struct {
	kind modalKind
}

func newHelpModal() *modal {
	return &modal{kind: modalHelp}
}

func newDeleteConfirmModal() *modal {
	return &modal{kind: modalConfirmDelete}
}
`

// fxDoc is the fixture statechart: mode transitions plus the modal and search
// key exemptions (y, n/esc, enter). Per-key documentation lives in fxReadme,
// so no binding is pinned here. The mermaid fences carry backticks, so the doc
// is built from interpreted lines, not a raw literal.
var fxDoc = strings.Join([]string{
	"# Fixture doc",
	"",
	"Prose that must be ignored.",
	"",
	"## gh-fx",
	"",
	"One pane pair, a search bar, and two modals.",
	"",
	"| State | Go anchor | Meaning |",
	"|---|---|---|",
	"| paneList | paneList | list focus |",
	"| paneDetail | paneDetail | detail focus |",
	"| search | searchActive | search bar |",
	"| modalHelp | modalHelp, newHelpModal | help overlay |",
	"| modalConfirmDelete | modalConfirmDelete, newDeleteConfirmModal | delete confirm |",
	"",
	"```mermaid",
	"stateDiagram-v2",
	"direction LR",
	"[*] --> app",
	"state app {",
	"    [*] --> paneList",
	"    paneList --> paneDetail : right focus detail",
	"    paneDetail --> paneList : left focus list",
	"    paneList --> search : / search",
	"    search --> paneList : enter done",
	"    search --> paneList : esc clear",
	"    paneList --> modalHelp : ? toggle help",
	"    modalHelp --> paneList : ? or esc close",
	"    paneList --> modalConfirmDelete : enter/o delete",
	"    modalConfirmDelete --> paneList : y confirm",
	"    modalConfirmDelete --> paneList : n/esc cancel",
	"    modalConfirmDelete --> paneList : y confirm",
	"    modalConfirmDelete --> paneList : n/esc cancel",
	"}",
	"app --> [*] : ctrl+q quit",
	"```",
	"",
	"## Afterword",
	"",
	"Free prose.",
	"",
}, "\n")

// fxReadme is the fixture README: the `## Keybindings` table is where every
// binding is documented, so each fixture hint needs a row and each row needs a
// binding.
var fxReadme = strings.Join([]string{
	"# gh-fx",
	"",
	"## Keybindings",
	"",
	"| Key | Action |",
	"|---|---|",
	"| `up` / `k`, `down` / `j` | Move in the focused pane |",
	"| `left` / `right` | Switch focus |",
	"| `/` | Filter the focused pane |",
	"| `enter` / `o` | Open the focused item |",
	"| `esc` | Back |",
	"| `?` | Toggle the help overlay |",
	"| `ctrl+q` / `ctrl+c` | Quit |",
	"",
	"## Notes",
	"",
}, "\n")

// TestCheckPinsStatechartsToTheCode runs one guarded line per rule: every
// case breaks exactly one pin and must be named in the drift error.
func TestCheckPinsStatechartsToTheCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doc     [2]string // optional old -> new replacement in the doc
		readme  [2]string // optional old -> new replacement in the README
		code    [3]string // optional file, old, new replacement in the code
		wantErr string    // substring of the drift error; "" means pass
	}{
		{name: "pinned doc passes", wantErr: ""},
		{
			name: "binding without a README row",
			code: [3]string{
				"keys.go",
				`	Quit:   tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),`,
				`	Quit:   tuikit.NewBinding([]string{"ctrl+q", "ctrl+c"}, "ctrl+q", "quit", "quit"),` + "\n" +
					`	Sort:   tuikit.NewBinding([]string{"s"}, "s", "sort", "cycle sort"),`,
			},
			wantErr: `binding keys.Sort: key "s" has no row in the key table`,
		},
		{
			name:    "README key that no binding handles",
			readme:  [2]string{"| `esc` | Back |", "| `esc` | Back |\n| `s` | Stray row |"},
			wantErr: `key "s" is not handled by any keys.go binding`,
		},
		{
			name:    "binding alias missing from the README",
			readme:  [2]string{"`ctrl+q` / `ctrl+c`", "`ctrl+c`"},
			wantErr: `binding keys.Quit: key "ctrl+q" has no row in the key table`,
		},
		{
			name:    "README without a key table",
			readme:  [2]string{"## Keybindings", "## Keys"},
			wantErr: "no `## Keybindings` table row found",
		},
		{
			name:    "label names a key no binding owns",
			doc:     [2]string{"right focus detail", "zz focus detail"},
			wantErr: "is not a keys.go binding hint",
		},
		{
			name: "statechart state missing from the legend",
			doc: [2]string{
				"    paneList --> paneDetail : right focus detail",
				"    paneList --> paneDetail : right focus detail\n    paneList --> paneExtra : right stray",
			},
			wantErr: "statechart state paneExtra is not in the legend table",
		},
		{
			name: "legend state without transitions",
			doc: [2]string{
				"| modalHelp | modalHelp, newHelpModal | help overlay |",
				"| modalHelp | modalHelp, newHelpModal | help overlay |\n| paneExtra | paneList | stray |",
			},
			wantErr: "legend state paneExtra has no transitions",
		},
		{
			name: "pane constant without a state",
			code: [3]string{
				"model.go",
				"	paneDetail\n)", "	paneDetail\n	paneExtra\n)",
			},
			wantErr: "pane constant paneExtra is not a state",
		},
		{
			name: "modalKind without a state",
			code: [3]string{
				"modal.go",
				"	modalConfirmDelete\n)", "	modalConfirmDelete\n	modalBulk\n)",
			},
			wantErr: "modalKind modalBulk is not a state",
		},
		{
			name: "search field without a state",
			code: [3]string{
				"model.go",
				"	searchActive bool\n", "	searchActive bool\n	repoSearchActive bool\n",
			},
			wantErr: "model field repoSearchActive has no repoSearch state",
		},
		{
			name: "modal constructor without a legend anchor",
			code: [3]string{
				"modal.go",
				"func newDeleteConfirmModal() *modal {\n	return &modal{kind: modalConfirmDelete}\n}",
				"func newDeleteConfirmModal() *modal {\n	return &modal{kind: modalConfirmDelete}\n}" +
					"\n\nfunc newBulkRemoveModal() *modal {\n	return &modal{kind: modalConfirmDelete}\n}",
			},
			wantErr: "modal constructor newBulkRemoveModal anchors no legend state",
		},
		{
			name:    "legend anchor that does not exist",
			doc:     [2]string{"newHelpModal | help overlay", "newHelpOverlay | help overlay"},
			wantErr: "legend anchor newHelpOverlay does not exist",
		},
		{
			name: "state cut off from the initial state",
			doc: [2]string{
				"    paneList --> modalConfirmDelete : enter/o delete\n",
				"",
			},
			wantErr: "state modalConfirmDelete is unreachable from the initial state",
		},
		{
			name:    "unknown modal answer key",
			doc:     [2]string{"y confirm", "ctrl+p confirm"},
			wantErr: "is not a keys.go binding hint",
		},
		{
			name:    "unknown search commit key",
			doc:     [2]string{"enter done", "ctrl+p done"},
			wantErr: "is not a keys.go binding hint",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			doc, readme := fxDoc, fxReadme
			if tt.doc[0] != "" {
				doc = strings.Replace(doc, tt.doc[0], tt.doc[1], 1)
			}
			if tt.readme[0] != "" {
				readme = strings.Replace(readme, tt.readme[0], tt.readme[1], 1)
			}
			files := map[string]string{"keys.go": fxKeys, "model.go": fxModel, "modal.go": fxModal}
			if tt.code[0] != "" {
				files[tt.code[0]] = strings.Replace(files[tt.code[0]], tt.code[1], tt.code[2], 1)
			}
			err := run([]string{"check", "doc.md"}, writeFixture(t, files, doc, readme))
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("check: %v, want no drift", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Fatalf("check error = %v, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

// TestCheckRejectsStatechartGrammarDrift guards the strict statechart subset:
// what passes the check must render as stateDiagram-v2 on GitHub.
func TestCheckRejectsStatechartGrammarDrift(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		doc     [2]string
		wantErr string
	}{
		{
			name:    "unsupported mermaid line",
			doc:     [2]string{"direction LR\n", "direction LR\n    note right of paneList : hi\n"},
			wantErr: "unsupported statechart line",
		},
		{
			name:    "block does not start with stateDiagram-v2",
			doc:     [2]string{"stateDiagram-v2\ndirection LR", "direction LR"},
			wantErr: "first line of the block must be stateDiagram-v2",
		},
		{
			name: "two initial transitions",
			doc: [2]string{
				"    [*] --> paneList",
				"    [*] --> paneList\n    [*] --> paneDetail",
			},
			wantErr: "exactly one initial transition",
		},
		{
			name: "two starts into the composite",
			doc: [2]string{
				"[*] --> app",
				"[*] --> app\n[*] --> app",
			},
			wantErr: "initial transitions into the composite, want at most one",
		},
		{
			name:    "transition without a label",
			doc:     [2]string{"    paneList --> search : / search", "    paneList --> search"},
			wantErr: "transition needs a `: <label>`",
		},
		{
			name:    "composite sourcing a non-final edge",
			doc:     [2]string{"app --> [*] : ctrl+q quit", "app --> paneList : ctrl+q quit"},
			wantErr: "composite may only source the `--> [*]` quit edge",
		},
		{
			name: "mermaid block outside a section",
			doc: [2]string{
				"# Fixture doc\n",
				"```mermaid\nstateDiagram-v2\n[*] --> a\n```\n\n# Fixture doc\n",
			},
			wantErr: "mermaid block outside a gh-<name> section",
		},
		{
			name: "non-mermaid fence inside a section",
			doc: [2]string{
				"One pane pair, a search bar, and two modals.\n",
				"One pane pair, a search bar, and two modals.\n\n```text\nhello\n```\n",
			},
			wantErr: "only mermaid blocks belong in a gh-<name> section",
		},
		{
			name: "section without a legend table",
			doc: [2]string{
				"| State | Go anchor | Meaning |\n|---|---|---|\n| paneList | paneList | list focus |\n" +
					"| paneDetail | paneDetail | detail focus |\n| search | searchActive | search bar |\n" +
					"| modalHelp | modalHelp, newHelpModal | help overlay |\n" +
					"| modalConfirmDelete | modalConfirmDelete, newDeleteConfirmModal | delete confirm |\n",
				"",
			},
			wantErr: "section has no legend table",
		},
		{
			name: "section ends before its statechart",
			doc: [2]string{
				"| modalConfirmDelete | modalConfirmDelete, newDeleteConfirmModal | delete confirm |\n",
				"| modalConfirmDelete | modalConfirmDelete, newDeleteConfirmModal | delete confirm |\n" +
					"\n## Notes\n",
			},
			wantErr: "section has no mermaid statechart",
		},
		{
			name:    "unterminated fence",
			doc:     [2]string{"app --> [*] : ctrl+q quit\n```", "app --> [*] : ctrl+q quit"},
			wantErr: "unterminated fenced block",
		},
		{
			name:    "section names an extension that does not exist",
			doc:     [2]string{"## gh-fx\n", "## gh-fx2\n"},
			wantErr: "could not read",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"keys.go": fxKeys, "model.go": fxModel, "modal.go": fxModal}
			doc := strings.Replace(fxDoc, tt.doc[0], tt.doc[1], 1)
			err := run([]string{"check", "doc.md"}, writeFixture(t, files, doc, fxReadme))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("check error = %v, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

// TestCheckRequiresASectionPerExtension guards the other direction: a gh-<name>
// directory with a keymap but no doc section is drift too.
func TestCheckRequiresASectionPerExtension(t *testing.T) {
	t.Parallel()
	root := writeFixture(
		t,
		map[string]string{
			"keys.go":  fxKeys,
			"model.go": fxModel,
			"modal.go": fxModal,
		},
		fxDoc,
		fxReadme,
	)
	dir := filepath.Join(root, "gh-extra", "internal", "tui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keys.go"), []byte(fxKeys), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"check", "doc.md"}, root)
	want := "gh-extra: extension has no `## gh-extra` section"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("check error = %v, want it to mention %q", err, want)
	}
}

// writeFixture writes the fixture extension, its README, and the doc into a
// fresh temp root and returns it, so parallel subtests never share state.
func writeFixture(t *testing.T, files map[string]string, doc, readme string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "gh-fx", "internal", "tui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(
		filepath.Join(root, "gh-fx", "README.md"),
		[]byte(readme),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "doc.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}
