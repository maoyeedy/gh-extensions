package tui

import (
	"strings"
	"testing"
	"time"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// TestFooterTwoZoneAndWidth pins the split footer contract: shared global
// hints sit flush-left in fixed positions, pane-specific hints append to the
// left zone, and "? help  ctrl+q quit" stays flush-right at terminal width.
// enter and ctrl+r never appear in the footer.
func TestFooterTwoZoneAndWidth(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()

	cases := []struct {
		name      string
		pane      pane
		selected  map[string]struct{}
		width     int
		wantLeft  string
		wantRight string
	}{
		{
			name:      "list pane wide keeps all left hints and flush-right tail",
			pane:      paneList,
			width:     100,
			wantLeft:  "/ search  ctrl+y copy  ctrl+d delete  s sort  p details",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name:      "repo pane wide appends space select while keeping left prefix fixed",
			pane:      paneDetail,
			width:     100,
			wantLeft:  "/ search  ctrl+y copy  ctrl+d delete  s sort  p details  space select",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name: "repo pane with selection replaces space select with esc clear",
			pane: paneDetail,
			selected: map[string]struct{}{
				svc.repos[0].NameWithOwner: {},
			},
			width:     100,
			wantLeft:  "/ search  ctrl+y copy  ctrl+d delete  s sort  p details  esc clear",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name:      "repo pane 80 drops pane-specific select before shared core",
			pane:      paneDetail,
			width:     80,
			wantLeft:  "/ search  ctrl+y copy  ctrl+d delete  s sort  p details",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name:      "60 drops repo-local keys",
			pane:      paneList,
			width:     60,
			wantLeft:  "/ search  ctrl+y copy  ctrl+d delete",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name:      "40 keeps search only",
			pane:      paneList,
			width:     40,
			wantLeft:  "/ search",
			wantRight: "? help  ctrl+q quit",
		},
		{
			name:      "20 drops to pinned tail only",
			pane:      paneList,
			width:     20,
			wantLeft:  "",
			wantRight: "? help  ctrl+q quit",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newLoadedModel(t, svc)
			m.activePane = tc.pane
			m.selected = tc.selected

			got := stripANSI(renderFooter(
				m.activePane,
				m.listSearchActive,
				m.repoSearchActive,
				m.selected,
				m.statusMsg,
				m.statusIsErr,
				m.statusExpiry,
				fixedTestNow(),
				tc.width,
			))
			if strings.Contains(got, "enter") {
				t.Errorf("footer must never hint enter; got %q", got)
			}
			if strings.Contains(got, "ctrl+r") {
				t.Errorf("footer must not hint secondary key ctrl+r; got %q", got)
			}
			if tc.wantLeft == "" {
				if got != tc.wantRight {
					t.Errorf("footer = %q, want %q", got, tc.wantRight)
				}
				return
			}
			if w := lipgloss.Width(got); w != tc.width {
				t.Errorf("footer width = %d, want %d (%q)", w, tc.width, got)
			}
			if !strings.HasPrefix(got, tc.wantLeft+"  ") {
				t.Errorf("footer = %q, want prefix %q", got, tc.wantLeft)
			}
			if !strings.HasSuffix(got, "  "+tc.wantRight) {
				t.Errorf("footer = %q, want flush-right suffix %q", got, tc.wantRight)
			}
		})
	}
}

// TestFooterSearchHints pins the search-mode footer: the keys that operate
// the search stay at any width, navigate drops first.
func TestFooterSearchHints(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.activePane = paneDetail
	m.repoSearchActive = true

	cases := []struct {
		name  string
		width int
		want  string
	}{
		{"80 keeps navigation", 80, "esc clear  enter done  up/down navigate"},
		{"30 keeps the search keys", 30, "esc clear  enter done"},
	}
	for _, tc := range cases {
		footer := renderFooter(
			m.activePane,
			m.listSearchActive,
			m.repoSearchActive,
			m.selected,
			m.statusMsg,
			m.statusIsErr,
			m.statusExpiry,
			fixedTestNow(),
			tc.width,
		)
		if got := stripANSI(footer); got != tc.want {
			t.Errorf("%s: footer = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestFooterStatusToast pins the success toast: a check-mark prefix so the
// kind survives NO_COLOR, and truncation to the terminal width.
func TestFooterStatusToast(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.statusMsg = "2 repos removed from ai-agents."
	m.statusExpiry = fixedTestNow().Add(2 * time.Second)

	footer := renderFooter(
		m.activePane,
		m.listSearchActive,
		m.repoSearchActive,
		m.selected,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		fixedTestNow(),
		80,
	)
	if got := stripANSI(footer); !strings.HasPrefix(got, tuikit.CheckGlyph+" 2 repos removed from ai-agents.") ||
		!strings.HasSuffix(got, "? help  ctrl+q quit") {
		t.Errorf("toast = %q, want message plus pinned right hints", got)
	}

	m.statusMsg = "0123456789012345678901234567890123456789"
	footer = renderFooter(
		m.activePane,
		m.listSearchActive,
		m.repoSearchActive,
		m.selected,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		fixedTestNow(),
		20,
	)
	if want := tuikit.CheckGlyph + " 012345678901234..."; stripANSI(footer) != want {
		t.Errorf("truncated toast = %q, want %q", stripANSI(footer), want)
	}
}

// TestFooterErrorToast pins the failure toast: an "error:" prefix instead of
// the check mark, so a failed mutation never reads as success under NO_COLOR.
func TestFooterErrorToast(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.statusMsg = "2 repos removed, 1 failed (a/b)"
	m.statusIsErr = true
	m.statusExpiry = fixedTestNow().Add(4 * time.Second)

	footer := stripANSI(renderFooter(
		m.activePane,
		m.listSearchActive,
		m.repoSearchActive,
		m.selected,
		m.statusMsg,
		m.statusIsErr,
		m.statusExpiry,
		fixedTestNow(),
		80,
	))
	if !strings.HasPrefix(footer, "error: 2 repos removed, 1 failed (a/b)") ||
		!strings.HasSuffix(footer, "? help  ctrl+q quit") {
		t.Errorf("error toast = %q, want message plus pinned right hints", footer)
	}
	if strings.Contains(footer, tuikit.CheckGlyph) {
		t.Errorf("error toast = %q, must not carry the success check mark", footer)
	}
}

// TestHeaderBreadcrumbAndWidth pins the header as a breadcrumb: app name
// always present, sort state absent (it lives in pane titles), and the
// rendered width never exceeds the terminal.
func TestHeaderBreadcrumbAndWidth(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)
	m.height = 24
	// Give it a very long focused list name.
	longName := "this-is-a-very-long-list-name-that-exceeds-the-terminal-width"
	fl := domain.StarList{ID: "UL_1", Name: longName, RepoCount: 5}
	m.lists = []domain.StarList{fl}
	m.focusedList = &m.lists[0]
	// Non-default sort must not leak into the breadcrumb.
	m.sortLists = sortListsName

	m.width = 60
	header := m.renderHeader()

	// App name must always be present.
	if !strings.Contains(header, "gh stars") {
		t.Errorf("header must contain 'gh stars'; got: %s", header)
	}
	// Sort state lives in pane titles, never in the breadcrumb.
	if strings.Contains(header, "sort:") {
		t.Errorf("header is a breadcrumb; sort state must stay in pane titles; got: %s", header)
	}
	// Visible width of the rendered header must not exceed m.width.
	if visW := lipgloss.Width(header); visW > m.width {
		t.Errorf("header visible width %d exceeds terminal width %d", visW, m.width)
	}

	for _, width := range []int{4, 12, 20} {
		m.width = width
		header = m.renderHeader()
		if visW := lipgloss.Width(header); visW > width {
			t.Errorf("header visible width %d exceeds terminal width %d: %q", visW, width, header)
		}
	}
}

// TestSortChip pins the pane-title sort indicator: each non-default sort key
// maps to its chip label, and the GitHub default renders none.
func TestSortChip(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())

	cases := []struct {
		pane pane
		list sortListsKey
		repo sortReposKey
		want string
	}{
		{paneList, sortListsGitHub, sortReposGitHub, ""},
		{paneList, sortListsName, sortReposGitHub, "sort: name"},
		{paneList, sortListsRepos, sortReposGitHub, "sort: repos"},
		{paneList, sortListsAdded, sortReposGitHub, "sort: added"},
		{paneDetail, sortListsGitHub, sortReposGitHub, ""},
		{paneDetail, sortListsGitHub, sortReposStars, "sort: stars"},
		{paneDetail, sortListsGitHub, sortReposPushed, "sort: pushed"},
		{paneDetail, sortListsGitHub, sortReposLanguage, "sort: language"},
		{paneDetail, sortListsGitHub, sortReposStarredAt, "sort: starred"},
	}
	for _, tc := range cases {
		m.sortLists = tc.list
		m.sortRepos = tc.repo
		if got := m.sortChip(tc.pane); got != tc.want {
			t.Errorf("sortChip(pane %d, lists %d, repos %d) = %q, want %q",
				tc.pane, tc.list, tc.repo, got, tc.want)
		}
	}
}

// TestPaneTitleSortChipPlacement pins the title row's right-aligned chip,
// its fallback, and the count gating: the chip drops when title and chip
// cannot share the row, and the count is suppressed when the pane has no
// data to count.
func TestPaneTitleSortChipPlacement(t *testing.T) {
	t.Parallel()

	// The chip sits right of the title, padded to the pane width.
	got := paneTitle("Repos", 8, true, 23, true, "sort: stars")
	if want := tuikit.FocusGlyph + " Repos (8) sort: stars"; stripANSI(got) != want {
		t.Errorf("title with chip = %q, want %q", stripANSI(got), want)
	}
	// A chip that cannot fit beside the title is dropped; the row pads on.
	got = paneTitle("Lists", 6, true, 14, true, "sort: added")
	if want := tuikit.FocusGlyph + " Lists (6)   "; stripANSI(got) != want {
		t.Errorf("title without room for chip = %q, want %q", stripANSI(got), want)
	}
	// Without a chip the row still fills the pane width.
	got = paneTitle("Lists", 6, true, 40, false, "")
	if w := lipgloss.Width(got); w != 40 {
		t.Errorf("title without chip has width %d, want 40 (%q)", w, got)
	}
	// While the pane has no data (loading, error) the title stays bare --
	// no count claiming an empty pane.
	got = paneTitle("Lists", 0, false, 20, true, "")
	if want := tuikit.FocusGlyph + " Lists             "; stripANSI(got) != want {
		t.Errorf("bare title = %q, want %q", stripANSI(got), want)
	}
}
