package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFiles creates fixture files under dir; names are relative to dir.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScanEscapes(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"internal/tuikit/a.go":          "package tuikit\n\nvar A = \"\\u2500\\u25b8\\u2500\"\n",
		"internal/tuikit/a_test.go":     "package tuikit\n\nvar T = \"\\u9999\"\n",
		"internal/tuikit/notes.txt":     "not go: \\u8888\n",
		"internal/tuikit/sub/b.go":      "package sub\n\nvar B = \"\\u2502\"\n",
		"gh-foo/internal/tui/c.go":      "package tui\n\nvar C = \"\\u2713\"\n",
		"gh-foo/internal/tui/c_test.go": "package tui\n\nvar CT = \"\\u9998\"\n",
		"other/d.go":                    "package other\n\nvar D = \"\\u7777\"\n",
	})
	want := []escape{
		{text: `\u2500`, cp: 0x2500},
		{text: `\u2502`, cp: 0x2502},
		{text: `\u25b8`, cp: 0x25b8},
		{text: `\u2713`, cp: 0x2713},
	}
	got, err := scanEscapes(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scanEscapes = %v, want %v", got, want)
	}
}

func TestScanEscapesMissingDirs(t *testing.T) {
	got, err := scanEscapes(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("scanEscapes on an empty root = %v, want no escapes", got)
	}
}

func TestFontRoots(t *testing.T) {
	tests := []struct {
		name string
		goos string
		home string
		env  map[string]string
		want []string
	}{
		{
			name: "windows uses WINDIR then LOCALAPPDATA",
			goos: "windows",
			home: `C:\Users\x`,
			env:  map[string]string{"LOCALAPPDATA": `C:\Users\x\AppData\Local`, "WINDIR": `C:\Windows`},
			want: []string{
				filepath.Join(`C:\Windows`, "Fonts"),
				filepath.Join(`C:\Users\x\AppData\Local`, "Microsoft", "Windows", "Fonts"),
			},
		},
		{
			name: "windows falls back to SystemRoot",
			goos: "windows",
			home: `C:\Users\x`,
			env:  map[string]string{"LOCALAPPDATA": `C:\Users\x\AppData\Local`, "SystemRoot": `C:\Win`},
			want: []string{
				filepath.Join(`C:\Win`, "Fonts"),
				filepath.Join(`C:\Users\x\AppData\Local`, "Microsoft", "Windows", "Fonts"),
			},
		},
		{
			name: "windows skips unset dirs and ignores home dotfiles",
			goos: "windows",
			home: `C:\Users\x`,
			env:  map[string]string{},
			want: nil,
		},
		{
			name: "windows honors XDG_DATA_HOME first",
			goos: "windows",
			home: `C:\Users\x`,
			env:  map[string]string{"XDG_DATA_HOME": `D:\xdg`, "WINDIR": `C:\Windows`},
			want: []string{
				filepath.Join(`D:\xdg`, "fonts"),
				filepath.Join(`C:\Windows`, "Fonts"),
			},
		},
		{
			name: "linux prefers XDG_DATA_HOME",
			goos: "linux",
			home: "/home/x",
			env:  map[string]string{"XDG_DATA_HOME": "/xdg"},
			want: []string{
				filepath.Join("/xdg", "fonts"),
				"/usr/share/fonts",
				"/usr/local/share/fonts",
			},
		},
		{
			name: "linux defaults to the home dotfiles dir",
			goos: "linux",
			home: "/home/x",
			env:  map[string]string{},
			want: []string{
				filepath.Join("/home/x", ".local", "share", "fonts"),
				"/usr/share/fonts",
				"/usr/local/share/fonts",
			},
		},
		{
			name: "darwin lists the Library dirs",
			goos: "darwin",
			home: "/Users/x",
			env:  map[string]string{},
			want: []string{
				filepath.Join("/Users/x", ".local", "share", "fonts"),
				filepath.Join("/Users/x", "Library", "Fonts"),
				"/Library/Fonts",
			},
		},
		{
			name: "empty home skips home dirs",
			goos: "linux",
			home: "",
			env:  map[string]string{},
			want: []string{"/usr/share/fonts", "/usr/local/share/fonts"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string { return tt.env[k] }
			got := fontRoots(tt.goos, tt.home, getenv)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("fontRoots(%q, %q, env) = %v, want %v", tt.goos, tt.home, got, tt.want)
			}
		})
	}
}

func TestFindFont(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"JetBrains Mono-Regular.ttf":      "regular",
		"JetBrainsMono-Bold.ttf":          "bold",
		"jetbrainsmono-italic.otf":        "italic",
		"JetBrainsMono-Regular.txt":       "not a font",
		"Other-Regular.ttf":               "other",
		"sub/JetBrainsMonoNL-Regular.ttf": "nl",
	})
	regular := filepath.Join(dir, "JetBrains Mono-Regular.ttf")
	bold := filepath.Join(dir, "JetBrainsMono-Bold.ttf")
	tests := []struct {
		name     string
		fontName string
		roots    []string
		want     string
	}{
		{"prefers the regular face", "JetBrains Mono", []string{dir}, regular},
		{"matching ignores case spaces and dashes", "jetbrainsmono", []string{dir}, regular},
		{"unknown family finds nothing", "NoSuch Font", []string{dir}, ""},
		{"missing root is skipped", "JetBrains Mono", []string{filepath.Join(dir, "nope"), dir}, regular},
		{"falls back to the first candidate", "JetBrainsMono-Bold", []string{dir}, bold},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findFont(tt.fontName, tt.roots); got != tt.want {
				t.Errorf("findFont(%q) = %q, want %q", tt.fontName, got, tt.want)
			}
		})
	}
}

func runCheck(t *testing.T, root, fontName string, roots []string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := check(root, fontName, roots, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCheck(t *testing.T) {
	// fixtureFont maps only U+0041, through a delta segment.
	fixtureFont := buildFont([]cmapRecord{{platform: 3, encoding: 1, sub: buildFmt4([]seg4{
		{start: 0x41, end: 0x41, delta: 0},
	})}})
	fontDir := t.TempDir()
	writeFiles(t, fontDir, map[string]string{"TestFont-Regular.ttf": string(fixtureFont)})
	fontPath := filepath.Join(fontDir, "TestFont-Regular.ttf")
	emptyDir := t.TempDir()

	rootEmpty := t.TempDir()
	rootPresent := t.TempDir()
	writeFiles(t, rootPresent, map[string]string{
		"internal/tuikit/a.go": "package tuikit\n\nvar A = \"\\u0041\"\n",
	})
	rootMissing := t.TempDir()
	writeFiles(t, rootMissing, map[string]string{
		"internal/tuikit/a.go": "package tuikit\n\nvar A = \"\\u0042\"\n",
	})

	tests := []struct {
		name       string
		root       string
		fontName   string
		roots      []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "no escapes reports and exits 0",
			root:       rootEmpty,
			fontName:   "TestFont",
			roots:      []string{fontDir},
			wantCode:   0,
			wantStdout: "font-glyphs: no \\uXXXX escapes found in scanned UI sources\n",
		},
		{
			name:       "missing font skips with exit 0",
			root:       rootPresent,
			fontName:   "TestFont",
			roots:      []string{emptyDir},
			wantCode:   0,
			wantStderr: "font-glyphs: TestFont not found; skipping glyph coverage check\n",
		},
		{
			name:       "covered glyph reports present",
			root:       rootPresent,
			fontName:   "TestFont",
			roots:      []string{fontDir},
			wantCode:   0,
			wantStdout: "font-glyphs: 1 glyph(s) present in TestFont\n",
		},
		{
			name:       "uncovered glyph lists it and exits 1",
			root:       rootMissing,
			fontName:   "TestFont",
			roots:      []string{fontDir},
			wantCode:   1,
			wantStderr: fmt.Sprintf("font-glyphs: TestFont (%s) is missing UI glyphs:\n  \\u0042  U+0042\n", fontPath),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCheck(t, tt.root, tt.fontName, tt.roots)
			if code != tt.wantCode || stdout != tt.wantStdout || stderr != tt.wantStderr {
				t.Errorf("code=%d stdout=%q stderr=%q, want code=%d stdout=%q stderr=%q",
					code, stdout, stderr, tt.wantCode, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}

func TestRunRejectsExtraArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"a", "b"}, t.TempDir(), &stdout, &stderr)
	if code != 2 {
		t.Errorf("run with two args = %d, want 2", code)
	}
	if !strings.HasPrefix(stderr.String(), "font-glyphs: usage:") {
		t.Errorf("stderr = %q, want a usage line", stderr.String())
	}
}
