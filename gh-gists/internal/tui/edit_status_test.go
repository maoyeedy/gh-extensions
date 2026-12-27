package tui

import (
	"errors"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// TestEditStatusReportsWhatChanged: gh exits 0 whether or not the editor saved
// a change, so the toast follows the reloaded gist, not the exit code.
func TestEditStatusReportsWhatChanged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		after   func(*fakeTUIService)
		want    string
		wantErr bool
	}{
		{"saved", func(s *fakeTUIService) {
			g := s.details["g1"]
			g.UpdatedAt = g.UpdatedAt.Add(time.Second)
			s.details = map[string]domain.GistRow{"g1": g}
		}, "Updated gist g1.", false},
		{"closed without a change", func(*fakeTUIService) {}, "No changes to gist g1.", false},
		{"reload fails", func(s *fakeTUIService) {
			s.getErr = errors.New("offline")
		}, "reload after edit failed: offline", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc := sampleGistService()
			m := newLoadedModel(t, svc, 100, 24)
			tt.after(svc)
			m = updateWithMsg(t, m, editDoneMsg{gistID: "g1"})
			if m.statusMsg != tt.want || m.statusIsErr != tt.wantErr {
				t.Fatalf("status = %q (isErr=%v), want %q (isErr=%v)",
					m.statusMsg, m.statusIsErr, tt.want, tt.wantErr)
			}
		})
	}
}
