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

// TestOnlyTheKitDraws keeps the apps alike: colours, styles, lines and escapes
// come from this package, so changing it here changes every app. When this
// fails, use the part the kit has; when it has none, add one to the kit in the
// farm. A file with hues that belong to the app's data, such as one per coding
// agent, says so in a line "//ui:hues <what they mean>".
func TestOnlyTheKitDraws(t *testing.T) {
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
		if !strings.Contains(string(src), "charm.land/") && !strings.Contains(string(src), `/ui"`) {
			return nil
		}
		hues := strings.Contains(string(src), "//ui:hues ")
		rel, _ := filepath.Rel(root, path)
		for n, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			for _, r := range rules {
				if m := r.re.FindString(line); m != "" && !(r.hue && hues) {
					t.Errorf("%s:%d: %s: use %s from the kit", filepath.ToSlash(rel), n+1, m, r.want)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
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
