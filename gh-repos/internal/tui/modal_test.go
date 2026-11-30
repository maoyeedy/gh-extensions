package tui

import (
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
)

func TestRepoDetailsModalDispatch(t *testing.T) {
	t.Parallel()

	t.Run("p opens from both panes, esc and p close, ? still opens help", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("p from list: modal = %v, want modalRepoDetail", m.modal)
		}
		if got := m.modal.repo.FullName; got != "alice/alpha-cli" {
			t.Fatalf("modal repo = %q, want %q", got, "alice/alpha-cli")
		}
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.modal != nil {
			t.Fatal("esc should close the details modal")
		}

		m = updateWithMsg(t, m, keyMsg("right"))
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("p from preview: modal = %v, want modalRepoDetail", m.modal)
		}
		m = updateWithMsg(t, m, keyMsg("p"))
		if m.modal != nil {
			t.Fatal("p should close the details modal")
		}

		m = updateWithMsg(t, m, keyMsg("?"))
		if m.modal == nil || m.modal.kind != modalHelp {
			t.Fatalf("? after closing details: modal = %v, want modalHelp", m.modal)
		}
	})

	t.Run("open modal swallows pane keys", func(t *testing.T) {
		t.Parallel()

		var opened []string
		m := newLoadedModel(t, sampleRepoService(), 100, 24, func(o *Options) {
			o.OpenBrowser = func(u string) error {
				opened = append(opened, u)
				return nil
			}
		})
		m = updateWithMsg(t, m, keyMsg("p"))
		for _, k := range []string{"o", "enter", "/", "f", "s", "?"} {
			m = updateWithMsg(t, m, keyMsg(k))
		}
		if m.modal == nil || m.modal.kind != modalRepoDetail {
			t.Fatalf("swallowed keys replaced or closed the modal: %v", m.modal)
		}
		if len(opened) != 0 {
			t.Fatalf("browser opened from inside the modal: %v", opened)
		}
		if m.searchActive {
			t.Fatal("/ started a search while the modal was open")
		}
		if m.filterMode != app.FilterAll {
			t.Fatalf("f cycled the filter while the modal was open: %v", m.filterMode)
		}
		if m.sortKey != sortPushed {
			t.Fatalf("s cycled the sort while the modal was open: %v", m.sortKey)
		}
	})

	t.Run("p without a focused repo is a no-op", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleRepoService(), 100, 24)
		m = updateWithMsg(t, m, keyMsg("/"))
		m = updateWithMsg(t, m, keyMsg("z"))
		m = updateWithMsg(t, m, keyMsg("enter"))
		if len(m.filtered) != 0 {
			t.Fatalf("filtered = %d rows, want 0", len(m.filtered))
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
	mo := m.modal
	mo.height = 24
	mo.width = 60
	view := stripANSI(mo.view(fixedTestNow()))

	for _, want := range []string{
		"Repo Details",
		"alice/alpha-cli",
		"public",
		"https://github.com/alice/alpha-cli",
		"120 \u2605  Go",
		"Fast CLI tool",
		"Forks:",
		"Issues:",
		"Branch:",
		"Topics: cli, go",
		"Homepage:",
		"Created: -",
		"Updated: 3h ago",
		"esc/p close",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("details view missing %q:\n%s", want, view)
		}
	}

	mo.height = 12
	view = stripANSI(mo.view(fixedTestNow()))
	if !strings.Contains(view, "esc/p close") {
		t.Fatalf("hint line must survive a short terminal:\n%s", view)
	}
	if !strings.Contains(view, "alice/alpha-cli") {
		t.Fatalf("subject line must survive a short terminal:\n%s", view)
	}
}
