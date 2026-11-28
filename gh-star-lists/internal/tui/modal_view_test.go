package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-star-lists/internal/domain"
)

// TestModalHintGrammar pins the modal hint lines to the footer's grammar:
// "key action" pairs joined by two spaces, no colons.
func TestModalHintGrammar(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()

	dmo := newDeleteListModal(context.Background(), svc, svc.lists[0])
	if want := "y confirm  n/esc cancel"; !strings.Contains(dmo.view(fixedTestNow()), want) {
		t.Errorf("delete modal hint missing %q; got:\n%s", want, dmo.view(fixedTestNow()))
	}

	hmo := newHelpModal()
	if want := "j/k scroll  ? close  esc close"; !strings.Contains(hmo.view(fixedTestNow()), want) {
		t.Errorf("help modal hint missing %q; got:\n%s", want, hmo.view(fixedTestNow()))
	}

	rmo := newRepoDetailModal(svc.repos[0], nil)
	if want := "enter open  esc/p close"; !strings.Contains(rmo.view(fixedTestNow()), want) {
		t.Errorf("repo detail hint missing %q; got:\n%s", want, rmo.view(fixedTestNow()))
	}

	lmo := newListDetailModal(svc.lists[0])
	if want := "esc/p close"; !strings.Contains(lmo.view(fixedTestNow()), want) {
		t.Errorf("list detail hint missing %q; got:\n%s", want, lmo.view(fixedTestNow()))
	}
}

// TestConfirmYesNoBodyNamesSubject pins the yes/no body to the question
// alone -- naming the repo and list it will act on -- with the hint line
// below carrying the keys.
func TestConfirmYesNoBodyNamesSubject(t *testing.T) {
	t.Parallel()
	repo := domain.Repository{ID: "R_1", NameWithOwner: "owner/b-repo"}
	mo := newRemoveRepoModal(context.Background(), nil, repo, "UL_1", "zeta")
	view := mo.view(fixedTestNow())

	if strings.Contains(view, "[y]") || strings.Contains(view, "[n/esc]") {
		t.Errorf("yes/no body must not repeat the keys; got:\n%s", view)
	}
	if want := `Remove owner/b-repo from "zeta"?`; !strings.Contains(view, want) {
		t.Errorf("yes/no body = %q, want the subject-naming question %q", view, want)
	}
	if strings.Contains(view, "current list") {
		t.Errorf("yes/no body = %q, the generic restatement is gone", view)
	}
}

// TestSubmittingIndicator pins the in-flight line: plain "submitting...",
// no stray leading spaces.
func TestSubmittingIndicator(t *testing.T) {
	t.Parallel()
	mo := &modal{kind: modalConfirmDelete, submitting: true}
	view := mo.view(fixedTestNow())

	if !strings.Contains(view, "submitting...") {
		t.Errorf("submitting line missing; got:\n%s", view)
	}
	if strings.Contains(view, "... submitting") {
		t.Errorf("submitting line must not carry stray leading dots/spaces; got:\n%s", view)
	}
}

// TestRepoDetailKVBlock pins the repo detail layout: metadata as
// "label: value" lines, the description as a sentence with no header.
func TestRepoDetailKVBlock(t *testing.T) {
	t.Parallel()
	repo := domain.Repository{
		NameWithOwner:  "owner/repo",
		URL:            "https://github.com/owner/repo",
		Description:    "A lean single-line summary",
		StargazerCount: 10,
		Language:       "Go",
	}
	mo := newRepoDetailModal(repo, nil)
	view := stripANSI(mo.view(fixedTestNow()))

	if strings.Contains(view, "Description") {
		t.Errorf("repo detail must not carry a Description header; got:\n%s", view)
	}
	for _, want := range []string{"A lean single-line summary", "License:", "Pushed:", "Starred:"} {
		if !strings.Contains(view, want) {
			t.Errorf("repo detail missing %q; got:\n%s", want, view)
		}
	}
}
