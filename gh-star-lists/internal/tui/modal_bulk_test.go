package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

func TestBulkFailureRetryUsesFailedNWOsOnly(t *testing.T) {
	t.Parallel()
	svc := &repoMutationFakeService{}
	svc.lists = []domain.StarList{{ID: "UL_1", Name: "one"}}
	svc.repos = []domain.Repository{
		{ID: "R_b", NameWithOwner: "owner/b-repo"},
		{ID: "R_c", NameWithOwner: "owner/c-repo"},
	}
	m := newTestModel(svc)
	m.modal = newBulkRemoveModal(
		m.ctx,
		m.svc,
		[]string{"owner/a-repo", "owner/b-repo", "owner/c-repo"},
		svc.lists,
		"UL_1",
		"one",
	)
	m.modal.submitting = true

	m = updateWithMsg(m, bulkDoneMsg{
		verb:       "removed",
		succeeded:  1,
		failed:     2,
		failedNWOs: []string{"owner/b-repo", "owner/c-repo"},
	})
	if m.modal == nil || m.modal.bulkFailure == nil {
		t.Fatal("modal should show bulk failure before retry")
	}

	next, cmd := m.Update(keyPress('r'))
	m2 := next.(model)
	if cmd == nil {
		t.Fatal("retry key should produce a command")
	}
	if m2.modal == nil || !m2.modal.submitting {
		t.Fatal("modal should remain open and submitting during retry")
	}
	executeBatch(cmd)

	want := map[string]bool{"R_b": true, "R_c": true}
	got := make(map[string]bool, len(svc.updateListsCalls))
	for _, call := range svc.updateListsCalls {
		got[call.repoID] = true
	}
	for repoID := range want {
		if !got[repoID] {
			t.Errorf("updateListsCalls missing repo %q", repoID)
		}
	}
	for repoID := range got {
		if !want[repoID] {
			t.Errorf("updateListsCalls unexpected repo %q", repoID)
		}
	}
}

// TestBulkFailureListScrolls verifies long failed-repo lists can scroll.
func TestBulkFailureListScrolls(t *testing.T) {
	t.Parallel()
	failed := []string{
		"owner/repo-01",
		"owner/repo-02",
		"owner/repo-03",
		"owner/repo-04",
		"owner/repo-05",
		"owner/repo-06",
		"owner/repo-07",
		"owner/repo-08",
		"owner/repo-09",
	}
	mo := &modal{
		kind: modalConfirmDelete,
		bulkFailure: &bulkFailureState{
			verb:       "removed",
			succeeded:  1,
			failedNWOs: failed,
		},
		bulkRetry: func([]string) tea.Cmd { return nil },
	}

	before := mo.view(fixedTestNow())
	if !strings.Contains(before, "owner/repo-01") {
		t.Fatalf("initial view = %q, want first failed repo", before)
	}
	if strings.Contains(before, "owner/repo-09") {
		t.Fatalf("initial view = %q, should clip final failed repo", before)
	}

	updated, cmd := mo.update(keyPress('j'))
	if cmd != nil {
		t.Fatal("scrolling failure list should not produce a command")
	}
	mo = updated

	after := mo.view(fixedTestNow())
	if !strings.Contains(after, "owner/repo-09") {
		t.Errorf("scrolled view = %q, want final failed repo", after)
	}
	if !strings.Contains(after, "above") {
		t.Errorf("scrolled view = %q, want above indicator", after)
	}
}

// TestBulkRemoveModalOpenedWithSelection verifies ctrl+d opens bulk remove modal when repos selected.
func TestBulkRemoveModalOpenedWithSelection(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newTestModel(svc)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists})
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m = updateWithMsg(m, reposLoadedMsg{repos: svc.repos, listID: "UL_1"})
	m.selected = map[string]struct{}{"owner/a-repo": {}}

	m2 := updateWithMsg(m, ctrlKey('d'))

	if m2.modal == nil {
		t.Fatal("modal should open on ctrl+d with selection")
	}
	if m2.modal.kind != modalConfirmDelete {
		t.Errorf("modal.kind = %v, want modalConfirmDelete", m2.modal.kind)
	}
	if !strings.Contains(m2.modal.body, "1 repos") {
		t.Errorf("modal.body = %q, want to contain '1 repos'", m2.modal.body)
	}
}

func TestBulkMutationModalSubmittingState(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithRepos(t, threeListsSvc())
	m.activePane = paneDetail
	m.focusedList = &m.lists[0]
	m.selected = map[string]struct{}{"owner/b-repo": {}}

	// Open bulk-remove modal.
	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("bulk-remove modal should open")
	}

	// Confirm with 'y'.
	m = updateWithMsg(m, keyPress('y'))

	if m.modal == nil {
		t.Fatal("modal should remain open while submitting (bulk)")
	}
	if !m.modal.submitting {
		t.Error("modal.submitting should be true after bulk-remove confirm")
	}
}
