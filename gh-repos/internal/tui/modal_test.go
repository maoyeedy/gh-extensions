package tui

import (
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestRepoDetailsModalDispatch(t *testing.T) {
	t.Parallel()

	t.Run("p opens from both panes, esc and p close, ? still opens help", func(t *testing.T) {
		t.Parallel()
		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("p from list: modal = %v", m.modal)
		}
		if m.modal.repo.FullName != "alice/alpha-cli" {
			t.Fatalf("modal repo = %q", m.modal.repo.FullName)
		}
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.modal != nil {
			t.Fatal("esc should close")
		}
		m = updateWithMsg(t, m, keyMsg("right"))
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("p from preview: modal = %v", m.modal)
		}
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal != nil {
			t.Fatal("p should close")
		}
		m = updateWithMsg(t, m, keyMsg("?"))
		if m.modal == nil || m.modal.kind != modalHelp {
			t.Fatalf("? modal = %v", m.modal)
		}
	})

	t.Run("open modal swallows pane keys", func(t *testing.T) {
		t.Parallel()
		var opened []string
		m := newLoadedModel(t, sampleRepoService(), 100, 24, func(o *Options) {
			o.OpenBrowser = func(u string) error { opened = append(opened, u); return nil }
		})
		m = updateWithMsg(t, m, keyMsg("p"))
		for _, k := range []string{"o", "/", "f", "s", "?"} {
			m = updateWithMsg(t, m, keyMsg(k))
		}
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("swallowed keys closed the modal: %v", m.modal)
		}
		if len(opened) != 0 {
			t.Fatalf("browser opened from inside modal: %v", opened)
		}
		if m = updateWithMsg(t, m, keyMsg("enter")); len(opened) != 1 || m.modal == nil {
			t.Fatalf("enter should open the page and keep the dialog: opened=%v modal=%v", opened, m.modal)
		}
		if m.searchActive() || m.filterMode != app.FilterAll || m.sortKey != sortPushed {
			t.Fatalf("modal leaked keys: search=%v filter=%v sort=%v", m.searchActive(), m.filterMode, m.sortKey)
		}
	})

	t.Run("p without a focused repo is a no-op", func(t *testing.T) {
		t.Parallel()
		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		m = updateWithMsg(t, m, keyMsg("/"))
		m = updateWithMsg(t, m, keyMsg("z"))
		m = updateWithMsg(t, m, keyMsg("enter"))
		if len(m.filtered) != 0 {
			t.Fatalf("filtered = %d", len(m.filtered))
		}
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal != nil {
			t.Fatal("p opened a modal with no focused repo")
		}
	})
}

func TestRepoDetailsModalView(t *testing.T) {
	t.Parallel()

	m := newLoadedModel(t, sampleRepoService(), 100, 24)
	m = updateWithMsg(t, m, keyMsg("p"))
	view := stripFrame(m.View().Content)
	for _, want := range []string{
		"Repository details",
		"alice/alpha-cli",
		"https://github.com/alice/alpha-cli",
		"Visibility  Public",
		"Stars       120",
		"Forks       0",
		"Issues      0",
		"Language    Go",
		"License     MIT",
		"Topics      cli, go",
		"Updated     3h ago",
		"Fast CLI tool",
		" Open ",
		"Close",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("details view missing %q:\n%s", want, view)
		}
	}
}

func TestRepoDetailsMarksAndEmptyDescription(t *testing.T) {
	t.Parallel()

	svc := &fakeTUIService{repos: []domain.RepoRow{{
		ID: 1, Owner: "alice", Name: "marked", FullName: "alice/marked",
		Visibility: "public", Fork: true, Archived: true, Template: true,
		StargazerCount: 2, HTMLURL: "https://github.com/alice/marked",
	}}, details: map[string]domain.RepoDetail{}}
	m := newLoadedModel(t, svc, 100, 24)
	m = updateWithMsg(t, m, keyMsg("p"))
	view := stripFrame(m.View().Content)
	for _, want := range []string{"(no description)", "fork", "archived", "template"} {
		if !strings.Contains(view, want) {
			t.Errorf("details dialog missing %q:\n%s", want, view)
		}
	}
}

func TestRepoDetailsDialogFitsShortTerminal(t *testing.T) {
	t.Parallel()

	svc := &fakeTUIService{repos: []domain.RepoRow{{
		ID: 1, Owner: "alice", Name: "full", FullName: "alice/full", Description: "d",
		Visibility: "public", Fork: true, Archived: true, Template: true,
		Language: "Go", License: "MIT", DefaultBranch: "main", Homepage: "https://example.com",
		Topics: []string{"a", "b"}, HTMLURL: "https://github.com/alice/full",
		StargazerCount: 1, ForkCount: 2, OpenIssuesCount: 3,
	}}, details: map[string]domain.RepoDetail{}}
	m := newLoadedModel(t, svc, 100, 20)
	m = updateWithMsg(t, m, keyMsg("p"))
	view := stripFrame(m.View().Content)
	if !strings.Contains(view, "alice/full") || !strings.Contains(view, "Close") {
		t.Errorf("short dialog lost subject or close hint:\n%s", view)
	}
}
