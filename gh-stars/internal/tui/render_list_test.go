package tui

import (
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestSearchCountIndicator verifies the N/total indicator in the search bar.
func TestSearchCountIndicator(t *testing.T) {
	t.Parallel()
	// Build a service with 5 lists, 2 of which match "alp".
	lists := []domain.StarList{
		{ID: "1", Name: "Alpha", RepoCount: 1},
		{ID: "2", Name: "Alpine", RepoCount: 2},
		{ID: "3", Name: "beta", RepoCount: 3},
		{ID: "4", Name: "gamma", RepoCount: 0},
		{ID: "5", Name: "delta", RepoCount: 7},
	}
	svc := &fakeService{lists: lists}
	m := newLoadedModel(t, svc)
	m.activePane = paneList
	m.listSearchActive = true
	m.listSearchQuery = "alp"
	m = m.rebuildDisplayed()
	// Should have 2 matches ("Alpha", "Alpine").
	if len(m.displayedLists) != 2 {
		t.Fatalf("expected 2 matches for 'alp', got %d", len(m.displayedLists))
	}

	// Wide enough: count should appear. The total spans the same universe
	// the pane title counts: 5 real lists plus the virtual Unlisted row.
	wideRendered := m.renderListPane(80, 10)
	if !strings.Contains(wideRendered, "2/6") {
		t.Errorf("wide renderListPane should contain '2/6' search count; got:\n%s", wideRendered)
	}

	// Narrow: count should be dropped.
	// At 8 cols: prefixW(2) + min_query(4) + gap(2) + countW(3) = 11 > 8, so count is dropped.
	narrowRendered := m.renderListPane(8, 10)
	if strings.Contains(narrowRendered, "2/6") {
		t.Errorf(
			"narrow renderListPane should NOT contain '2/6' search count; got:\n%s",
			narrowRendered,
		)
	}
}

// TestSearchBarKeepsTypedTail pins that an over-budget live query keeps its
// tail -- what you are typing -- behind a leading "...", in both panes, and
// clips the head instead (docs/tui/layout.md truncation direction).
func TestSearchBarKeepsTypedTail(t *testing.T) {
	t.Parallel()
	const query = "abcdefghijklmnopqrstuvwxyz0123456789"

	barLine := func(rendered string) string {
		for line := range strings.SplitSeq(rendered, "\n") {
			if strings.HasPrefix(line, "/ ") {
				return line
			}
		}
		return ""
	}

	// List pane: at 24 cols the count "0/2" shows, so the query budget is
	// 24 - 2 (prefix) - 3 (count) - 2 (gap) = 17 cells; the kept tail is the
	// last 14 cells of the query.
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "test", RepoCount: 3}},
		repos: []domain.Repository{{ID: "R_1", NameWithOwner: "owner/repo", StargazerCount: 1}},
	}
	m := newLoadedModelWithRepos(t, svc)
	m.activePane = paneList
	m.listSearchActive = true
	m.listSearchQuery = query
	m = m.rebuildDisplayed()
	listBar := barLine(stripANSI(m.renderListPane(24, 10)))
	if !strings.Contains(listBar, "...wxyz0123456789") {
		t.Fatalf("list pane bar should keep the query tail; got %q", listBar)
	}
	if strings.Contains(listBar, "abc") {
		t.Fatalf("list pane bar should clip the query head; got %q", listBar)
	}

	// Repo pane: at 40 cols the count "0/1" shows, so the query budget is
	// 40 - 2 - 3 - 2 = 33 cells; the kept tail is the last 30 cells.
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m.repoSearchActive = true
	m.repoSearchQuery = query
	m = m.rebuildDisplayed()
	repoBar := barLine(stripANSI(repoPane(m, 40, 10)))
	if !strings.Contains(repoBar, "...ghijklmnopqrstuvwxyz0123456789") {
		t.Fatalf("repo pane bar should keep the query tail; got %q", repoBar)
	}
	if strings.Contains(repoBar, "abc") {
		t.Fatalf("repo pane bar should clip the query head; got %q", repoBar)
	}
}

func TestPaneTitlesShowCounts(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.focusedList = &m.lists[0]
	m.activePane = paneDetail

	listRendered := stripANSI(m.renderListPane(20, 5))
	if !strings.Contains(strings.Split(listRendered, "\n")[0], "Lists (4)") {
		t.Fatalf("list pane title missing count; got:\n%s", listRendered)
	}

	repoRendered := stripANSI(m.renderRepoPane(20, 5))
	if !strings.Contains(strings.Split(repoRendered, "\n")[0], "Repos (2)") {
		t.Fatalf("repo pane title missing count; got:\n%s", repoRendered)
	}

	for _, width := range []int{6, 12, 20} {
		for name, rendered := range map[string]string{
			"list": m.renderListPane(width, 3),
			"repo": m.renderRepoPane(width, 3),
		} {
			firstLine, _, _ := strings.Cut(rendered, "\n")
			if got := lipgloss.Width(firstLine); got > width {
				t.Fatalf("%s title width = %d, want <= %d; line %q", name, got, width, firstLine)
			}
		}
	}
}

func TestUnlistedCountDisplayAndDetailModal(t *testing.T) {
	t.Parallel()
	newModelWithOneList := func() model {
		svc := &fakeService{
			lists: []domain.StarList{{ID: "UL_1", Name: "Go", RepoCount: 3}},
		}
		m := newLoadedModel(t, svc)
		m.activePane = paneList
		return m
	}

	unlistedLine := func(rendered string) string {
		for line := range strings.SplitSeq(stripANSI(rendered), "\n") {
			if strings.Contains(line, "Unlisted") {
				return line
			}
		}
		return ""
	}

	// Before Unlisted finishes loading, its count is "-" (not "0" or "-1").
	m := newModelWithOneList()
	line := unlistedLine(m.renderListPane(30, 6))
	if !strings.HasSuffix(line, "-") {
		t.Fatalf("Unlisted line before load = %q, want suffix '-'", line)
	}
	modalBefore := stripANSI(newListDetailModal(m.displayedLists[0]).viewListDetail(fixedTestNow()))
	if !strings.Contains(modalBefore, "Repos: -") {
		t.Fatalf("modal before load = %q, want 'Repos: -'", modalBefore)
	}

	// After loading 0 unlisted repos, display "0".
	_ = m.focusList(0)
	if m.focusedList == nil || m.focusedList.RepoCount != -1 {
		t.Fatalf("focusedList.RepoCount before load = %+v, want -1", m.focusedList)
	}
	m = updateWithMsg(m, reposLoadedMsg{repos: nil, listID: virtualUnlistedListID})
	lineZero := unlistedLine(m.renderListPane(30, 6))
	if !strings.HasSuffix(lineZero, "0") {
		t.Fatalf("Unlisted line with 0 repos = %q, want suffix '0'", lineZero)
	}
	modalZero := stripANSI(newListDetailModal(m.displayedLists[0]).viewListDetail(fixedTestNow()))
	if !strings.Contains(modalZero, "Repos: 0") {
		t.Fatalf("modal with 0 repos = %q, want 'Repos: 0'", modalZero)
	}

	// After loading 2 unlisted repos, display "2" and sync focusedList.
	m2 := newModelWithOneList()
	_ = m2.focusList(0)
	m2 = updateWithMsg(m2, reposLoadedMsg{
		repos: []domain.Repository{
			{ID: "R_1", NameWithOwner: "owner/a"},
			{ID: "R_2", NameWithOwner: "owner/b"},
		},
		listID: virtualUnlistedListID,
	})
	lineTwo := unlistedLine(m2.renderListPane(30, 6))
	if !strings.HasSuffix(lineTwo, "2") {
		t.Fatalf("Unlisted line with 2 repos = %q, want suffix '2'", lineTwo)
	}
	if m2.focusedList == nil || m2.focusedList.RepoCount != 2 {
		t.Fatalf("focusedList.RepoCount after load = %+v, want 2", m2.focusedList)
	}
	modalTwo := stripANSI(newListDetailModal(m2.displayedLists[0]).viewListDetail(fixedTestNow()))
	if !strings.Contains(modalTwo, "Repos: 2") {
		t.Fatalf("modal with 2 repos = %q, want 'Repos: 2'", modalTwo)
	}

	// Mutation invalidates Unlisted cache and resets count to "-".
	m2 = updateWithMsg(m2, mutationDoneMsg{statusMsg: "Done."})
	if m2.unlistedRepoCount() != -1 {
		t.Fatalf("unlistedRepoCount after mutation = %d, want -1", m2.unlistedRepoCount())
	}
	if m2.displayedLists[0].RepoCount != -1 {
		t.Fatalf(
			"displayedLists[0].RepoCount after mutation = %d, want -1",
			m2.displayedLists[0].RepoCount,
		)
	}
}
