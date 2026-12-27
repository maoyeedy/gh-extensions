package tui

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestStatusToastDurations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		isErr      bool
		want       time.Duration
		wantPrefix string
	}{
		{
			name:       "success toast expires in 2s",
			isErr:      false,
			want:       2 * time.Second,
			wantPrefix: "\u2713 message",
		},
		{
			name:       "failure toast expires in 4s",
			isErr:      true,
			want:       4 * time.Second,
			wantPrefix: "error: message",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var tickDelay time.Duration
			m := newModel(t.Context(), sampleGistService(), Options{
				Now: fixedTestNow,
				Tick: func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd {
					tickDelay = d
					return nil
				},
			})
			m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 100, Height: 24})
			m.setStatus("message", tc.isErr)
			if got := m.statusExpiry.Sub(fixedTestNow()); got != tc.want {
				t.Fatalf("statusExpiry delta = %v, want %v", got, tc.want)
			}
			if tickDelay != tc.want {
				t.Fatalf("tick delay = %v, want %v", tickDelay, tc.want)
			}
			footer := stripANSI(m.renderFooterView())
			if !strings.Contains(footer, tc.wantPrefix) {
				t.Fatalf("footer toast = %q, want prefix %q", footer, tc.wantPrefix)
			}
		})
	}
}

func TestActionsCopyOpenEditAndDelete(t *testing.T) {
	t.Parallel()

	t.Run("ctrl+y copies HTMLURL and sets transient toast", func(t *testing.T) {
		t.Parallel()

		var copied string
		m := newLoadedModel(t, sampleGistService(), 100, 24, func(o *Options) {
			o.CopyClipboard = func(text string) error {
				copied = text
				return nil
			}
		})
		m = updateWithMsg(t, m, keyMsg("ctrl+y"))
		if copied != "https://gist.github.com/g1" {
			t.Fatalf("copied = %q, want https://gist.github.com/g1", copied)
		}
		if m.statusMsg != "Copied gist URL." || m.statusIsErr {
			t.Fatalf("statusMsg=%q err=%v", m.statusMsg, m.statusIsErr)
		}
		// Expiry clears statusMsg cleanly.
		m = updateWithMsg(t, m, statusExpiredMsg{seq: m.statusSeq})
		if m.statusMsg != "" {
			t.Fatalf("statusMsg should clear after statusExpiredMsg, got %q", m.statusMsg)
		}
	})

	t.Run("o opens browser and surfaces errors", func(t *testing.T) {
		t.Parallel()

		var opened string
		m := newLoadedModel(t, sampleGistService(), 100, 24, func(o *Options) {
			o.OpenBrowser = func(url string) error {
				opened = url
				return errors.New("no browser")
			}
		})
		m = updateWithMsg(t, m, keyMsg("o"))
		if opened != "https://gist.github.com/g1" {
			t.Fatalf("opened = %q", opened)
		}
		if !m.statusIsErr || !strings.Contains(m.statusMsg, "no browser") {
			t.Fatalf("expected error toast, got %q (isErr=%v)", m.statusMsg, m.statusIsErr)
		}
	})

	t.Run(
		"e on a multi-file gist lets gh prompt for the file and invalidates on exit",
		func(t *testing.T) {
			t.Parallel()

			svc := sampleGistService()
			var gotID, gotFile string
			m := newLoadedModel(t, svc, 100, 24, func(o *Options) {
				o.EditCommand = func(id, filename string) *exec.Cmd {
					gotID = id
					gotFile = filename
					return exec.Command("true")
				}
			})
			m = updateWithMsg(t, m, keyMsg("right"))

			next, cmd := m.Update(keyMsg("e"))
			m = next.(model)
			if cmd == nil {
				t.Fatalf("expected ExecProcess cmd from e")
			}
			if gotID != "g1" || gotFile != "" {
				t.Fatalf("edit args = (%q, %q), want (g1, \"\")", gotID, gotFile)
			}

			// Simulate the editor saving a change.
			saved := svc.details["g1"]
			saved.UpdatedAt = saved.UpdatedAt.Add(time.Hour)
			svc.details["g1"] = saved
			m = updateWithMsg(t, m, editDoneMsg{gistID: "g1", err: nil})
			if svc.invalidated != 1 {
				t.Fatalf("invalidated = %d, want 1", svc.invalidated)
			}
			if m.statusMsg != "Updated gist g1." || m.statusIsErr {
				t.Fatalf("status = %q (isErr=%v)", m.statusMsg, m.statusIsErr)
			}
		},
	)

	t.Run("single delete confirms with y and cancels with n or esc", func(t *testing.T) {
		t.Parallel()

		svc := sampleGistService()
		m := newLoadedModel(t, svc, 100, 24)

		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		if m.modal == nil || m.modal.kind != modalConfirmDelete {
			t.Fatalf("expected confirm delete modal")
		}
		prompt := m.modal.view()
		if !strings.Contains(prompt, `Delete gist "alpha.go" (g1)?`) {
			t.Fatalf("unexpected modal text:\n%s", prompt)
		}
		if !strings.Contains(prompt, "This cannot be undone.") {
			t.Fatalf("modal must state irreversibility:\n%s", prompt)
		}
		// Hint grammar is shared with gh-stars: keys live on the hint
		// line, not inline in the question, and cancel folds n with esc.
		if got := stripANSI(prompt); !strings.Contains(got, "y confirm  n/esc cancel") {
			t.Fatalf("confirm hint = %q, want %q", got, "y confirm  n/esc cancel")
		}

		// Cancel with n.
		m = updateWithMsg(t, m, keyMsg("n"))
		if m.modal != nil || len(svc.deleted) != 0 {
			t.Fatalf("expected cancel on n")
		}

		// Cancel with esc.
		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		m = updateWithMsg(t, m, keyMsg("esc"))
		if m.modal != nil || len(svc.deleted) != 0 {
			t.Fatalf("expected cancel on esc")
		}

		// Reopen and confirm with y.
		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		m = updateWithMsg(t, m, keyMsg("y"))
		if !slices.Equal(svc.deleted, []string{"g1"}) {
			t.Fatalf("deleted = %v, want [g1]", svc.deleted)
		}
		if svc.invalidated != 1 || len(m.filtered) != 2 {
			t.Fatalf(
				"post-delete state: invalidated=%d remaining=%d",
				svc.invalidated,
				len(m.filtered),
			)
		}
	})

	t.Run("bulk delete reports partial failure and clamps cursor", func(t *testing.T) {
		t.Parallel()

		svc := sampleGistService()
		svc.deleteErrs = map[string]error{"g2": errors.New("forbidden")}
		m := newLoadedModel(t, svc, 100, 24)

		// Select g2 and g3 via space.
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("space"))
		m = updateWithMsg(t, m, keyMsg("down"))
		m = updateWithMsg(t, m, keyMsg("space"))

		view := m.renderContent()
		if !strings.Contains(view, "[2 selected]") {
			t.Fatalf("expected selection count chip in title:\n%s", view)
		}

		m = updateWithMsg(t, m, keyMsg("ctrl+d"))
		if m.modal == nil ||
			!strings.Contains(m.modal.view(), "Delete 2 selected gists?") ||
			!strings.Contains(m.modal.view(), "This cannot be undone.") {
			t.Fatalf("expected bulk confirm prompt, got: %+v", m.modal)
		}

		m = updateWithMsg(t, m, keyMsg("y"))
		if !slices.Equal(svc.deleted, []string{"g3"}) {
			t.Fatalf("deleted = %v, want [g3]", svc.deleted)
		}
		if _, stillSelected := m.selected["g2"]; !stillSelected {
			t.Fatalf("failed g2 should remain selected")
		}
		if _, cleared := m.selected["g3"]; cleared {
			t.Fatalf("deleted g3 should be removed from selected")
		}
		if !m.statusIsErr || m.statusMsg != "Deleted 1, failed 1 gist(s)." {
			t.Fatalf("status = %q (isErr=%v)", m.statusMsg, m.statusIsErr)
		}
		if m.listCursor != 1 {
			t.Fatalf("cursor should clamp to last remaining row 1, got %d", m.listCursor)
		}
	})

	t.Run("modal below 40x20 refuses box cleanly", func(t *testing.T) {
		t.Parallel()

		m := newLoadedModel(t, sampleGistService(), 39, 19)
		m = updateWithMsg(t, m, keyMsg("?"))
		m = updateWithMsg(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
		if m.modal == nil {
			t.Fatalf("modal should still be open when resized back")
		}
	})
}

func TestDefaultEditCmdUsesFilenameFlag(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		id       string
		filename string
		wantArgs []string
	}{
		{
			name:     "normal filename",
			id:       "g1",
			filename: "beta.md",
			wantArgs: []string{"gh", "gist", "edit", "g1", "--filename=beta.md"},
		},
		{
			name:     "no filename lets gh prompt",
			id:       "g1",
			filename: "",
			wantArgs: []string{"gh", "gist", "edit", "g1"},
		},
		{
			name:     "leading-dash filename",
			id:       "g1",
			filename: "-notes.txt",
			wantArgs: []string{"gh", "gist", "edit", "g1", "--filename=-notes.txt"},
		},
	}

	m := newModel(t.Context(), sampleGistService(), Options{})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cmd := m.editCmd(tc.id, tc.filename)
			if !slices.Equal(cmd.Args, tc.wantArgs) {
				t.Fatalf("cmd.Args = %q, want %q", cmd.Args, tc.wantArgs)
			}
			if cmd.Stdin != nil || cmd.Stdout != nil || cmd.Stderr != nil {
				t.Fatalf("expected nil stdio so tea.ExecProcess wires real console handles")
			}
		})
	}
}
