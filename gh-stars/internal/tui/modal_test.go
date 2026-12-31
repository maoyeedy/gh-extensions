package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func TestSearchNoModalOnSlash(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.modal = &modal{kind: modalConfirmDelete}

	m2 := updateWithMsg(m, keyPress('/'))

	if m2.listSearchActive || m2.repoSearchActive {
		t.Error("search should stay inactive when modal is open")
	}
}

func TestMutationModalStaysOpenWhileSubmitting(t *testing.T) {
	t.Parallel()
	svc := &recordingFakeService{
		lists: []domain.StarList{{ID: "UL_1", Name: "existing", RepoCount: 2}},
	}
	m := newLoadedModel(t, svc)
	m.activePane = paneList
	m.listCursor = 1 // UL_1 (skip virtual Unlisted at index 0)

	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("delete dialog should be open")
	}

	m = updateWithMsg(m, keyPress('y'))
	if m.modal == nil {
		t.Fatal("modal should remain open while submitting")
	}
	if !m.modal.submitting {
		t.Error("modal.submitting should be true after submit")
	}
	if !m.mutationPending {
		t.Error("mutationPending should be true while modal is submitting")
	}
}

// TestMutationDoneClosesModalAndInvalidatesEntry verifies that a successful
// mutationDoneMsg closes the modal, sets a toast, and removes the focused list's
// cache entry.
func TestMutationDoneClosesModalAndInvalidatesEntry(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, threeListsSvc())
	m.focusedList = &m.lists[0]

	m.preloader.cache["UL_1"] = &repoCacheEntry{state: repoCacheLoaded}

	m.modal = &modal{kind: modalConfirmDelete, submitting: true}
	m.mutationPending = true

	m2 := updateWithMsg(m, mutationDoneMsg{kind: modalConfirmDelete})

	if m2.modal != nil {
		t.Error("modal should be nil after successful mutationDoneMsg")
	}
	if m2.statusMsg == "" {
		t.Error("statusMsg should be set after successful mutation")
	}
	if m2.mutationPending {
		t.Error("mutationPending should be false after successful mutation")
	}
	if e := m2.preloader.cache["UL_1"]; e != nil && e.state == repoCacheLoaded {
		t.Error("repoCache[UL_1] should be invalidated after mutation")
	}
}

// TestMutationErrorKeepsModalOpenWithMessage verifies that a failed
// mutationDoneMsg keeps the modal open with submitting=false and submitErr set.
func TestMutationErrorKeepsModalOpenWithMessage(t *testing.T) {
	t.Parallel()
	m := newTestModel(&fakeService{})
	m.modal = &modal{kind: modalConfirmDelete, submitting: true}
	m.mutationPending = true
	someErr := errors.New("network timeout")

	m2 := updateWithMsg(m, mutationDoneMsg{kind: modalConfirmDelete, err: someErr})

	if m2.modal == nil {
		t.Fatal("modal should remain open after mutation error")
	}
	if m2.modal.submitting {
		t.Error("modal.submitting should be false after error")
	}
	if !strings.Contains(m2.modal.submitErr, someErr.Error()) {
		t.Errorf("modal.submitErr = %q, want to contain %q", m2.modal.submitErr, someErr.Error())
	}
	if m2.mutationPending {
		t.Error("mutationPending should be false after error")
	}
}

// TestDialogBindsTargetAtOpen: the list and repos are bound when the dialog
// opens, so changes behind it cannot retarget the mutation.
func TestDialogBindsTargetAtOpen(t *testing.T) {
	t.Parallel()
	newSvc := func() *repoMutationFakeService {
		svc := &repoMutationFakeService{}
		svc.lists = []domain.StarList{
			{ID: "UL_A", Name: "A", RepoCount: 2},
			{ID: "UL_B", Name: "B", RepoCount: 2},
		}
		svc.repos = []domain.Repository{
			{ID: "R_1", NameWithOwner: "owner/one"},
			{ID: "R_2", NameWithOwner: "owner/two"},
		}
		svc.membershipsResult.repoID = "R_1"
		svc.membershipsResult.listIDs = []string{"UL_A", "UL_B"}
		return svc
	}
	load := func(t *testing.T, svc *repoMutationFakeService) model {
		t.Helper()
		m := newTestModel(svc)
		m.width, m.height = 120, 30
		m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
		m = updateWithMsg(m, reposLoadedMsg{
			repos: svc.repos, listID: "UL_A", gen: m.preloader.generation,
		})
		m.activePane = paneDetail
		return m
	}
	behind := func(m model) model {
		m.focusedList = &m.lists[1]
		m.listCursor = 2
		m.displayedRepos = []domain.Repository{{ID: "R_2", NameWithOwner: "owner/two"}}
		return m
	}

	t.Run("remove repo", func(t *testing.T) {
		t.Parallel()
		svc := newSvc()
		m := load(t, svc)
		m = updateWithMsg(m, ctrlKey('d'))
		if m.modal == nil || m.modal.list.ID != "UL_A" || m.modal.repo.NameWithOwner != "owner/one" {
			t.Fatalf("modal not bound to UL_A owner/one: %+v", m.modal)
		}
		m = behind(m)
		_, cmd := m.Update(keyPress('y'))
		if cmd == nil {
			t.Fatal("y should produce a command")
		}
		executeBatch(cmd)
		if len(svc.updateListsCalls) != 1 {
			t.Fatalf("update calls = %d, want 1", len(svc.updateListsCalls))
		}
		call := svc.updateListsCalls[0]
		if call.repoID != "R_1" || len(call.listIDs) != 1 || call.listIDs[0] != "UL_B" {
			t.Fatalf("update call = %+v, want R_1 in [UL_B] (removed from UL_A)", call)
		}
	})

	t.Run("bulk remove", func(t *testing.T) {
		t.Parallel()
		svc := newSvc()
		m := load(t, svc)
		m.selected = map[string]struct{}{"owner/one": {}}
		m = updateWithMsg(m, ctrlKey('d'))
		if m.modal == nil || m.modal.list.ID != "UL_A" ||
			len(m.modal.targets) != 1 || m.modal.targets[0] != "owner/one" {
			t.Fatalf("modal not bound to UL_A [owner/one]: %+v", m.modal)
		}
		m = behind(m)
		m.selected = map[string]struct{}{"owner/two": {}}
		_, cmd := m.Update(keyPress('y'))
		if cmd == nil {
			t.Fatal("y should produce a command")
		}
		executeBatch(cmd)
		if len(svc.updateListsCalls) != 1 {
			t.Fatalf("update calls = %d, want 1", len(svc.updateListsCalls))
		}
		call := svc.updateListsCalls[0]
		if call.repoID != "R_1" || len(call.listIDs) != 1 || call.listIDs[0] != "UL_B" {
			t.Fatalf("update call = %+v, want R_1 in [UL_B] (removed from UL_A)", call)
		}
	})
}
