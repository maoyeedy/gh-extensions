package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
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
		fakeService: fakeService{
			lists: []domain.StarList{{ID: "UL_1", Name: "existing", RepoCount: 2}},
		},
	}
	m := newLoadedModel(t, svc)
	m.activePane = paneList
	m.listCursor = 1 // UL_1 (skip virtual Unlisted at index 0)

	// Open delete-list confirmation modal.
	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("delete modal should be open")
	}

	// Confirm with 'y'.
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

	// Pre-populate a cache entry to confirm it gets invalidated.
	m.preloader.cache["UL_1"] = &repoCacheEntry{state: repoCacheLoaded}

	// Open a modal in submitting state.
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

// TestMutationErrorKeepsModalOpenWithMessage verifies that a failed mutationDoneMsg
// keeps the modal open with submitting=false and submitErr set.
func TestMutationErrorKeepsModalOpenWithMessage(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)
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
