package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestPreviewNavigationScrollsPreview(t *testing.T) {
	m := newLoadedModel(t, rWheelService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("right"))
	if m.focus != paneDetail {
		t.Fatalf("focus = %v", m.focus)
	}
	body := m.previewBodyHeight()
	m = updateWithMsg(t, m, keyMsg("down"))
	if m.previewOffset != 1 || m.listCursor != 0 {
		t.Fatalf("down: offset=%d cursor=%d", m.previewOffset, m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("j"))
	m = updateWithMsg(t, m, keyMsg("pgdown"))
	if m.previewOffset != 2+max(1, body-1) || m.listCursor != 0 {
		t.Fatalf("pgdown: offset=%d", m.previewOffset)
	}
	detail, _ := m.focusedDetail()
	maxOff := max(0, len(detail.RootEntries)-body)
	m = updateWithMsg(t, m, keyMsg("end"))
	if m.previewOffset != maxOff {
		t.Fatalf("end: offset=%d want %d", m.previewOffset, maxOff)
	}
	m = updateWithMsg(t, m, keyMsg("up"))
	if m.previewOffset != maxOff-1 {
		t.Fatalf("up: offset=%d", m.previewOffset)
	}
	m = updateWithMsg(t, m, keyMsg("home"))
	m = updateWithMsg(t, m, keyMsg("k"))
	if m.previewOffset != 0 {
		t.Fatalf("home/k: offset=%d", m.previewOffset)
	}
}

func TestFilterBringsSurvivingSelectionIntoView(t *testing.T) {
	svc := &fakeTUIService{details: map[string]domain.RepoDetail{}}
	for i := range 200 {
		full := fmt.Sprintf("alice/repo-%03d", i)
		vis := "public"
		if i < 5 {
			vis = "private"
		}
		svc.repos = append(svc.repos, domain.RepoRow{
			ID: int64(i), Owner: "alice", Name: full, FullName: full + string(rune('a'+i%26)),
			Visibility: vis, PushedAt: fixedTestNow(), HTMLURL: "https://example.com",
		})
	}
	m := newLoadedModel(t, svc, 40, 20)
	for range 8 {
		m = updateWithMsg(t, m, keyMsg("down"))
	}
	if m.listCursor != 8 {
		t.Fatalf("cursor = %d", m.listCursor)
	}
	m = updateWithMsg(t, m, keyMsg("f"))
	if m.filterMode != app.FilterPublic {
		t.Fatalf("filter = %v", m.filterMode)
	}
	rows := m.layout().rows
	if m.listCursor != 3 {
		t.Fatalf("cursor after filter = %d, want 3", m.listCursor)
	}
	if m.listOffset > m.listCursor || m.listCursor >= m.listOffset+rows {
		t.Fatalf("cursor %d not visible in offset %d rows %d", m.listCursor, m.listOffset, rows)
	}
}

func TestHeaderClickFlipsOrderAndUpdatedHeader(t *testing.T) {
	f := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	first := func() string {
		r, _ := f.m.focusedRepo()
		r2 := f.m.filtered[0]
		_ = r
		return r2.Name
	}
	if got := first(); got != "alpha-cli" {
		t.Fatalf("initial first = %q", got)
	}
	f.click("sort:0") // Pushed, currently desc
	if got := first(); got != "gamma-fork" {
		t.Fatalf("after first click first = %q, want ascending gamma-fork", got)
	}
	if line := strings.Split(stripFrame(f.view()), "\n")[2]; !strings.Contains(line, "Pushed \u25b4") {
		t.Errorf("header = %q", line)
	}
	f.click("sort:0")
	if got := first(); got != "alpha-cli" {
		t.Fatalf("after second click first = %q, want alpha-cli", got)
	}
	if line := strings.Split(stripFrame(f.view()), "\n")[2]; !strings.Contains(line, "Pushed \u25be") {
		t.Errorf("header = %q", line)
	}

	f2 := newFixture(t, sampleRepoService(), 120, 30, lightColors)
	f2.keys("s") // pushed -> updated
	line := strings.Split(stripFrame(f2.view()), "\n")[2]
	if !strings.Contains(line, "Updated \u25be") || strings.Contains(line, "Pushed") {
		t.Fatalf("updated header = %q", line)
	}
	if !strings.Contains(stripFrame(f2.view()), "3h ago") {
		t.Error("updated sort does not show updated ages")
	}
}

func TestRefreshFailureKeepsRowsAndSaysWhy(t *testing.T) {
	svc := sampleRepoService()
	m := newLoadedModel(t, svc, 80, 24)
	svc.listErr = errors.New("offline")
	m = updateWithMsg(t, m, keyMsg("ctrl+r"))
	if !m.statusIsErr || m.statusMsg != "Could not refresh: offline" {
		t.Fatalf("status = %q (err=%v)", m.statusMsg, m.statusIsErr)
	}
	if len(m.repos) != 3 || len(m.filtered) != 3 {
		t.Fatalf("rows lost: repos=%d filtered=%d", len(m.repos), len(m.filtered))
	}
	if got := stripFrame(m.View().Content); !strings.Contains(got, "alpha-cli") {
		t.Errorf("rows not on screen:\n%s", got)
	}
}

type rSnapshot struct {
	focus        pane
	filterMode   app.FilterMode
	sortKey      sortKey
	sortDesc     bool
	value        string
	searchActive bool
	modal        *modal
	status       string
	statusErr    bool
	filtered     int
	cursor       int
	opening      bool
	loading      bool
	preview      int
}

func rSnap(m model) rSnapshot {
	return rSnapshot{
		focus: m.focus, filterMode: m.filterMode, sortKey: m.sortKey, sortDesc: m.sortDesc,
		value: m.input.Value(), searchActive: m.searchActive(), modal: m.modal,
		status: m.statusMsg, statusErr: m.statusIsErr, filtered: len(m.filtered),
		cursor: m.listCursor, opening: m.opening, loading: m.loading, preview: m.previewOffset,
	}
}

func (s rSnapshot) changed(after rSnapshot, cmd tea.Cmd, callsBefore, callsAfter int) bool {
	if cmd != nil || callsBefore != callsAfter {
		return true
	}
	return s != after
}

func rFooterZones(m model) map[string]int {
	zones := map[string]int{}
	f := m.frame()
	for x := range m.w {
		z := f.Hit(x, m.h-1)
		if strings.HasPrefix(z, "cmd:") {
			if _, ok := zones[z]; !ok {
				zones[z] = x
			}
		}
	}
	return zones
}

func TestEveryFooterHintIsClickable(t *testing.T) {
	tests := []struct {
		name  string
		svc   func() *fakeTUIService
		setup string
	}{
		{"list", sampleRepoService, ""},
		{"details", sampleRepoService, "right"},
		{"search", sampleRepoService, "/"},
		{"empty", func() *fakeTUIService { return &fakeTUIService{} }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newLoadedModel(t, tt.svc(), 120, 30)
			if tt.setup != "" {
				m = updateWithMsg(t, m, keyMsg(tt.setup))
			}
			zones := rFooterZones(m)
			if len(zones) == 0 {
				t.Fatal("no footer hint zones found")
			}
			for zone, x := range zones {
				svc2 := tt.svc()
				m2 := newLoadedModel(t, svc2, 120, 30)
				if tt.setup != "" {
					m2 = updateWithMsg(t, m2, keyMsg(tt.setup))
				}
				callsBefore := svc2.listCalls
				before := rSnap(m2)
				next, cmd := m2.Update(tea.MouseClickMsg{X: x, Y: m2.h - 1, Button: tea.MouseLeft})
				after := next.(model)
				after = drainLoadCmds(t, after, cmd)
				if !before.changed(rSnap(after), cmd, callsBefore, svc2.listCalls) {
					t.Errorf("footer hint %q did nothing", zone)
				}
			}
		})
	}
}

func TestREADMEIsNeverInlinedAndSearchTail(t *testing.T) {
	m := newLoadedModel(t, sampleRepoService(), 80, 24)
	if got := stripFrame(m.View().Content); strings.Contains(got, "Usage instructions.") {
		t.Errorf("README content inlined:\n%s", got)
	}
	m = newLoadedModel(t, sampleRepoService(), 80, 24)
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, r := range "prefix-" + strings.Repeat("x", 80) + "-tail" {
		m = updateWithMsg(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	firstLine, _, _ := strings.Cut(strings.TrimSuffix(stripFrame(m.View().Content), "\n"), "\n")
	if !strings.Contains(firstLine, "-tail") {
		t.Errorf("search field lost its tail: %q", firstLine)
	}
}

func TestModalSurvivesResize(t *testing.T) {
	m := newLoadedModel(t, sampleRepoService(), 80, 24)
	m = updateWithMsg(t, m, keyMsg("p"))
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 39, Height: 19})
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.modal == nil {
		t.Fatal("modal closed by resize")
	}
}

func TestStaleResponsesAreDropped(t *testing.T) {
	svc := sampleRepoService()
	m := newLoadedModel(t, svc, 100, 24)
	oldListSeq := m.listSeq
	oldDetailSeq := m.detailSeq["alice/alpha-cli"]
	oldDetail := m.detailCache["alice/alpha-cli"]

	next, _ := m.Update(keyMsg("ctrl+r"))
	m = next.(model)
	stale := sampleRepoService().repos
	ghost := stale[0]
	ghost.ID = 999
	ghost.Name = "ghost"
	ghost.FullName = "alice/ghost"
	stale = append(stale, ghost)
	m2 := updateWithMsg(t, m, reposLoadedMsg{seq: oldListSeq, repos: stale})
	for _, r := range m2.repos {
		if r.FullName == "alice/ghost" {
			t.Fatal("stale list answer replaced newer rows")
		}
	}
	staleDetail := oldDetail
	staleDetail.RootEntries = append([]domain.RootEntry(nil), oldDetail.RootEntries...)
	staleDetail.RootEntries[0].Name = "old-dir"
	m3 := updateWithMsg(t, m2, repoDetailLoadedMsg{seq: oldDetailSeq, fullName: "alice/alpha-cli", detail: staleDetail})
	if d, ok := m3.detailCache["alice/alpha-cli"]; ok {
		for _, e := range d.RootEntries {
			if e.Name == "old-dir" {
				t.Fatal("stale detail answer filled the cache")
			}
		}
	}
	m4 := updateWithMsg(
		t,
		m2,
		repoDetailLoadedMsg{seq: oldDetailSeq - 1, fullName: "alice/alpha-cli", err: errors.New("old error")},
	)
	if m4.detailErr["alice/alpha-cli"] != nil {
		t.Fatal("stale detail error was recorded")
	}
}

func TestSpinnerTickAdvances(t *testing.T) {
	m := newModel(t.Context(), sampleRepoService(), Options{Tick: noTick, Colors: lightColors})
	if !m.anySpinnerActive() {
		t.Fatal("loading spinner should be active")
	}
	before := m.spin.View()
	next, cmd := m.Update(spinner.TickMsg{})
	after := next.(model)
	if cmd == nil || after.spin.View() == before {
		t.Fatalf("spinner did not advance: before=%q after=%q cmd=%v", before, after.spin.View(), cmd)
	}
}
