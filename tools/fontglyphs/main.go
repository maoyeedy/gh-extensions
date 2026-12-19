// Command fontglyphs warns when a UI glyph used in TUI source is missing from
// a font. It scans the non-test Go files under internal/tuikit and
// gh-*/internal/tui for \uXXXX escapes and checks each codepoint against the
// font's cmap (format 4 and 12 subtables), so a glyph the TUI renders is
// caught before it shows up as a tofu box.
//
// Font discovery is env-aware and branches on GOOS instead of fixed paths:
// XDG_DATA_HOME/fonts (or ~/.local/share/fonts) on unix, then the platform
// dirs -- WINDIR/SystemRoot and LOCALAPPDATA on Windows, ~/Library/Fonts and
// /Library/Fonts on macOS, /usr/share/fonts and /usr/local/share/fonts
// elsewhere. A font installed per-user or under a relocated XDG dir is found
// on any distro.
//
// The check skips with exit 0 when the font is not installed, so it is safe
// on machines without it. Output lines and exit codes match the shell script
// this command replaces: 0 ok or skipped, 1 missing glyphs, 2 bad usage.
//
// Usage (it is its own module, so run it with go -C):
//
//	go -C tools/fontglyphs run . -root ../.. [font-family]
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const defaultFont = "JetBrains Mono"

var escapePattern = regexp.MustCompile(`\\u[0-9a-fA-F]{4}`)

func main() {
	args, root := os.Args[1:], "."
	if len(args) >= 2 && args[0] == "-root" {
		args, root = args[2:], args[1]
	}
	os.Exit(run(args, root, os.Stdout, os.Stderr))
}

func run(args []string, root string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "font-glyphs: usage: fontglyphs [-root DIR] [font-family]")
		return 2
	}
	fontName := defaultFont
	if len(args) == 1 {
		fontName = args[0]
	}
	home, _ := os.UserHomeDir()
	roots := fontRoots(runtime.GOOS, home, os.Getenv)
	return check(root, fontName, roots, stdout, stderr)
}

// check produces the whole verdict. roots is injected so tests can point
// font discovery at a fixture directory.
func check(root, fontName string, roots []string, stdout, stderr io.Writer) int {
	escapes, err := scanEscapes(root)
	if err != nil {
		fmt.Fprintln(stderr, "font-glyphs:", err)
		return 2
	}
	if len(escapes) == 0 {
		fmt.Fprintln(stdout, `font-glyphs: no \uXXXX escapes found in scanned UI sources`)
		return 0
	}
	fontPath := findFont(fontName, roots)
	if fontPath == "" {
		fmt.Fprintf(stderr, "font-glyphs: %s not found; skipping glyph coverage check\n", fontName)
		return 0
	}
	data, err := os.ReadFile(fontPath)
	if err != nil {
		fmt.Fprintf(stderr, "font-glyphs: cannot read %s: %v\n", fontPath, err)
		return 0
	}
	font := parseFont(data)
	var missing []escape
	for _, e := range escapes {
		if !font.hasChar(e.cp) {
			missing = append(missing, e)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(stderr, "font-glyphs: %s (%s) is missing UI glyphs:\n", fontName, fontPath)
		for _, m := range missing {
			fmt.Fprintf(stderr, "  %s  U+%04X\n", m.text, m.cp)
		}
		return 1
	}
	fmt.Fprintf(stdout, "font-glyphs: %d glyph(s) present in %s\n", len(escapes), fontName)
	return 0
}

// escape is one \uXXXX literal as written in source, plus its codepoint.
type escape struct {
	text string
	cp   uint32
}

// scanEscapes collects the unique \uXXXX escapes in the non-test Go files
// under root/internal/tuikit and root/gh-*/internal/tui, sorted the way the
// replaced script's sort -u ordered them. Dirs that do not exist are skipped.
func scanEscapes(root string) ([]escape, error) {
	dirs := []string{filepath.Join(root, "internal", "tuikit")}
	matches, err := filepath.Glob(filepath.Join(root, "gh-*", "internal", "tui"))
	if err != nil {
		return nil, err
	}
	dirs = append(dirs, matches...)
	byText := map[string]uint32{}
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		walkErr := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // skip unreadable entries, like the old grep's 2>/dev/null
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			for _, m := range escapePattern.FindAll(data, -1) {
				text := string(m)
				cp, err := strconv.ParseUint(text[2:], 16, 32)
				if err == nil {
					byText[text] = uint32(cp)
				}
			}
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	texts := make([]string, 0, len(byText))
	for text := range byText {
		texts = append(texts, text)
	}
	slices.Sort(texts)
	escapes := make([]escape, 0, len(texts))
	for _, text := range texts {
		escapes = append(escapes, escape{text: text, cp: byText[text]})
	}
	return escapes, nil
}

// fontRoots lists the directories findFont searches, in order. Every path is
// derived from the environment and branches on goos: XDG_DATA_HOME wins over
// the ~/.local/share/fonts default on unix, Windows uses WINDIR (SystemRoot as
// fallback) and LOCALAPPDATA instead of fixed drive paths, and macOS gets its
// Library dirs. The Windows system dir comes first so verdicts match the
// replaced script; the per-user dir catches fonts installed without admin.
// home may be empty when the OS cannot resolve it.
func fontRoots(goos, home string, getenv func(string) string) []string {
	var roots []string
	if xdg := getenv("XDG_DATA_HOME"); xdg != "" {
		roots = append(roots, filepath.Join(xdg, "fonts"))
	} else if goos != "windows" && home != "" {
		roots = append(roots, filepath.Join(home, ".local", "share", "fonts"))
	}
	switch goos {
	case "windows":
		windir := getenv("WINDIR")
		if windir == "" {
			windir = getenv("SystemRoot")
		}
		if windir != "" {
			roots = append(roots, filepath.Join(windir, "Fonts"))
		}
		if local := getenv("LOCALAPPDATA"); local != "" {
			roots = append(roots, filepath.Join(local, "Microsoft", "Windows", "Fonts"))
		}
	case "darwin":
		if home != "" {
			roots = append(roots, filepath.Join(home, "Library", "Fonts"))
		}
		roots = append(roots, "/Library/Fonts")
	default:
		roots = append(roots, "/usr/share/fonts", "/usr/local/share/fonts")
	}
	return roots
}

// normalize folds a font family or file name for matching -- lowercase, with
// whitespace and dashes removed -- like the replaced script's needle.
func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}

// findFont returns the best-matching font file under roots, or "" when
// nothing matches. Matching is a substring test on the normalized file name,
// so "JetBrains Mono" also matches the NL and Nerd Font variants; a candidate
// with "regular" in its path wins, otherwise the first candidate does.
func findFont(fontName string, roots []string) string {
	needle := normalize(fontName)
	var candidates []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".ttf" && ext != ".otf" {
				return nil
			}
			if strings.Contains(normalize(filepath.Base(path)), needle) {
				candidates = append(candidates, path)
			}
			return nil
		})
	}
	for _, c := range candidates {
		if strings.Contains(strings.ToLower(c), "regular") {
			return c
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}
