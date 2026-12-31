package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestDeleteListModalConfirmYesNo verifies ctrl+d opens the confirm dialog for
// a real list, enter/n cancel without deleting, and y submits deleteListCmd.
func TestDeleteListModalConfirmYesNo(t *testing.T) {
	t.Parallel()
	svc := &recordingFakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "mylist", RepoCount: 3}},
	}
	m := newLoadedModel(t, svc)
	m.activePane = paneList
	m.listCursor = 1 // UL_1

	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("delete dialog should open on ctrl+d")
	}
	if m.modal.kind != modalConfirmDelete {
		t.Errorf("modal.kind = %v, want modalConfirmDelete", m.modal.kind)
	}
	if !strings.Contains(m.modal.body, "This cannot be undone.") {
		t.Errorf("modal.body = %q, want irreversibility notice", m.modal.body)
	}

	// Enter must NOT confirm destructive deletion; Cancel is the default.
	mEnter := updateWithMsg(m, specialKey(tea.KeyEnter))
	if mEnter.modal != nil {
		t.Error("enter should cancel the confirm dialog")
	}
	if len(svc.deleteCalls) != 0 {
		t.Error("enter must not trigger delete")
	}

	// 'n' cancels cleanly.
	mCancel := updateWithMsg(m, keyPress('n'))
	if mCancel.modal != nil {
		t.Error("n should cancel delete dialog")
	}

	// 'y' submits deleteListCmd.
	m = updateWithMsg(m, ctrlKey('d'))
	m2, cmd := m.Update(keyPress('y'))
	m = m2.(model)
	if cmd == nil {
		t.Fatal("y should produce a mutation cmd")
	}
	if m.modal == nil || !m.modal.submitting {
		t.Fatal("dialog should remain open while submitting")
	}
	msgs := executeBatch(cmd)
	var found *mutationDoneMsg
	for _, msg := range msgs {
		if d, ok := msg.(mutationDoneMsg); ok {
			d := d
			found = &d
			break
		}
	}
	if found == nil {
		t.Fatal("batch should contain a mutationDoneMsg producer")
	}
	if found.kind != modalConfirmDelete {
		t.Errorf("doneMsg.kind = %v, want modalConfirmDelete", found.kind)
	}
	if len(svc.deleteCalls) != 1 || svc.deleteCalls[0] != "UL_1" {
		t.Errorf("deleteCalls = %v, want [UL_1]", svc.deleteCalls)
	}
}

// TestDeleteListVirtualBlocked verifies ctrl+d on the virtual Unlisted list
// shows an explanatory toast without opening a dialog.
func TestDeleteListVirtualBlocked(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.activePane = paneList
	m.listCursor = 0 // Unlisted virtual list

	m2 := updateWithMsg(m, ctrlKey('d'))
	if m2.modal != nil {
		t.Error("ctrl+d on virtual list must not open delete modal")
	}
	if !strings.Contains(m2.statusMsg, "is not a list on GitHub") {
		t.Errorf("statusMsg = %q, want the reason", m2.statusMsg)
	}
	if !m2.statusIsErr {
		t.Error("statusIsErr = false, want true for virtual list refusal toast")
	}
}

func TestQuitWorksWhileModalOpen(t *testing.T) {
	t.Parallel()
	for _, key := range []rune{'q', 'c'} {
		m := newLoadedModel(t, threeListsSvc())
		m = updateWithMsg(m, keyPress('?'))
		if m.modal == nil {
			t.Fatal("expected help modal to open")
		}
		_, cmd := m.Update(ctrlKey(key))
		if cmd == nil {
			t.Fatalf("ctrl+%c while modal open should return quit cmd", key)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("ctrl+%c while modal open did not return tea.QuitMsg", key)
		}
	}
}
