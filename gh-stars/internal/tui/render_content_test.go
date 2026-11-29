package tui

import (
	"errors"
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// TestHelpModalRendersAllBindings drives the help view from keys.helpGroups
// so blanking or removing any binding's help text fails the test, and pins the
// two-column action layout (Navigation omitted, Global + Lists & Repos shown).
func TestHelpModalRendersAllBindings(t *testing.T) {
	t.Parallel()
	mo := newHelpModal()
	mo.scrollOffset = 0

	view := mo.view(fixedTestNow())

	if strings.Contains(view, "Navigation") {
		t.Errorf("help modal should omit Navigation column; got:\n%s", view)
	}
	for _, heading := range []string{"Global", "Lists & Repos"} {
		if !strings.Contains(view, heading) {
			t.Errorf("help modal missing column header %q; got:\n%s", heading, view)
		}
	}
	for _, group := range keys.helpGroups() {
		for _, binding := range group.Bindings {
			help := binding.Help()
			if help.Desc == "" {
				t.Errorf("binding %q has an empty help description", help.Key)
				continue
			}
			if !strings.Contains(view, help.Key) {
				t.Errorf("help modal missing key %q; got:\n%s", help.Key, view)
			}
			if !strings.Contains(view, help.Desc) {
				t.Errorf("help modal missing description %q; got:\n%s", help.Desc, view)
			}
		}
	}
}

// TestErrorRendersInPane pins the failed-lists-load treatment: the error
// renders inside the list pane with the refresh recovery key, and the frame
// (header, repo pane, footer) stays alive around it.
func TestErrorRendersInPane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m.err = errors.New("api error")
	m.listsLoading = false
	m.width = 80
	m.height = 24

	view := stripANSI(m.renderContent())
	if !strings.Contains(view, "error: api error") {
		t.Errorf("error view = %q, want in-pane 'error: api error'", view)
	}
	if !strings.Contains(view, "ctrl+r retry") {
		t.Errorf("error view = %q, want the recovery hint", view)
	}
	// The frame survives: no full-screen error takeover.
	if !strings.Contains(view, "gh stars") {
		t.Errorf("error view = %q, want the header alive", view)
	}
	if !strings.Contains(view, "ctrl+q quit") {
		t.Errorf("error view = %q, want the footer alive", view)
	}
	if strings.Contains(view, "Press q to quit") {
		t.Errorf("error view = %q, the full-screen error copy is gone", view)
	}
}

// TestLoadingRendersInView verifies the loading state renders without crash.
func TestLoadingRendersInView(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)
	m.listsLoading = true
	m.width = 80
	m.height = 24

	view := m.renderContent()
	if !strings.Contains(view, "loading ") {
		t.Errorf("loading view = %q, want to contain 'loading '", view)
	}
	// The loading line sits at column zero, aligned with the pane's other
	// state lines rather than the row gutter.
	if strings.Contains(view, "  loading") {
		t.Errorf("loading view = %q, no leading gutter spaces", view)
	}
	// The title stays bare while loading: no count claiming zero lists.
	if strings.Contains(stripANSI(view), "Lists (0)") {
		t.Errorf("loading view = %q, title must not claim a count", view)
	}
}

func TestLoadingRendersInsidePane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m.focusedList = &m.lists[0]
	// Mark the focused list's cache entry as loading to simulate repo fetch in flight.
	m.preloader.cache[m.focusedList.ID] = &repoCacheEntry{
		state: repoCacheLoading,
	}
	m.width = 120
	m.height = 24

	content := m.renderContent()
	if content == "Loading..." {
		t.Error("renderContent returned bare Loading... -- pane-local spinner not active")
	}
	// The list pane content (at least one list name) should be visible.
	if !strings.Contains(content, svc.lists[0].Name) {
		t.Errorf("list pane not rendered during repo load; content:\n%s", content)
	}
}

func TestEagerInitialLoad(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)

	next, cmd := m.Update(listsLoadedMsg{lists: svc.lists})
	m2 := next.(model)

	if m2.focusedList == nil {
		t.Error("focusedList should be non-nil after eager initial load")
	}
	if m2.repoCursor != 0 {
		t.Errorf("repoCursor = %d, want 0", m2.repoCursor)
	}
	if m2.repoOffset != 0 {
		t.Errorf("repoOffset = %d, want 0", m2.repoOffset)
	}
	if m2.selected != nil {
		t.Errorf("selected should be nil after eager load, got %v", m2.selected)
	}
	if cmd == nil {
		t.Error("returned cmd should be non-nil (repo load command expected)")
	}
}

// TestHalfWidthLayoutShowsStarsHidesLanguage pins the column ladder at the
// default width: the 80-column repo pane shows star counts (the pane is a
// star-list manager's primary datum) while language stays hidden, and the
// name column keeps its floor budget.
func TestHalfWidthLayoutShowsStarsHidesLanguage(t *testing.T) {
	t.Parallel()
	repos := []domain.Repository{
		{
			ID:             "R_1",
			NameWithOwner:  "solidjs/solid-start",
			StargazerCount: 2900,
			Language:       "HTML",
		},
	}
	svc := &fakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "Webdev", RepoCount: 30}},
		repos: repos,
	}
	m := newTestModel(svc)
	m.width = 80
	m.height = 20
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m = updateWithMsg(m, reposLoadedMsg{repos: repos, listID: "UL_1"})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	rendered := m.renderContent()
	plain := stripANSI(rendered)

	if !strings.Contains(plain, "solidjs/solid-start") {
		t.Fatalf("half-width layout should keep repo name visible; got:\n%s", rendered)
	}
	if !strings.Contains(rendered, starGlyph) {
		t.Fatalf("80-column repo pane should show stars; got:\n%s", rendered)
	}
	if strings.Contains(plain, "HTML") {
		t.Fatalf("80-column repo pane should hide language; got:\n%s", rendered)
	}
	// Structural layout rules at width 80: two panes whose widths plus the
	// 3-column separator gutter fill the terminal exactly.
	g := calcPaneGeometry(80)
	if g.singlePane {
		t.Fatalf("width 80 should render both panes, got singlePane")
	}
	if got := g.leftWidth + 3 + g.detailWidth; got != 80 {
		t.Fatalf("leftWidth+3+detailWidth = %d, want 80", got)
	}
	// Stars shown, language hidden, and the name column never drops below
	// its floor.
	layout := calcRepoFieldLayout(g.detailWidth, false)
	if !layout.showStars || layout.showLang {
		t.Fatalf("80-column layout = %+v, want stars without language", layout)
	}
	if layout.nameAvail < repoMinNameWithUX {
		t.Fatalf("name column = %d, want >= %d", layout.nameAvail, repoMinNameWithUX)
	}
	if layout.nameAvail < lipgloss.Width("solidjs/solid-start") {
		t.Fatalf(
			"name column = %d, want >= %d for the fixture name",
			layout.nameAvail,
			lipgloss.Width("solidjs/solid-start"),
		)
	}
}

func TestNarrowLayoutRendersOnlyActivePane(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m.width = 71
	m.height = 20
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: svc.lists[0].ID})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	repoView := stripANSI(m.renderContent())
	if !strings.Contains(repoView, "Repos (2)") {
		t.Fatalf("repo-only narrow view missing repo pane; got:\n%s", repoView)
	}
	if strings.Contains(repoView, "Lists (") {
		t.Fatalf("repo-only narrow view should not render list pane; got:\n%s", repoView)
	}
	if strings.Contains(repoView, tuikit.PaneSeparatorGlyph) {
		t.Fatalf("single-pane narrow view should not render separator; got:\n%s", repoView)
	}

	m.activePane = paneList
	listView := stripANSI(m.renderContent())
	if !strings.Contains(listView, "Lists (4)") {
		t.Fatalf("list-only narrow view missing list pane; got:\n%s", listView)
	}
	if strings.Contains(listView, "Repos (") {
		t.Fatalf("list-only narrow view should not render repo pane; got:\n%s", listView)
	}
}

// TestTerminalFloor pins the shared 40x20 floor: 40x20 renders the normal
// frame, 39x19 renders only the notice.
func TestTerminalFloor(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	cases := []struct {
		name          string
		width, height int
		wantNotice    bool
	}{
		{"40x20 fits", 40, 20, false},
		{"39x19 is too small", 39, 19, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := newTestModel(svc)
			m.width, m.height = tc.width, tc.height
			m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})

			view := stripANSI(m.renderContent())
			got := strings.Contains(view, "terminal too small (needs 40x20)")
			if got != tc.wantNotice {
				t.Fatalf("too-small notice = %v, want %v; view:\n%s", got, tc.wantNotice, view)
			}
			if !tc.wantNotice && !strings.Contains(view, "Lists (") {
				t.Fatalf("40x20 frame missing the list pane; view:\n%s", view)
			}
		})
	}
}

// TestTwoPaneSeparatorDrawsLine pins the pane separator as a drawn vertical
// line running the full content height between the two panes.
func TestTwoPaneSeparatorDrawsLine(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m.width = 80
	m.height = 24
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: svc.lists[0].ID})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	frame := stripANSI(m.renderContent())
	contentH := m.height - 2
	if got := strings.Count(frame, tuikit.PaneSeparatorGlyph); got != contentH {
		t.Fatalf("separator glyph count = %d, want %d (one per content row); frame:\n%s",
			got, contentH, frame)
	}
}
