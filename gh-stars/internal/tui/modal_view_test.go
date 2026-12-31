package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

func renderModal(t *testing.T, mo *modal) string {
	t.Helper()
	m := newTestModel(&fakeService{})
	m.width, m.height = 120, 30
	m.modal = mo
	return stripFrame(m.View().Content)
}

// TestConfirmDialogNamesSubjectAndButtons pins the confirm body to the
// subject-naming question and the buttons to the action and Cancel.
func TestConfirmDialogNamesSubjectAndButtons(t *testing.T) {
	t.Parallel()
	repo := domain.Repository{ID: "R_1", NameWithOwner: "owner/b-repo"}
	mo := newRemoveRepoModal(context.Background(), nil, repo, "UL_1", "zeta")
	view := renderModal(t, mo)

	if strings.Contains(view, "[y]") || strings.Contains(view, "[n/esc]") {
		t.Errorf("confirm body must not repeat the keys; got:\n%s", view)
	}
	if want := `Remove owner/b-repo from "zeta"?`; !strings.Contains(view, want) {
		t.Errorf("confirm body = %q, want the subject-naming question %q", view, want)
	}
	if strings.Contains(view, "current list") {
		t.Errorf("confirm body = %q, the generic restatement is gone", view)
	}
	for _, want := range []string{"Remove", "Cancel"} {
		if !strings.Contains(view, want) {
			t.Errorf("confirm dialog missing %q:\n%s", want, view)
		}
	}
}

// TestSubmittingIndicator pins the in-flight line: plain "submitting...", no
// stray leading spaces, and the buttons are off while input is locked.
func TestSubmittingIndicator(t *testing.T) {
	t.Parallel()
	mo := &modal{
		kind:       modalConfirmDelete,
		title:      "Remove from List",
		body:       "Remove owner/b-repo from \"zeta\"?",
		submitting: true,
	}
	m := newTestModel(&fakeService{})
	m.width, m.height = 120, 30
	m.modal = mo
	view := stripFrame(m.View().Content)

	if !strings.Contains(view, "submitting...") {
		t.Errorf("submitting line missing; got:\n%s", view)
	}
	if strings.Contains(view, "... submitting") {
		t.Errorf("submitting line must not carry stray leading dots/spaces; got:\n%s", view)
	}
	for _, zone := range []string{"dialog:yes", "dialog:no"} {
		if _, ok := m.frame().Find(zone); ok {
			t.Errorf("%s should be off while submitting; got:\n%s", zone, view)
		}
	}
	m2 := updateWithMsg(m, keyPress('y'))
	if m2.modal == nil || !m2.modal.submitting {
		t.Error("a key answered the dialog while it was submitting")
	}
}

// TestFailedMutationDrawsDangerLine: a failed delete or remove keeps the dialog
// open and draws what failed then why in the danger colour.
func TestFailedMutationDrawsDangerLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		open func(model) model
		want string
	}{
		{
			name: "delete list",
			open: func(m model) model {
				m.activePane = paneList
				m.listCursor = 1
				return m
			},
			want: "Could not delete list",
		},
		{
			name: "remove repo",
			open: func(m model) model {
				m.activePane = paneDetail
				m.focusedList = &m.lists[0]
				m.repoCursor = 0
				return m
			},
			want: "Could not remove from list",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := tt.open(starLit(t, threeListsSvc(), 120, 30))
			m = updateWithMsg(m, ctrlKey('d'))
			if m.modal == nil {
				t.Fatal("ctrl+d should open the confirm dialog")
			}
			next, cmd := m.Update(keyPress('y'))
			m = next.(model)
			if cmd == nil || m.modal == nil || !m.modal.submitting {
				t.Fatalf("submit: cmd=%v modal=%+v", cmd, m.modal)
			}
			if out := stripFrame(m.View().Content); !strings.Contains(out, "submitting...") {
				t.Errorf("submitting state not drawn:\n%s", out)
			}

			m = updateWithMsg(m, mutationDoneMsg{
				kind: modalConfirmDelete,
				err:  errors.New("network timeout"),
			})
			if m.modal == nil {
				t.Fatal("failed mutation should keep the dialog open")
			}
			content := m.View().Content
			plain := stripFrame(content)
			if !strings.Contains(plain, tt.want) || !strings.Contains(plain, "network timeout") {
				t.Fatalf("failure line missing:\n%s", plain)
			}
			found := false
			for y, line := range strings.Split(strings.TrimSuffix(plain, "\n"), "\n") {
				idx := strings.Index(line, tt.want)
				if idx < 0 {
					continue
				}
				found = true
				x := ansi.StringWidth(line[:idx])
				st := cells(content).CellAt(x, y).Style
				if !sameColorValue(st.Fg, m.theme.Danger) {
					t.Errorf("failure fg = %v, want Danger", st.Fg)
				}
				break
			}
			if !found {
				t.Fatalf("could not locate failure line:\n%s", plain)
			}
		})
	}
}

// TestRepoDetailContent pins the repo detail dialog's metadata lines.
func TestRepoDetailContent(t *testing.T) {
	t.Parallel()
	repo := domain.Repository{
		NameWithOwner:  "owner/repo",
		URL:            "https://github.com/owner/repo",
		Description:    "A lean single-line summary",
		StargazerCount: 10,
		Language:       "Go",
		License:        "MIT",
		PushedAt:       "2024-05-02T00:00:00Z",
		StarredAt:      "2024-05-01T00:00:00Z",
	}
	view := renderModal(t, newRepoDetailModal(repo, nil))
	if strings.Contains(view, "Description") {
		t.Errorf("repo detail must not carry a Description header; got:\n%s", view)
	}
	for _, want := range []string{
		"A lean single-line summary", "License", "MIT", "Pushed", "Starred",
		"enter open", "esc/p close",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("repo detail missing %q; got:\n%s", want, view)
		}
	}
}

// TestModalHints pins the dialog hint line for help, repo details and list details.
func TestModalHints(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	if view := renderModal(t, newHelpModal()); !strings.Contains(view, "Shortcuts") ||
		!strings.Contains(view, "?/esc") || !strings.Contains(view, "close") {
		t.Errorf("help dialog missing close hint:\n%s", view)
	}
	if view := renderModal(
		t,
		newRepoDetailModal(svc.repos[0], nil),
	); !strings.Contains(
		view,
		"enter open  esc/p close",
	) {
		t.Errorf("repo detail hint missing:\n%s", view)
	}
	if view := renderModal(t, newListDetailModal(svc.lists[0])); !strings.Contains(view, "esc/p close") {
		t.Errorf("list detail hint missing:\n%s", view)
	}
}
