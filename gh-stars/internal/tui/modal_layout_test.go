package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestModalTooSmallNotice: below 40x20 the whole frame is replaced by a notice
// naming the size needed, no dialog box renders, and esc still closes the modal.
func TestModalTooSmallNotice(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])

	m.width, m.height = 39, 19
	view := stripFrame(m.View().Content)
	if want := "Window too small (40x20 needed)"; !strings.Contains(view, want) {
		t.Errorf("too-small view = %q, want notice %q", view, want)
	}
	if strings.Contains(view, "\u250c") || strings.Contains(view, "\u256d") {
		t.Errorf("too-small view = %q, no dialog box below the floor", view)
	}

	m2 := updateWithMsg(m, specialKey(tea.KeyEsc))
	if m2.modal != nil {
		t.Error("esc should close the modal below the floor")
	}
}

// TestModalBoxFixedToContent: at a wide terminal the confirm dialog stays
// content-capped rather than padding toward the terminal edge.
func TestModalBoxFixedToContent(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.width, m.height = 120, 30
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])
	_ = m.View()

	r, ok := m.frame().Find("dialog")
	if !ok {
		t.Fatal("dialog zone not found")
	}
	if r.Dx() >= 80 {
		t.Errorf("dialog width = %d, want content-capped (< 80)", r.Dx())
	}
	if r.Dy() > 30 {
		t.Errorf("dialog height %d exceeds the terminal height", r.Dy())
	}
}

// TestModalFitsFloorWidth: at 40x20 the dialog stays within the frame.
func TestModalFitsFloorWidth(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.width, m.height = 40, 20
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])
	_ = m.View()

	r, ok := m.frame().Find("dialog")
	if !ok {
		t.Fatal("dialog zone not found")
	}
	if r.Dx() > 40 {
		t.Errorf("dialog width %d exceeds the 40-column terminal", r.Dx())
	}
	if r.Dy() > 20 {
		t.Errorf("dialog height %d exceeds the 20-row terminal", r.Dy())
	}
}

// TestHelpModalFitsDefaultHeight: at 80x24 the help dialog fits and carries no
// dashes rule under the column headers.
func TestHelpModalFitsDefaultHeight(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.width, m.height = 80, 24
	m.modal = newHelpModal()
	content := m.View().Content
	if box := stripFrame(content); strings.Contains(box, "----------") {
		t.Errorf("help dialog must not carry a dashes rule; box:\n%s", box)
	}
	r, ok := m.frame().Find("dialog")
	if !ok {
		t.Fatal("dialog zone not found")
	}
	if r.Dy() > 24 {
		t.Errorf("help dialog height %d exceeds 24", r.Dy())
	}
}

// TestBulkFailureHintDropsScrollFirst: a narrow failure dialog keeps retry and
// close and drops the j/k scroll pair first.
func TestBulkFailureHintDropsScrollFirst(t *testing.T) {
	t.Parallel()
	failed := make([]string, 20)
	for i := range failed {
		failed[i] = "invented-owner/repository-with-a-long-name-" + string(rune('a'+i))
	}
	m := starLit(t, threeListsSvc(), 40, 20)
	m.activePane = paneDetail
	m.modal = &modal{
		kind: modalConfirmDelete,
		bulkFailure: &bulkFailureState{
			verb:       "removed",
			succeeded:  1,
			failedNWOs: failed,
		},
	}
	view := stripFrame(m.View().Content)
	if !strings.Contains(view, "enter/r") || !strings.Contains(view, "retry") ||
		!strings.Contains(view, "esc") || !strings.Contains(view, "close") {
		t.Errorf("narrow hint = %q, want retry and escape pairs to survive", view)
	}
	if strings.Contains(view, "j/k scroll") {
		t.Errorf("narrow hint = %q, the scroll pair drops first", view)
	}
}
