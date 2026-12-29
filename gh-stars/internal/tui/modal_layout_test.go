package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// TestModalTooSmallNotice pins the terminal floor: below 40x20 the whole
// frame is replaced by a notice naming the requirement, so no dialog box
// renders, and esc still closes the open modal.
func TestModalTooSmallNotice(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])

	m.width, m.height = 24, 6
	view := stripANSI(m.renderContent())
	if want := "terminal too small (needs 40x20)"; !strings.Contains(view, want) {
		t.Errorf("too-small view = %q, want notice %q", view, want)
	}
	// U+250C / U+256D: square border corners are the default; no dialog box
	// (rounded or square) may render below the floor.
	if strings.Contains(view, "\u250c") || strings.Contains(view, "\u256d") {
		t.Errorf("too-small view = %q, no dialog box below the floor", view)
	}

	// esc still closes the modal below the floor.
	m2 := updateWithMsg(m, specialKey(tea.KeyEsc))
	if m2.modal != nil {
		t.Error("esc should close the modal below the floor")
	}
}

// TestModalBoxFixedToContent pins the content-capped box: at a wide terminal
// a confirmation dialog stays at its content width instead of padding toward
// the terminal edge.
func TestModalBoxFixedToContent(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])

	m.width, m.height = 120, 30
	box := stripANSI(m.renderModalBox())
	if w := tuikit.MaxLineWidth(box); w >= 80 {
		t.Errorf("box width = %d, want content-capped (< 80); box:\n%s", w, box)
	}
	if h := lipgloss.Height(box); h > 30 {
		t.Errorf("box height %d exceeds the terminal height", h)
	}
}

// TestModalFitsFloorWidth pins the dialog floor: at 40x20 the box stays
// within the terminal dimensions.
func TestModalFitsFloorWidth(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.modal = newDeleteListModal(context.Background(), svc, svc.lists[0])

	m.width, m.height = 40, 20
	box := stripANSI(m.renderModalBox())
	if w := tuikit.MaxLineWidth(box); w > 40 {
		t.Errorf("box width %d exceeds the 40-column terminal; box:\n%s", w, box)
	}
	if h := lipgloss.Height(box); h > 20 {
		t.Errorf("box height %d exceeds the 20-row terminal; box:\n%s", h, box)
	}
}

// TestHelpModalFitsDefaultHeight pins the adaptive help window: at the
// default 80x24 the box fits the terminal and carries no dashes rule under
// the column headers.
func TestHelpModalFitsDefaultHeight(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModelWithRepos(t, svc)
	m.modal = newHelpModal()

	m.width, m.height = 80, 24
	box := m.renderModalBox()
	if h := lipgloss.Height(box); h > 24 {
		t.Errorf("help box height %d exceeds 24; box:\n%s", h, box)
	}
	if strings.Contains(box, "----------") {
		t.Errorf("help box must not carry a dashes rule; box:\n%s", box)
	}
}

// TestBulkFailureHintDropsScrollFirst pins the hint fitter: a scrollable
// failure list keeps its retry and escape pairs and drops the scroll pair
// first when the box is narrow.
func TestBulkFailureHintDropsScrollFirst(t *testing.T) {
	t.Parallel()
	failed := []string{
		"a/b", "c/d", "e/f", "g/h", "i/j", "k/l", "m/n", "o/p", "q/r",
	}
	mo := &modal{
		kind: modalConfirmDelete,
		bulkFailure: &bulkFailureState{
			verb:       "removed",
			succeeded:  1,
			failedNWOs: failed,
		},
	}
	mo.width = 26 // inner width at the 40-column floor
	view := stripANSI(mo.view(fixedTestNow()))
	if !strings.Contains(view, "enter/r retry  esc close") {
		t.Errorf("narrow hint = %q, want retry and escape pairs to survive", view)
	}
	if strings.Contains(view, "j/k scroll") {
		t.Errorf("narrow hint = %q, the scroll pair drops first", view)
	}
}
