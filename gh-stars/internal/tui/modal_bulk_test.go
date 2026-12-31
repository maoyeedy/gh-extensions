package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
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
		0,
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

// TestBulkFailureListScrolls verifies long failed-repo lists scroll with j/k
// and show the hidden counts above and below.
func TestBulkFailureListScrolls(t *testing.T) {
	t.Parallel()
	failed := []string{
		"invented/repo-01",
		"invented/repo-02",
		"invented/repo-03",
		"invented/repo-04",
		"invented/repo-05",
		"invented/repo-06",
		"invented/repo-07",
		"invented/repo-08",
		"invented/repo-09",
	}
	m := starLit(t, threeListsSvc(), 120, 30)
	m.activePane = paneDetail
	m.modal = &modal{
		kind: modalConfirmDelete,
		bulkFailure: &bulkFailureState{
			verb:       "removed",
			succeeded:  1,
			failedNWOs: failed,
		},
		bulkRetry: func([]string) tea.Cmd { return nil },
	}

	before := stripFrame(m.View().Content)
	if !strings.Contains(before, "invented/repo-01") {
		t.Fatalf("initial view = %q, want first failed repo", before)
	}
	if strings.Contains(before, "invented/repo-09") {
		t.Fatalf("initial view = %q, should clip final failed repo", before)
	}
	if !strings.Contains(before, "more below") {
		t.Fatalf("initial view = %q, want below indicator", before)
	}

	m = updateWithMsg(m, keyPress('j'))
	after := stripFrame(m.View().Content)
	if !strings.Contains(after, "invented/repo-09") {
		t.Errorf("scrolled view = %q, want final failed repo", after)
	}
	if !strings.Contains(after, "more above") {
		t.Errorf("scrolled view = %q, want above indicator", after)
	}
}

// TestBulkRemoveModalOpenedWithSelection verifies ctrl+d opens the bulk remove
// dialog when repos are selected.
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

	m = updateWithMsg(m, ctrlKey('d'))
	if m.modal == nil {
		t.Fatal("bulk-remove dialog should open")
	}

	m = updateWithMsg(m, keyPress('y'))
	if m.modal == nil {
		t.Fatal("dialog should remain open while submitting (bulk)")
	}
	if !m.modal.submitting {
		t.Error("modal.submitting should be true after bulk-remove confirm")
	}
}

// TestBulkFailureDialogFitsTerminal checks the failed-repo dialog at the two
// golden sizes with 20 long failures: no overflow, close hint visible, and
// j/k scroll over the clipped rows.
func TestBulkFailureDialogFitsTerminal(t *testing.T) {
	t.Parallel()
	failed := make([]string, 20)
	for i := range failed {
		failed[i] = fmt.Sprintf(
			"invented-owner-%02d/a-very-long-repository-name-that-needs-truncation-%02d",
			i, i,
		)
	}
	for _, tc := range []struct {
		name string
		w, h int
	}{
		{"80x24", 80, 24},
		{"40x20", 40, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := starLit(t, threeListsSvc(), tc.w, tc.h)
			m.activePane = paneDetail
			m.modal = newBulkRemoveModal(
				m.ctx, m.svc, failed, 0, m.lists[0].ID, m.lists[0].Name,
			)
			m.modal.bulkFailure = &bulkFailureState{
				verb:       "removed",
				succeeded:  0,
				failedNWOs: failed,
			}
			content := m.View().Content
			lines := strings.Split(content, "\n")
			if len(lines) != tc.h {
				t.Fatalf("frame has %d lines, want %d", len(lines), tc.h)
			}
			for i, line := range lines {
				if got := ansi.StringWidth(line); got > tc.w {
					t.Fatalf("line %d width %d over %d: %q", i, got, tc.w, ansi.Strip(line))
				}
			}
			plain := stripFrame(content)
			if !strings.Contains(plain, "Remove failed") {
				t.Errorf("missing title:\n%s", plain)
			}
			if !strings.Contains(plain, "invented-owner-00/") {
				t.Errorf("missing first failed repo:\n%s", plain)
			}
			if !strings.Contains(plain, "more below") {
				t.Errorf("missing below indicator:\n%s", plain)
			}
			if strings.Contains(plain, "invented-owner-19/") {
				t.Errorf("final repo should be clipped at offset 0:\n%s", plain)
			}
			if !strings.Contains(plain, "retry") || !strings.Contains(plain, "close") {
				t.Errorf("close hint hidden:\n%s", plain)
			}
			if !strings.Contains(plain, "\u2514") {
				t.Errorf("dialog bottom border missing:\n%s", plain)
			}
			if tc.w == 40 && strings.Contains(plain, "j/k scroll") {
				t.Errorf("scroll hint should drop first at 40 cols:\n%s", plain)
			}

			m = updateWithMsg(m, keyPress('j'))
			plain = stripFrame(m.View().Content)
			if !strings.Contains(plain, "1 more above") {
				t.Errorf("after j, want '1 more above':\n%s", plain)
			}
			if !strings.Contains(plain, "invented-owner-01/") {
				t.Errorf("after j, want second failed repo:\n%s", plain)
			}

			for range 20 {
				m = updateWithMsg(m, keyPress('j'))
			}
			plain = stripFrame(m.View().Content)
			if strings.Contains(plain, "more below") {
				t.Errorf("at end, below indicator should be gone:\n%s", plain)
			}
			if !strings.Contains(plain, "invented-owner-19/") {
				t.Errorf("at end, want final failed repo:\n%s", plain)
			}
		})
	}
}
