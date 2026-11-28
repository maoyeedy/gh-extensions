package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// fixedTestNow is the frozen clock for toast tests so expiry values are exact
// literals instead of wall-clock windows.
func fixedTestNow() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) }

func TestStatusToastSetAndExpire(t *testing.T) {
	t.Parallel()
	svc := &fakeService{}
	m := newTestModel(svc)

	// Simulate a mutation completing.
	m2 := updateWithMsg(m, mutationDoneMsg{kind: modalConfirmDelete})
	if m2.statusMsg == "" {
		t.Error("statusMsg should be set after mutationDoneMsg success")
	}
	if want := fixedTestNow().Add(2 * time.Second); !m2.statusExpiry.Equal(want) {
		t.Errorf("statusExpiry = %v, want %v", m2.statusExpiry, want)
	}

	// Simulate expiry.
	m3 := updateWithMsg(m2, statusExpiredMsg{seq: m2.statusSeq})
	if m3.statusMsg != "" {
		t.Error("statusMsg should be cleared after statusExpiredMsg")
	}
}

// TestBulkDoneToastExpiryScalesWithFailures verifies that the toast set by a
// bulk operation expires exactly 2s after the (fixed) clock for a clean run
// and exactly 4s when any NWO failed.
func TestBulkDoneToastExpiryScalesWithFailures(t *testing.T) {
	t.Parallel()
	m := newLoadedModelWithClock(t, threeListsSvc(), fixedTestNow)

	// No failures -> 2s toast.
	m2 := updateWithMsg(m, bulkDoneMsg{verb: "added", succeeded: 2, failed: 0})
	if want := fixedTestNow().Add(2 * time.Second); !m2.statusExpiry.Equal(want) {
		t.Errorf("no-failure expiry = %v, want %v", m2.statusExpiry, want)
	}

	// Partial failure with named NWOs -> 4s toast.
	m3 := updateWithMsg(
		m2,
		bulkDoneMsg{verb: "removed", succeeded: 1, failed: 1, failedNWOs: []string{"owner/repo"}},
	)
	if want := fixedTestNow().Add(4 * time.Second); !m3.statusExpiry.Equal(want) {
		t.Errorf("failure expiry = %v, want %v", m3.statusExpiry, want)
	}
	if !m3.statusExpiry.After(m2.statusExpiry) {
		t.Errorf(
			"failure expiry %v should be strictly later than clean expiry %v",
			m3.statusExpiry,
			m2.statusExpiry,
		)
	}
}

// TestStatusToastDurations pins the two single-message toast kinds: a plain
// toast lasts 2s, an error toast 4s, and both seed the clear timer.
func TestStatusToastDurations(t *testing.T) {
	t.Parallel()
	m := newTestModel(&fakeService{})

	ok := m
	ok.setStatus("Copied repo URL.", false)
	if want := fixedTestNow().Add(2 * time.Second); !ok.statusExpiry.Equal(want) {
		t.Errorf("toast expiry = %v, want %v", ok.statusExpiry, want)
	}
	if ok.statusIsErr {
		t.Error("plain toast must not be an error")
	}

	bad := m
	bad.setStatus("Copy failed.", true)
	if want := fixedTestNow().Add(4 * time.Second); !bad.statusExpiry.Equal(want) {
		t.Errorf("error expiry = %v, want %v", bad.statusExpiry, want)
	}
	if !bad.statusIsErr {
		t.Error("error toast must set statusIsErr")
	}
}

// TestStatusClearSchedulesContractDurations pins the durations handed to the
// injected timer: every path that shows a toast must schedule the clear with
// the same value toastDuration encodes.
func TestStatusClearSchedulesContractDurations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		apply func(model) model
		want  time.Duration
	}{
		{
			name: "success toast",
			apply: func(m model) model {
				m.setStatus("Copied repo URL.", false)
				return m
			},
			want: 2 * time.Second,
		},
		{
			name: "bulk mutation with failures",
			apply: func(m model) model {
				return updateWithMsg(m, bulkDoneMsg{
					verb:       "removed",
					succeeded:  1,
					failed:     1,
					failedNWOs: []string{"owner/repo"},
				})
			},
			want: 4 * time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newTestModel(&fakeService{})
			var scheduled []time.Duration
			m.tick = func(d time.Duration, _ func(time.Time) tea.Msg) tea.Cmd {
				scheduled = append(scheduled, d)
				return nil
			}
			m = tt.apply(m)
			if len(scheduled) != 1 {
				t.Fatalf("clear timers scheduled = %v, want exactly 1", scheduled)
			}
			if scheduled[0] != tt.want {
				t.Errorf("scheduled clear in %v, want %v", scheduled[0], tt.want)
			}
		})
	}
}

// TestStatusClearFiresEndToEnd delivers the injected timer's message through
// the real update loop, proving the scheduled value clears the toast it was
// created for.
func TestStatusClearFiresEndToEnd(t *testing.T) {
	t.Parallel()
	m := newTestModel(&fakeService{})
	m.tick = func(_ time.Duration, f func(time.Time) tea.Msg) tea.Cmd {
		return func() tea.Msg { return f(time.Now()) }
	}

	cmd := m.setStatus("Copied repo URL.", false)
	if m.statusMsg == "" {
		t.Fatal("toast should be set before its clear fires")
	}
	if cmd == nil {
		t.Fatal("setStatus must schedule a clear")
	}

	m = updateWithMsg(m, cmd())
	if m.statusMsg != "" {
		t.Errorf("statusMsg after its own clear = %q, want empty", m.statusMsg)
	}
	if m.statusIsErr {
		t.Error("statusIsErr should reset with the cleared toast")
	}
}

// TestStatusStaleClearLeavesNewerToast covers the timer race: a toast replaced
// before its predecessor's timer fires keeps the newer message.
func TestStatusStaleClearLeavesNewerToast(t *testing.T) {
	t.Parallel()
	m := newTestModel(&fakeService{})
	m.tick = func(_ time.Duration, f func(time.Time) tea.Msg) tea.Cmd {
		return func() tea.Msg { return f(time.Now()) }
	}

	stale := m.setStatus("toast A", false)
	if stale == nil {
		t.Fatal("toast A must schedule a clear")
	}
	msgA := stale()

	m.setStatus("toast B", false)
	m = updateWithMsg(m, msgA)

	if m.statusMsg != "toast B" {
		t.Errorf("statusMsg after toast A's stale clear = %q, want %q", m.statusMsg, "toast B")
	}
}
