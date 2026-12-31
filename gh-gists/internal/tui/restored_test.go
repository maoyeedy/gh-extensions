package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

func TestPreviewNavigationScrollsPreview(t *testing.T) {
	m := newLoadedModel(t, gWheelService(), 100, 24)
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
	m = updateWithMsg(t, m, keyMsg("end"))
	maxOff := max(0, len(m.previewCodeLines(m.detailWidth()))-body)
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
	svc := &fakeTUIService{}
	for i := range 200 {
		id := fmt.Sprintf("g%03d", i)
		g := domain.GistRow{
			ID: id, Public: i >= 5, FileCount: 1, PrimaryFilename: id + ".txt",
			Files:     []domain.GistFile{{Filename: id + ".txt", Size: 10}},
			UpdatedAt: fixedTestNow(), HTMLURL: "https://gist.github.com/" + id,
		}
		svc.gists = append(svc.gists, g)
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
	rows := m.layout().Rows
	if m.listCursor != 3 {
		t.Fatalf("cursor after filter = %d, want 3", m.listCursor)
	}
	if m.listOffset > m.listCursor || m.listCursor >= m.listOffset+rows {
		t.Fatalf("cursor %d not visible in offset %d rows %d", m.listCursor, m.listOffset, rows)
	}
}

func TestRefreshFailureKeepsRowsAndSaysWhy(t *testing.T) {
	svc := sampleGistService()
	m := newLoadedModel(t, svc, 80, 24)
	svc.listErr = errors.New("offline")
	m = updateWithMsg(t, m, keyMsg("ctrl+r"))
	if !m.statusIsErr || m.statusMsg != "Could not refresh: offline" {
		t.Fatalf("status = %q (err=%v)", m.statusMsg, m.statusIsErr)
	}
	if len(m.gists) != 3 || len(m.filtered) != 3 {
		t.Fatalf("rows lost on refresh failure: gists=%d filtered=%d", len(m.gists), len(m.filtered))
	}
	if got := stripFrame(m.View().Content); !strings.Contains(got, "alpha.go") {
		t.Errorf("rows not on screen:\n%s", got)
	}
}

func TestDeleteWithFailedReloadLeavesList(t *testing.T) {
	svc := sampleGistService()
	m := newLoadedModel(t, svc, 80, 24)
	svc.listErr = errors.New("offline")
	m = updateWithMsg(t, m, keyMsg("ctrl+d"))
	m = updateWithMsg(t, m, keyMsg("y"))
	for _, g := range m.gists {
		if g.ID == "g1" {
			t.Fatalf("deleted gist still in memory: %+v", m.gists)
		}
	}
	for _, g := range m.filtered {
		if g.ID == "g1" {
			t.Fatalf("deleted gist still in list")
		}
	}
	if !m.statusIsErr || m.statusMsg != "Could not refresh: offline" {
		t.Fatalf("status = %q (err=%v)", m.statusMsg, m.statusIsErr)
	}
}

func gFooterZones(m model) map[string]int {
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

type gSnapshot struct {
	focus        pane
	filterMode   app.FilterMode
	value        string
	searchActive bool
	modal        *modal
	status       string
	statusErr    bool
	selected     int
	filtered     int
	cursor       int
	opening      bool
	loading      bool
	deleting     bool
	preview      int
}

func gSnap(m model) gSnapshot {
	return gSnapshot{
		focus: m.focus, filterMode: m.filterMode, value: m.input.Value(),
		searchActive: m.searchActive(), modal: m.modal, status: m.statusMsg,
		statusErr: m.statusIsErr, selected: len(m.selected), filtered: len(m.filtered),
		cursor: m.listCursor, opening: m.opening, loading: m.loading,
		deleting: m.deleting, preview: m.previewOffset,
	}
}

func (s gSnapshot) changed(after gSnapshot, cmd tea.Cmd, callsBefore, callsAfter int) bool {
	if cmd != nil || callsBefore != callsAfter {
		return true
	}
	return s != after
}

func TestEveryFooterHintIsClickable(t *testing.T) {
	tests := []struct {
		name  string
		svc   func() *fakeTUIService
		setup string
	}{
		{"list", sampleGistService, ""},
		{"details", sampleGistService, "right"},
		{"selection", sampleGistService, "space"},
		{"search", sampleGistService, "/"},
		{"empty", func() *fakeTUIService { return &fakeTUIService{} }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := tt.svc()
			m := newLoadedModel(t, svc, 120, 30)
			if tt.setup != "" {
				m = updateWithMsg(t, m, keyMsg(tt.setup))
			}
			zones := gFooterZones(m)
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
				before := gSnap(m2)
				next, cmd := m2.Update(tea.MouseClickMsg{X: x, Y: m2.h - 1, Button: tea.MouseLeft})
				after := next.(model)
				after = drainLoadCmds(t, after, cmd)
				if !before.changed(gSnap(after), cmd, callsBefore, svc2.listCalls) {
					t.Errorf("footer hint %q did nothing", zone)
				}
			}
		})
	}
}

func TestPreviewCacheSingleFileAndTail(t *testing.T) {
	m := newLoadedModel(t, sampleGistService(), 80, 24)
	g, _ := m.focusedGist()
	w := m.detailWidth()
	first := m.previewCodeLines(w)
	if len(first) == 0 {
		t.Fatal("multi-file preview empty")
	}
	if k := (previewCacheKey{id: g.ID, width: w}); len(m.previewCache[k]) != len(first) {
		t.Fatal("preview not cached")
	}
	changed := sampleGistService().details["g1"]
	changed.Files[0].Content = "changed line\n"
	m.detailCache["g1"] = changed
	m.invalidatePreviewLines("g1")
	if !strings.Contains(strings.Join(m.previewCodeLines(w), "\n"), "changed line") {
		t.Error("cache not invalidated after detail change")
	}

	// single-file gist renders bare, without a section rule
	m = newLoadedModel(t, sampleGistService(), 80, 24)
	m = updateWithMsg(t, m, keyMsg("down"))
	m = updateWithMsg(t, m, keyMsg("down"))
	lines := m.previewCodeLines(m.detailWidth())
	if len(lines) == 0 {
		t.Fatal("single-file preview empty")
	}
	if strings.Contains(stripANSI(lines[0]), "\u2500\u2500") {
		t.Errorf("single file has a section rule: %q", stripANSI(lines[0]))
	}
	g3, _ := m.focusedGist()
	if got := m.gistFacts(g3); !strings.Contains(got, "Public") || !strings.Contains(got, "30 B") {
		t.Errorf("single-file facts = %q", got)
	}

	// a long live query keeps its tail visible in the field
	m = newLoadedModel(t, sampleGistService(), 80, 24)
	m = updateWithMsg(t, m, keyMsg("/"))
	for _, r := range "prefix-" + strings.Repeat("x", 80) + "-tail" {
		m = updateWithMsg(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	firstLine, _, _ := strings.Cut(strings.TrimSuffix(stripFrame(m.View().Content), "\n"), "\n")
	if !strings.Contains(firstLine, "-tail") {
		t.Errorf("search field lost its tail: %q", firstLine)
	}
}

func TestDefaultEditCmdUsesFilenameFlag(t *testing.T) {
	m := newModel(t.Context(), sampleGistService(), Options{})
	cases := []struct {
		id, file string
		want     []string
	}{
		{"g1", "beta.md", []string{"gh", "gist", "edit", "g1", "--filename=beta.md"}},
		{"g1", "", []string{"gh", "gist", "edit", "g1"}},
		{"g1", "-notes.txt", []string{"gh", "gist", "edit", "g1", "--filename=-notes.txt"}},
	}
	for _, tc := range cases {
		cmd := m.editCmd(tc.id, tc.file)
		if !slices.Equal(cmd.Args, tc.want) {
			t.Errorf("args = %q, want %q", cmd.Args, tc.want)
		}
		if cmd.Stdin != nil || cmd.Stdout != nil || cmd.Stderr != nil {
			t.Error("stdio must stay nil for tea.ExecProcess")
		}
	}
}

func TestBulkDeletePartialFailure(t *testing.T) {
	svc := sampleGistService()
	svc.deleteErrs = map[string]error{"g2": errors.New("forbidden")}
	m := newLoadedModel(t, svc, 100, 24)
	m = updateWithMsg(t, m, keyMsg("down"))
	m = updateWithMsg(t, m, keyMsg("space"))
	m = updateWithMsg(t, m, keyMsg("down"))
	m = updateWithMsg(t, m, keyMsg("space"))
	m = updateWithMsg(t, m, keyMsg("ctrl+d"))
	if m.modal == nil || !strings.Contains(strings.Join(m.modal.confirm.Lines, "\n"), "Delete 2 selected gists?") {
		t.Fatalf("bulk confirm missing: %+v", m.modal)
	}
	m = updateWithMsg(t, m, keyMsg("y"))
	if !slices.Equal(svc.deleted, []string{"g3"}) {
		t.Fatalf("deleted = %v, want [g3]", svc.deleted)
	}
	if _, ok := m.selected["g2"]; !ok {
		t.Error("failed g2 should remain selected")
	}
	if _, ok := m.selected["g3"]; ok {
		t.Error("deleted g3 should leave the selection")
	}
	if !m.statusIsErr || m.statusMsg != "Deleted 1, failed 1 gist(s)." {
		t.Fatalf("status = %q (err=%v)", m.statusMsg, m.statusIsErr)
	}
	for _, g := range m.filtered {
		if g.ID == "g3" {
			t.Error("deleted g3 still listed")
		}
	}
}

func TestModalSurvivesResizeAndQuitKeys(t *testing.T) {
	m := newLoadedModel(t, sampleGistService(), 80, 24)
	m = updateWithMsg(t, m, keyMsg("?"))
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 39, Height: 19})
	m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.modal == nil {
		t.Fatal("modal closed by resize")
	}
	m = newLoadedModel(t, sampleGistService(), 80, 24)
	for _, k := range []string{"q", "tab", "shift+tab"} {
		next, cmd := m.Update(keyMsg(k))
		if cmd != nil || next.(model).focus != m.focus {
			t.Fatalf("%q should be ignored", k)
		}
	}
	_, cmd := m.Update(keyMsg("ctrl+q"))
	if cmd == nil {
		t.Fatal("ctrl+q returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+q did not quit")
	}
	_ = time.Second
	_ = domain.GistRow{}
}

func TestStaleResponsesAreDropped(t *testing.T) {
	svc := sampleGistService()
	m := newLoadedModel(t, svc, 100, 24)
	oldListSeq := m.listSeq
	oldDetailSeq := m.detailSeq["g1"]
	oldDetail := m.detailCache["g1"]

	// Starting a refresh bumps both numbers; an older answer must be ignored.
	next, _ := m.Update(keyMsg("ctrl+r"))
	m = next.(model)
	staleList := sampleGistService().gists
	ghost := staleList[0]
	ghost.ID = "ghost"
	ghost.PrimaryFilename = "ghost.txt"
	staleList = append(staleList, ghost)
	m2 := updateWithMsg(t, m, gistsLoadedMsg{seq: oldListSeq, gists: staleList})
	for _, g := range m2.gists {
		if g.ID == "ghost" {
			t.Fatal("stale list answer replaced newer rows")
		}
	}
	staleDetail := oldDetail
	staleDetail.Files = append([]domain.GistFile(nil), oldDetail.Files...)
	staleDetail.Files[0].Content = "old content\n"
	m3 := updateWithMsg(t, m2, gistDetailLoadedMsg{seq: oldDetailSeq, id: "g1", gist: staleDetail})
	if d, ok := m3.detailCache["g1"]; ok && len(d.Files) > 0 && d.Files[0].Content == "old content\n" {
		t.Fatal("stale detail answer filled the cache")
	}
	m4 := updateWithMsg(t, m2, gistDetailLoadedMsg{seq: oldDetailSeq - 1, id: "g1", err: errors.New("old error")})
	if m4.detailErr["g1"] != nil {
		t.Fatal("stale detail error was recorded")
	}

	// A list answer asked for before a delete must not bring the gist back.
	m = newLoadedModel(t, sampleGistService(), 100, 24)
	beforeDeleteSeq := m.listSeq
	next, _ = m.Update(keyMsg("ctrl+a")) // unbound; keep sequence
	m = next.(model)
	next, _ = m.Update(keyMsg("ctrl+r"))
	m = next.(model) // starts a list request with a newer seq; answer still in flight
	next, _ = m.Update(deleteDoneMsg{deleted: []string{"g1"}})
	m = next.(model)
	oldWithDeleted := sampleGistService().gists
	m = updateWithMsg(t, m, gistsLoadedMsg{seq: beforeDeleteSeq, gists: oldWithDeleted})
	for _, g := range m.gists {
		if g.ID == "g1" {
			t.Fatal("a pre-delete list answer brought the deleted gist back")
		}
	}
}

func TestSecondDeleteWhileRunningIsRefused(t *testing.T) {
	m := newLoadedModel(t, sampleGistService(), 100, 24)
	next, _ := m.Update(keyMsg("ctrl+d"))
	m = next.(model)
	if m.modal == nil {
		t.Fatal("ctrl+d should open the confirm")
	}
	next, cmd := m.Update(keyMsg("y"))
	m = next.(model)
	if !m.deleting || cmd == nil {
		t.Fatalf("first delete did not start: deleting=%v cmd=%v", m.deleting, cmd)
	}
	next, cmd2 := m.Update(keyMsg("ctrl+d"))
	m = next.(model)
	if m.modal != nil || cmd2 != nil {
		t.Fatal("a second delete was allowed while one is running")
	}
	if !m.statusIsErr || !strings.Contains(m.statusMsg, "already") {
		t.Fatalf("no refusal message: %q", m.statusMsg)
	}
}
