package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

func TestReadmeFollowsTheFiles(t *testing.T) {
	t.Parallel()
	m := newLoadedModel(t, sampleRepoService(), 120, 30)
	r, ok := m.focusedRepo()
	if !ok {
		t.Fatal("no repository")
	}
	m.detailCache[r.FullName] = domain.RepoDetail{
		FullName:      r.FullName,
		RootEntries:   []domain.RootEntry{{Name: "go.mod", Type: "file", Size: 10}},
		ReadmeName:    "README.md",
		ReadmeContent: "# Title\n\n" + strings.Repeat("A paragraph.\n\n", 60) + "The end.\n",
	}
	clear(m.readmeCache)
	text := ansi.Strip(m.View().Content)
	if !strings.Contains(text, "README.md ") || !strings.Contains(text, "Title") || strings.Contains(text, "# Title") {
		t.Fatalf("the README is not laid out below the files:\n%s", text)
	}
	m.focus = paneDetail
	m = updateWithMsg(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	if text := ansi.Strip(m.View().Content); !strings.Contains(text, "The end.") {
		t.Fatalf("end does not reach the end of the README:\n%s", text)
	}
}
