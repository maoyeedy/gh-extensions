package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

func copyModel(t *testing.T, svc *fakeTUIService, w, h int, err error) (model, *string) {
	t.Helper()
	copied := new(string)
	return newLoadedModel(t, svc, w, h, func(o *Options) {
		o.CopyClipboard = func(s string) error {
			if err == nil {
				*copied = s
			}
			return err
		}
	}), copied
}

// TestCopyContentOfOneFile: the source is copied as GitHub has it, at once.
func TestCopyContentOfOneFile(t *testing.T) {
	m, copied := copyModel(t, sampleGistService(), 100, 24, nil)
	m = updateWithMsg(t, m, keyMsg("end"))
	m = updateWithMsg(t, m, keyMsg("c"))
	if *copied != "#!/usr/bin/env bash\necho ok\n" || m.statusMsg != "Copied run.sh" || m.modal != nil {
		t.Fatalf("copied=%q status=%q modal=%v", *copied, m.statusMsg, m.modal)
	}
}

// TestCopyContentAsksWhichFile: several files open a menu, by key and by mouse.
func TestCopyContentAsksWhichFile(t *testing.T) {
	for _, tc := range []struct{ w, h int }{{120, 30}, {40, 20}} {
		m, copied := copyModel(t, sampleGistService(), tc.w, tc.h, nil)
		m = updateWithMsg(t, m, keyMsg("c"))
		if *copied != "" || m.modal == nil || m.modal.kind != modalCopyFile {
			t.Fatalf("%dx%d: c did not ask: copied=%q modal=%+v", tc.w, tc.h, *copied, m.modal)
		}
		view := stripFrame(m.View().Content)
		if !strings.Contains(view, "alpha.go") || !strings.Contains(view, "beta.md") {
			t.Fatalf("menu does not list the files:\n%s", view)
		}
		if got := updateWithMsg(t, m, keyMsg("esc")); got.modal != nil || *copied != "" {
			t.Fatal("esc should close the menu and copy nothing")
		}
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("enter"))
		if !strings.HasPrefix(*copied, "# Beta Notes") || m.statusMsg != "Copied beta.md" || m.modal != nil {
			t.Fatalf("copied=%q status=%q modal=%v", *copied, m.statusMsg, m.modal)
		}
	}

	m, copied := copyModel(t, sampleGistService(), 120, 30, nil)
	click := func(zone string) {
		t.Helper()
		r, ok := m.frame().Find(zone)
		if !ok {
			t.Fatalf("no %s on screen", zone)
		}
		m = updateWithMsg(t, m, tea.MouseClickMsg{X: r.Min.X + 1, Y: r.Min.Y, Button: tea.MouseLeft})
	}
	button, _ := m.frame().Find("cmd:" + cmdCopyContent)
	click("cmd:" + cmdCopyContent)
	under := func() {
		t.Helper()
		if first, _ := m.frame().Find("menu:0"); first.Min.Y != button.Min.Y+2 {
			t.Fatalf("menu row at %v is not under the button at %v", first, button)
		}
	}
	under()
	m = updateWithMsg(t, m, keyMsg("esc"))
	m = updateWithMsg(t, m, keyMsg("right")) // the footer names the action now, too
	m = updateWithMsg(t, m, keyMsg("c"))
	under()
	click("menu:0")
	if !strings.HasPrefix(*copied, "package main") || m.modal != nil {
		t.Fatalf("copied=%q modal=%v", *copied, m.modal)
	}
	click("cmd:" + cmdCopyContent)
	click("gist:2")
	if m.modal != nil || m.listCursor != 0 {
		t.Fatalf("a click outside only closes the menu: modal=%v cursor=%d", m.modal, m.listCursor)
	}
}

// TestCopyContentSaysWhyNot: a file sent in part is never copied in part.
func TestCopyContentSaysWhyNot(t *testing.T) {
	big := sampleGistService()
	m, copied := copyModel(t, big, 100, 24, nil)
	m = updateWithMsg(t, m, keyMsg("down"))
	m = updateWithMsg(t, m, keyMsg("c"))
	if *copied != "" || !m.statusIsErr || m.statusMsg != "Could not copy huge.txt: it is over 1 MB" {
		t.Fatalf("truncated: copied=%q status=%q", *copied, m.statusMsg)
	}

	m, _ = copyModel(t, sampleGistService(), 100, 24, errors.New("clipboard is in use"))
	m = updateWithMsg(t, m, keyMsg("ctrl+y"))
	if !m.statusIsErr || m.statusMsg != "Could not copy URL: clipboard is in use" {
		t.Fatalf("clipboard error: status=%q", m.statusMsg)
	}

	offline := sampleGistService()
	offline.getErr = errors.New("offline")
	m, _ = copyModel(t, offline, 100, 24, nil)
	m = updateWithMsg(t, m, keyMsg("c"))
	if m.statusMsg != "Could not copy content: offline" {
		t.Fatalf("load error: status=%q", m.statusMsg)
	}

	m, _ = copyModel(t, &fakeTUIService{gists: []domain.GistRow{}}, 100, 24, nil)
	if m = updateWithMsg(t, m, keyMsg("c")); m.statusMsg != "No gist selected" {
		t.Fatalf("empty list: status=%q", m.statusMsg)
	}
}
