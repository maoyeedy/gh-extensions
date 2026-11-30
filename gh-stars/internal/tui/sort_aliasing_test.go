package tui

import (
	"slices"
	"testing"
)

func TestSortCycleNeverReordersCanonicalData(t *testing.T) {
	t.Parallel()
	listSteps := [][]string{
		{"Alpha", "beta", "zeta"}, // name
		{"Alpha", "beta", "zeta"}, // repos: 5, 3, 1
		{"zeta", "Alpha", "beta"}, // added: newest first
		{"zeta", "Alpha", "beta"}, // GitHub: server order
	}
	m := newLoadedModelWithRepos(t, threeListsSvc())
	for step, want := range listSteps {
		m = updateWithMsg(m, keyPress('s'))
		var got []string
		for _, l := range m.displayedLists[1:] {
			got = append(got, l.Name)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("list step %d: displayed = %v, want %v", step, got, want)
		}
		cursorID := m.displayedLists[m.listCursor].ID
		if m.focusedList == nil || m.focusedList.ID != "UL_1" || cursorID != "UL_1" {
			t.Fatalf(
				"list step %d: focused %+v, cursor %s, want both UL_1",
				step,
				m.focusedList,
				cursorID,
			)
		}
	}

	repoSteps := [][]string{
		{"owner/a-repo", "owner/b-repo"}, // name
		{"owner/a-repo", "owner/b-repo"}, // stars
		{"owner/a-repo", "owner/b-repo"}, // pushed
		{"owner/a-repo", "owner/b-repo"}, // language (tie -> name)
		{"owner/a-repo", "owner/b-repo"}, // starred (tie -> name)
		{"owner/b-repo", "owner/a-repo"}, // GitHub: server order
	}
	m.activePane = paneDetail
	for step, want := range repoSteps {
		m = updateWithMsg(m, keyPress('s'))
		var got []string
		for _, r := range m.displayedRepos {
			got = append(got, r.NameWithOwner)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("repo step %d: displayed = %v, want %v", step, got, want)
		}
		cached := m.preloader.cache["UL_1"].repos
		if cached[0].NameWithOwner != "owner/b-repo" {
			t.Fatalf("repo step %d: cache entry reordered to %v", step, cached)
		}
	}
}
