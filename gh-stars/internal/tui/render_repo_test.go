package tui

import (
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestSelectionMarksCheckedRowsOnly pins the selection grammar: checked rows
// carry the [x] marker, unchecked rows keep the bare gutter, and the count
// lives in the pane title chip -- never in the footer.
func TestSelectionMarksCheckedRowsOnly(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m.width = 80
	m.height = 24
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	// Mark the second repo ("owner/a-repo" at index 1).
	m.selected = map[string]struct{}{"owner/a-repo": {}}

	rendered := m.renderRepoPane(60, 20)
	plain := stripANSI(rendered)

	if !strings.Contains(plain, "[x]") {
		t.Errorf("renderRepoPane should contain '[x]' for checked repo, got:\n%s", rendered)
	}
	if strings.Contains(plain, "[ ]") {
		t.Errorf(
			"unchecked rows keep the bare gutter, no '[ ]' texture; got:\n%s", rendered,
		)
	}
	// The selection count is the title row's chip, replacing the sort chip.
	if !strings.Contains(plain, "1 selected") {
		t.Errorf("repo title should carry the '1 selected' chip; got:\n%s", plain)
	}
	if strings.Contains(plain, "sort:") {
		t.Errorf("selection outranks the sort chip while selection is active; got:\n%s", plain)
	}
}

func TestRepoColumnAlignment(t *testing.T) {
	t.Parallel()
	repos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "a/short", StargazerCount: 1, Language: "Go"},
		{ID: "R_2", NameWithOwner: "b/medium", StargazerCount: 100, Language: "Rust"},
		{ID: "R_3", NameWithOwner: "c/another", StargazerCount: 10000, Language: "TypeScript"},
		{ID: "R_4", NameWithOwner: "d/no-lang", StargazerCount: 42, Language: ""},
		{ID: "R_5", NameWithOwner: "e/more", StargazerCount: 999, Language: "Python"},
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "test", RepoCount: 5}},
		repos: repos,
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail

	rendered := repoPane(m, 120, 15)
	lines := strings.Split(rendered, "\n")

	// Strip ANSI before measuring byte position so escape-length differences
	// do not affect the column comparison.
	starCol := -1
	repoIdx := 0
	langSet := false
	for _, line := range lines {
		plain := stripANSI(line)
		if plain == "" {
			continue // padding rows
		}
		if !strings.Contains(plain, "/") {
			continue // pane title or column header
		}
		if repoIdx >= len(repos) {
			break
		}

		// Star column: must be consistent across rows.
		glyphPos := strings.Index(plain, "\u2605")
		if glyphPos < 0 {
			t.Errorf("repo %d: missing star glyph: %q", repoIdx, line)
			continue
		}
		if starCol < 0 {
			starCol = glyphPos
		} else if glyphPos != starCol {
			t.Errorf("repo %d: star glyph at byte-col %d, want %d (alignment); plain: %q",
				repoIdx, glyphPos, starCol, plain)
		}

		// Language column: right-aligned at end. The "  " gap starts at
		// visual position w - langWidth - 2. Use lipgloss.Width for the
		// offset to handle multi-byte glyphs (star) correctly.
		visW := lipgloss.Width(plain)
		expectedLang := repos[repoIdx].Language
		if expectedLang == "" {
			expectedLang = "-"
		}
		gapStart := visW - langWidth - 2
		if gapStart >= 0 && len(plain) >= gapStart+2 {
			gap := plain[gapStart : gapStart+2]
			if gap != "  " {
				t.Errorf(
					"repo %d: expected 2-space gap before lang at vis-col %d, got %q; plain: %q",
					repoIdx,
					gapStart,
					gap,
					plain,
				)
			}
			langRaw := strings.TrimLeft(plain[gapStart+2:], " ")
			if langRaw != expectedLang {
				t.Errorf("repo %d: expected lang %q right-aligned, got %q; plain: %q",
					repoIdx, expectedLang, langRaw, plain)
			}
		}
		langSet = true
		repoIdx++
	}
	if !langSet {
		t.Error("no content lines were checked for language alignment")
	}
}

// TestRepoPaneHasNoColumnHeader pins the removal of the column-header row:
// repo rows sit directly under the pane title at every width -- the star
// glyph and the name self-describe their columns.
func TestRepoPaneHasNoColumnHeader(t *testing.T) {
	t.Parallel()
	repos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "a/short", StargazerCount: 1, Language: "Go"},
		{ID: "R_2", NameWithOwner: "b/medium", StargazerCount: 100, Language: "TypeScript"},
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "test", RepoCount: 2}},
		repos: repos,
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail

	for _, w := range []int{40, 120} {
		rendered := repoPane(m, w, 8)
		plain := stripANSI(rendered)
		if strings.Contains(plain, "  stars") || strings.Contains(plain, " language") {
			t.Errorf("width %d: column header labels must be gone; got:\n%s", w, plain)
		}
		lines := strings.Split(plain, "\n")
		if len(lines) < 3 {
			t.Fatalf("width %d: expected title, rule, and repo row; got:\n%s", w, plain)
		}
		if !strings.Contains(lines[2], "a/short") {
			t.Fatalf(
				"width %d: repo row should follow the title and rule; got: %q", w, lines[2],
			)
		}
	}
}

func TestRepoPaneShowsStarsAndLangWhenThereIsRoom(t *testing.T) {
	t.Parallel()
	repo := domain.Repository{
		ID:             "R_1",
		NameWithOwner:  "ItsEthra/typst-live",
		StargazerCount: 132,
		Language:       "Rust",
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "typst", RepoCount: 1}},
		repos: []domain.Repository{repo},
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	rendered := m.renderRepoPane(100, 8)
	plain := stripANSI(rendered)

	if !strings.Contains(plain, repo.NameWithOwner) {
		t.Fatalf("repo pane should show full repo name; got:\n%s", rendered)
	}
	if !strings.Contains(rendered, starGlyph) {
		t.Fatalf("repo pane should show stars; got:\n%s", rendered)
	}
	if !strings.Contains(plain, repo.Language) {
		t.Fatalf("repo pane should show language; got:\n%s", rendered)
	}
}

// TestRepoNameSplitStyling verifies that the owner and "/" are rendered with
// faint ANSI styling and the repo name is not.
func TestRepoNameSplitStyling(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	m.width = 120

	rendered := repoPane(m, 120, 20)

	// Faint ANSI code must appear (owner + slash wrapped in \x1b[2m).
	if !strings.Contains(rendered, "\x1b[2m") {
		t.Errorf("expected faint ANSI codes in rendered output; got:\n%s", rendered)
	}

	// The faint codes split the raw NameWithOwner, so check the unstripped
	// text parts rather than the combined string.
	plain := stripANSI(rendered)
	for _, r := range svc.repos {
		if !strings.Contains(plain, r.NameWithOwner) {
			t.Errorf("rendered output should contain %q; unstripped:\n%s",
				r.NameWithOwner, rendered)
		}
	}

	// Check that owner and slash have faint wrapping: the faint code should
	// appear before "owner" in the stripped output.
	faintPrefix := "\x1b[2m"
	for line := range strings.SplitSeq(rendered, "\n") {
		plainLine := stripANSI(line)
		if !strings.Contains(plainLine, "/") {
			continue
		}
		if !strings.Contains(line, faintPrefix+"owner") {
			t.Errorf("owner not wrapped in faint; line:\n%q", line)
		}
	}
}

// TestRepoTruncation verifies that a repo with a very long NameWithOwner does
// not produce a rendered line longer than the pane width.
func TestRepoTruncation(t *testing.T) {
	t.Parallel()
	longName := "some-very-long-owner-name/this-is-an-extremely-long-repository-name-with-extra"
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "trunctest", RepoCount: 1}},
		repos: []domain.Repository{
			{ID: "R_1", NameWithOwner: longName, StargazerCount: 5, Language: "Go"},
		},
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	const paneW = 80

	rendered := repoPane(m, paneW, 15)
	for i, line := range strings.Split(rendered, "\n") {
		w := lipgloss.Width(line)
		if w > paneW {
			t.Errorf("line %d has visual width %d > pane width %d: %q", i, w, paneW, line)
		}
	}
}

// TestNarrowRepoPaneHidesMetadataBeforeClippingNames pins the column ladder
// against the 30-column name floor: stars appear the moment the name budget
// reaches the floor (pane 40), language later (pane 62), and below the floor
// the columns hide while the name keeps its space.
func TestNarrowRepoPaneHidesMetadataBeforeClippingNames(t *testing.T) {
	t.Parallel()
	repos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/b-repo", StargazerCount: 10, Language: "Rust"},
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "test", RepoCount: 1}},
		repos: repos,
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	// One below the stars boundary: columns hidden, name keeps its space.
	narrowOut := repoPane(m, 39, 15)
	if strings.Contains(narrowOut, "\u2605") {
		t.Errorf("width 39: star glyph should be absent; got:\n%s", narrowOut)
	}
	if !strings.Contains(stripANSI(narrowOut), "owner/") {
		t.Errorf("width 39: repo name should still appear; got:\n%s", narrowOut)
	}

	// Exactly at the floor: stars appear, language still hidden.
	medOut := repoPane(m, 40, 15)
	if !strings.Contains(medOut, "\u2605") {
		t.Errorf("width 40: star glyph should appear; got:\n%s", medOut)
	}
	if strings.Contains(stripANSI(medOut), "Rust") {
		t.Errorf("width 40: language column should be absent; got:\n%s", medOut)
	}

	// Language boundary: pane 62 leaves exactly the floor after its column.
	langOut := repoPane(m, 62, 15)
	if !strings.Contains(stripANSI(langOut), "Rust") {
		t.Errorf("width 62: language column should appear; got:\n%s", langOut)
	}
}

// TestRepoSearchCountIndicator pins the N/total match count in the repo
// search bar, mirroring the list pane's indicator, and its narrow fallback.
func TestRepoSearchCountIndicator(t *testing.T) {
	t.Parallel()
	repos := []domain.Repository{
		{ID: "R_1", NameWithOwner: "owner/bubble", StargazerCount: 1},
		{ID: "R_2", NameWithOwner: "owner/other", StargazerCount: 2},
		{ID: "R_3", NameWithOwner: "owner/third", StargazerCount: 3},
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "test", RepoCount: 3}},
		repos: repos,
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m.repoSearchActive = true
	m.repoSearchQuery = "bubb"
	m = m.rebuildDisplayed()

	if len(m.displayedRepos) != 1 {
		t.Fatalf("expected 1 match for 'bubb', got %d", len(m.displayedRepos))
	}

	// Wide enough: count should appear.
	wideRendered := repoPane(m, 80, 10)
	if !strings.Contains(wideRendered, "1/3") {
		t.Errorf("wide repo pane should contain '1/3' search count; got:\n%s", wideRendered)
	}

	// Narrow: the count is dropped by the same budget rule as the list pane.
	narrowRendered := repoPane(m, 8, 10)
	if strings.Contains(narrowRendered, "1/3") {
		t.Errorf("narrow repo pane should NOT contain '1/3' search count; got:\n%s", narrowRendered)
	}
}
