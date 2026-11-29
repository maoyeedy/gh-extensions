package tui

import (
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

// spinnerTestModel returns a loaded model whose focused list has a repo
// fetch in flight, so the repo pane renders the loading spinner line.
func spinnerTestModel(t *testing.T) model {
	t.Helper()
	m := newLoadedModel(t, threeListsSvc())
	m.focusedList = &m.lists[0]
	m.preloader.cache[m.focusedList.ID] = &repoCacheEntry{
		state: repoCacheLoading,
	}
	return m
}

// TestLoadingPaneRendersSpinnerFrame pins the loading pane to the current
// frame of the in-repo spinner, lowercase and flush to the pane edge.
func TestLoadingPaneRendersSpinnerFrame(t *testing.T) {
	t.Parallel()
	m := spinnerTestModel(t)

	rendered := repoPane(m, 80, 20)
	if !strings.Contains(rendered, "loading |") {
		t.Errorf("loading pane should render frame %q; got:\n%s", "|", rendered)
	}
}

// TestSpinnerFrameAdvance drives spinner ticks through the model update
// loop and checks the loading pane renders the advancing frame.
func TestSpinnerFrameAdvance(t *testing.T) {
	t.Parallel()
	m := spinnerTestModel(t)

	tests := []struct {
		name  string
		ticks int
		want  string
	}{
		{"one tick advances to frame 1", 1, "/"},
		{"two ticks advance to frame 2", 2, "-"},
		{"three ticks advance to frame 3", 3, "\\"},
		{"a full cycle wraps to frame 0", 4, "|"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mm := m
			for i := 0; i < tt.ticks; i++ {
				mm = updateWithMsg(mm, tuikit.SpinnerTickMsg{Tag: mm.spinnerTag})
			}
			rendered := repoPane(mm, 80, 20)
			if !strings.Contains(rendered, "loading "+tt.want) {
				t.Errorf(
					"after %d ticks the pane should render %q; got:\n%s",
					tt.ticks, tt.want, rendered,
				)
			}
		})
	}
}

// TestSpinnerStaleTickRejected verifies a tick from a superseded chain does
// not advance the frame.
func TestSpinnerStaleTickRejected(t *testing.T) {
	t.Parallel()
	m := spinnerTestModel(t)

	m = updateWithMsg(m, tuikit.SpinnerTickMsg{Tag: m.spinnerTag + 1})
	if m.spinnerFrame != 0 {
		t.Errorf("spinnerFrame = %d, want 0 after a stale tick", m.spinnerFrame)
	}
}
