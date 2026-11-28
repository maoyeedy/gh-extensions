package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestRemoveRepoConfirmYesNo verifies ctrl+d opens the y/n modal in paneDetail,
// enter/n/esc do not confirm, and y fires the removal command.
func TestRemoveRepoConfirmYesNo(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]

	// Open remove modal via ctrl+d.
	m2 := updateWithMsg(m, ctrlKey('d'))
	if m2.modal == nil {
		t.Fatal("remove modal should open on ctrl+d")
	}
	if m2.modal.kind != modalConfirmDelete {
		t.Errorf("modal.kind = %v, want modalConfirmDelete", m2.modal.kind)
	}

	// Enter does NOT confirm.
	mEnter := updateWithMsg(m2, specialKey(tea.KeyEnter))
	if mEnter.modal == nil || mEnter.modal.submitting {
		t.Error("enter must not confirm y/n remove modal")
	}

	// 'n' cancels.
	m3 := updateWithMsg(m2, keyPress('n'))
	if m3.modal != nil {
		t.Error("modal should close on 'n'")
	}

	// 'y' fires the command.
	m4 := updateWithMsg(m, ctrlKey('d'))
	_, cmd := m4.Update(keyPress('y'))
	if cmd == nil {
		t.Error("'y' should produce a mutation cmd")
	}
}

// TestRemoveRepoVirtualBlocked verifies ctrl+d on a repo inside virtual Unlisted
// announces that repos cannot be removed from Unlisted.
func TestRemoveRepoVirtualBlocked(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	m.focusList(0)
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: virtualUnlistedListID})
	m.activePane = paneDetail

	m2 := updateWithMsg(m, ctrlKey('d'))
	if m2.modal != nil {
		t.Error("ctrl+d on Unlisted repo pane must not open modal")
	}
	if !strings.Contains(m2.statusMsg, "Unlisted") {
		t.Errorf("statusMsg = %q, want Unlisted notice", m2.statusMsg)
	}
}

// TestRemoveRepoCmd verifies the set-remove logic in removeRepoFromListCmd.
func TestRemoveRepoCmd(t *testing.T) {
	t.Parallel()
	svc := &repoMutationFakeService{}
	svc.membershipsResult.repoID = "R_1"
	svc.membershipsResult.listIDs = []string{"UL_1", "UL_2"}

	cmd := removeRepoFromListCmd(context.Background(), svc, "owner/repo", "UL_1")
	msg := cmd()
	done, ok := msg.(mutationDoneMsg)
	if !ok {
		t.Fatalf("msg = %T, want mutationDoneMsg", msg)
	}
	if done.err != nil {
		t.Fatalf("unexpected error: %v", done.err)
	}
	got := svc.updateListsCalls[0].listIDs
	want := []string{"UL_2"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Errorf("listIDs = %v, want %v", got, want)
	}
}
