package tui

import (
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

// TestSortKeyCyclesPerPane verifies that s in each pane advances that pane's
// sort key, preserves the focused item by stable ID/NWO across the reorder,
// and returns to the initial key after one full cycle.
func TestSortKeyCyclesPerPane(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		pane      pane
		withRepos bool
		cycleLen  int
	}{
		{name: "list pane sort cycles 4 keys", pane: paneList, withRepos: false, cycleLen: 4},
		{name: "repo pane sort cycles 6 keys", pane: paneDetail, withRepos: true, cycleLen: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var m model
			if tt.withRepos {
				m = newLoadedModelWithRepos(t, threeListsSvc())
			} else {
				m = newLoadedModel(t, threeListsSvc())
			}
			m.activePane = tt.pane
			// Non-zero cursors that reorder under sort so preservation is observable.
			m.listCursor = 3 // UL_3 ("beta")
			m.repoCursor = 0 // owner/b-repo (sorts after owner/a-repo by name)

			keyOf := func(m model) int {
				if tt.pane == paneList {
					return int(m.sortLists)
				}
				return int(m.sortRepos)
			}

			wantID := m.displayedLists[m.listCursor].ID
			var wantNWO string
			if tt.withRepos {
				wantNWO = m.displayedRepos[m.repoCursor].NameWithOwner
			}

			initial := keyOf(m)
			m2 := updateWithMsg(m, keyPress('s'))
			if keyOf(m2) == initial {
				t.Error("sort key should change after s key")
			}
			if tt.pane == paneList {
				if got := m2.displayedLists[m2.listCursor].ID; got != wantID {
					t.Errorf("focused list ID after sort = %q, want %q", got, wantID)
				}
			} else {
				if got := m2.displayedRepos[m2.repoCursor].NameWithOwner; got != wantNWO {
					t.Errorf("focused repo NWO after sort = %q, want %q", got, wantNWO)
				}
			}

			cur := m
			for i := 0; i < tt.cycleLen; i++ {
				cur = updateWithMsg(cur, keyPress('s'))
			}
			if got := keyOf(cur); got != initial {
				t.Errorf(
					"sort key after %d cycles = %d, want %d (initial)",
					tt.cycleLen,
					got,
					initial,
				)
			}
		})
	}
}

func TestListsLoadedRebindsFocusedListRename(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m.focusedList = &m.lists[1]
	m.listCursor = 1

	renamed := append([]domain.StarList(nil), svc.lists...)
	renamed[1].Name = "Renamed"
	m2 := updateWithMsg(m, listsLoadedMsg{lists: renamed})

	if m2.focusedList == nil || m2.focusedList.ID != "UL_2" ||
		m2.focusedList.Name != "Renamed" {
		t.Fatalf("focusedList = %+v, want renamed UL_2", m2.focusedList)
	}
	if m2.listCursor != 2 {
		t.Fatalf("listCursor = %d, want 2", m2.listCursor)
	}
}

func TestListsLoadedRefocusesAfterFocusedListDeleted(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m.focusedList = &m.lists[1]
	m.listCursor = 1

	remaining := []domain.StarList{svc.lists[0], svc.lists[2]}
	m2 := updateWithMsg(m, listsLoadedMsg{lists: remaining})

	if m2.focusedList == nil {
		t.Fatal("focusedList should be rebound to remaining list")
	}
	if m2.focusedList.ID == "UL_2" {
		t.Fatalf("focusedList = %+v, deleted list should not remain focused", m2.focusedList)
	}
	if len(m2.displayedLists) > 0 && m2.focusedList.ID != m2.displayedLists[0].ID {
		t.Fatalf("focusedList = %+v, want first displayed list", m2.focusedList)
	}
}

// TestSortKeysRankByTheirField verifies each sort key ranks the fixture by its
// own field with the documented direction and edge rules (case-insensitive
// ascending name/language with empty values last, descending counts and
// timestamps, ties broken by name). The fixtures start in a different order
// than every expected result, so a no-op or mis-keyed sort fails every row.
func TestSortKeysRankByTheirField(t *testing.T) {
	t.Parallel()
	// List fixture, in server order zeta, Alpha, beta.
	lists := []domain.StarList{
		{ID: "L_1", Name: "zeta", RepoCount: 3},
		{ID: "L_2", Name: "Alpha", RepoCount: 5},
		{ID: "L_3", Name: "beta", RepoCount: 1},
	}
	// Repo fixture, in server order zeta, Alpha, beta, Gamma. Language pairs
	// "Rust"/"rust" tie after lowering and break by name; Gamma's empty
	// language and beta's empty StarredAt must sink to the end.
	repos := []domain.Repository{
		{
			NameWithOwner:  "owner/zeta",
			StargazerCount: 40,
			PushedAt:       "2024-01-01T00:00:00Z",
			Language:       "Rust",
			StarredAt:      "2024-01-01T00:00:00Z",
		},
		{
			NameWithOwner:  "owner/Alpha",
			StargazerCount: 10,
			PushedAt:       "2024-04-01T00:00:00Z",
			Language:       "ada",
			StarredAt:      "2024-04-01T00:00:00Z",
		},
		{
			NameWithOwner:  "owner/beta",
			StargazerCount: 30,
			PushedAt:       "2024-02-01T00:00:00Z",
			Language:       "rust",
			StarredAt:      "",
		},
		{
			NameWithOwner:  "owner/Gamma",
			StargazerCount: 20,
			PushedAt:       "2024-03-01T00:00:00Z",
			Language:       "",
			StarredAt:      "2024-03-01T00:00:00Z",
		},
	}
	tests := []struct {
		name    string
		onLists bool
		listKey sortListsKey
		repoKey sortReposKey
		want    []string
	}{
		{
			name:    "list name ascending, case-insensitive",
			onLists: true,
			listKey: sortListsName,
			want:    []string{"Alpha", "beta", "zeta"},
		},
		{
			name:    "list repo count descending",
			onLists: true,
			listKey: sortListsRepos,
			want:    []string{"Alpha", "zeta", "beta"},
		},
		{
			name:    "repo stars descending",
			onLists: false,
			repoKey: sortReposStars,
			want:    []string{"owner/zeta", "owner/beta", "owner/Gamma", "owner/Alpha"},
		},
		{
			name:    "repo pushed-at descending",
			onLists: false,
			repoKey: sortReposPushed,
			want:    []string{"owner/Alpha", "owner/Gamma", "owner/beta", "owner/zeta"},
		},
		{
			name:    "repo language ascending with empty last, case-folded ties by name",
			onLists: false,
			repoKey: sortReposLanguage,
			want:    []string{"owner/Alpha", "owner/beta", "owner/zeta", "owner/Gamma"},
		},
		{
			name:    "repo starred-at descending with empty last",
			onLists: false,
			repoKey: sortReposStarredAt,
			want:    []string{"owner/Alpha", "owner/Gamma", "owner/zeta", "owner/beta"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			if tt.onLists {
				sorted := append([]domain.StarList(nil), lists...)
				sortStarLists(sorted, tt.listKey)
				for _, l := range sorted {
					got = append(got, l.Name)
				}
			} else {
				sorted := append([]domain.Repository(nil), repos...)
				sortRepos(sorted, tt.repoKey)
				for _, r := range sorted {
					got = append(got, r.NameWithOwner)
				}
			}
			if len(got) != len(tt.want) {
				t.Fatalf("sorted %d items, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("rank %d = %q, want %q (full order: %v)", i, got[i], tt.want[i], got)
				}
			}
		})
	}
}
