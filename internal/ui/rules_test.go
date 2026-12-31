package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// eachLine calls fn with every line of the packages that draw, outside the kit,
// tests and comments.
func eachLine(t *testing.T, fn func(src, where, line string)) {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	kit := root
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		if filepath.Dir(root) == root {
			t.Skip("not in a module")
		}
		root = filepath.Dir(root)
	}
	draws := map[string]bool{} // by folder: whether a source there draws
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path == kit || path != root && (strings.HasPrefix(name, ".") || name == "local" || name == "node_modules" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		if _, known := draws[dir]; !known {
			all, _ := filepath.Glob(filepath.Join(dir, "*.go"))
			for _, p := range all {
				s, _ := os.ReadFile(p)
				draws[dir] = draws[dir] || !strings.HasSuffix(p, "_test.go") && (strings.Contains(string(s), "charm.land/") || strings.Contains(string(s), `/ui"`))
			}
		}
		if !draws[dir] {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		for n, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			fn(string(src), fmt.Sprintf("%s:%d", filepath.ToSlash(rel), n+1), line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestOnlyTheKitDraws keeps the apps alike: colours, styles, lines and escapes
// come from this package, so changing it here changes every app. When this
// fails, use the part the kit has; when it has none, add one to the kit in the
// farm. A file with hues that belong to the app's data, such as one per coding
// agent, says so in a line "//ui:hues <what they mean>".
func TestOnlyTheKitDraws(t *testing.T) {
	rules := []struct {
		re   *regexp.Regexp
		hue  bool // allowed in a file marked //ui:hues
		want string
	}{
		{regexp.MustCompile(`lipgloss\.(Color|ANSIColor|RGBColor|Red|Green|Yellow|Blue|Magenta|Cyan|Black|White|Bright\w+)\b`), true, "a colour role of Theme"},
		{regexp.MustCompile(`lipgloss\.NewStyle\(`), false, "a style of Theme"},
		{regexp.MustCompile(`\.(Faint|Reverse|Blink|Underline|Border\w*)\(`), false, "a style of Theme"},
		{regexp.MustCompile(`\\u25[0-7][0-9a-f]|[\x{2500}-\x{257f}]`), false, "Rule, Divider, Outline or ScrollMark"},
		{regexp.MustCompile(`textinput\.New\(`), false, "NewInput"},
	}
	eachLine(t, func(src, where, line string) {
		for _, r := range rules {
			if m := r.re.FindString(line); m != "" && !(r.hue && strings.Contains(src, "//ui:hues ")) {
				t.Errorf("%s: %s: use %s from the kit", where, m, r.want)
			}
		}
	})
}

// TestWording finds the phrases that "Wording" in the design page replaces.
// Made-up data in a demo.go may say anything.
func TestWording(t *testing.T) {
	quoted := regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	rules := []struct {
		re   *regexp.Regexp
		want string
	}{
		{regexp.MustCompile(`\w\(s\)`), "count and write 1 gist or 3 gists"},
		{regexp.MustCompile(`(?i)\b(failed to|unable to|failed:)`), "Could not ..., then why"},
		{regexp.MustCompile(`(?i)successfully`), "say only what was done"},
		{regexp.MustCompile(`(?i)are you sure`), "ask about the thing by name"},
		{regexp.MustCompile(`(?i)(key ?binding|hotkey)`), "Shortcuts"},
		{regexp.MustCompile(`(?i)\burls?\b`), "URL"},
	}
	eachLine(t, func(_, where, line string) {
		if strings.Contains(where, "demo.go:") {
			return
		}
		for _, s := range quoted.FindAllString(line, -1) {
			for _, r := range rules {
				if m := r.re.FindString(s); m != "" && m != r.want && strings.Contains(s, " ") {
					t.Errorf("%s: %q in %s: %s", where, m, s, r.want)
				}
			}
		}
	})
}

// TestThisCopyIsNotEdited fails when a file here was changed in one app only.
// The original is kit/ui in the farm, where `just ui-kit` writes every copy.
func TestThisCopyIsNotEdited(t *testing.T) {
	want, err := os.ReadFile("kit.sum")
	if err != nil {
		t.Skip("this is the original")
	}
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	sum := sha256.New()
	for _, name := range names {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(sum, "%s\n%s", name, strings.ReplaceAll(string(src), "\r\n", "\n"))
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != strings.TrimSpace(string(want)) {
		t.Error("a file in internal/ui was edited here; change kit/ui in the farm and run `just ui-kit`")
	}
}
