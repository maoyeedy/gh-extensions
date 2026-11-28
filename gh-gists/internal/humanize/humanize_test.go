package humanize

import (
	"testing"
	"time"
)

func TestShortAge(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		ts   time.Time
		want string
	}{
		{name: "zero timestamp", ts: time.Time{}, want: "-"},
		{name: "future timestamp", ts: now.Add(48 * time.Hour), want: "2026-11-26"},
		{name: "seconds ago", ts: now.Add(-20 * time.Second), want: "now"},
		{name: "minutes ago", ts: now.Add(-15 * time.Minute), want: "15m ago"},
		{name: "hours ago", ts: now.Add(-5 * time.Hour), want: "5h ago"},
		{name: "days ago", ts: now.Add(-3 * 24 * time.Hour), want: "3d ago"},
		{name: "months ago", ts: now.Add(-65 * 24 * time.Hour), want: "2mo ago"},
		{name: "years ago", ts: now.Add(-400 * 24 * time.Hour), want: "1y ago"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := ShortAge(tc.ts, now); got != tc.want {
				t.Fatalf("ShortAge(%v) = %q, want %q", tc.ts, got, tc.want)
			}
		})
	}
}

func TestFileSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		size int64
		want string
	}{
		{name: "negative clamped to zero", size: -5, want: "0 B"},
		{name: "bytes", size: 512, want: "512 B"},
		{name: "kilobytes", size: 2048, want: "2.0 KB"},
		{name: "megabytes", size: 1572864, want: "1.5 MB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := FileSize(tc.size); got != tc.want {
				t.Fatalf("FileSize(%d) = %q, want %q", tc.size, got, tc.want)
			}
		})
	}
}
