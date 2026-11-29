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
		t    time.Time
		want string
	}{
		{name: "zero", t: time.Time{}, want: "-"},
		{name: "future", t: now.Add(24 * time.Hour), want: "2026-11-25"},
		{name: "seconds", t: now.Add(-30 * time.Second), want: "now"},
		{name: "minutes", t: now.Add(-15 * time.Minute), want: "15m ago"},
		{name: "hours", t: now.Add(-5 * time.Hour), want: "5h ago"},
		{name: "days", t: now.Add(-3 * 24 * time.Hour), want: "3d ago"},
		{name: "months", t: now.Add(-65 * 24 * time.Hour), want: "2mo ago"},
		{name: "years", t: now.Add(-400 * 24 * time.Hour), want: "1y ago"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ShortAge(tc.t, now); got != tc.want {
				t.Fatalf("ShortAge() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShortAgeRFC3339(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"empty", "", "-"},
		{"unparseable echoes raw", "not-a-date", "not-a-date"},
		{"future renders date only", "2026-06-01T00:00:00Z", "2026-06-01"},
		{"under a minute", "2026-05-14T11:59:30Z", "now"},
		{"minutes", "2026-05-14T11:30:00Z", "30m ago"},
		{"hours", "2026-05-14T08:00:00Z", "4h ago"},
		{"days", "2026-05-12T12:00:00Z", "2d ago"},
		{"months", "2026-01-01T00:00:00Z", "4mo ago"},
		{"years", "2020-05-14T12:00:00Z", "6y ago"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ShortAgeRFC3339(tt.value, now); got != tt.want {
				t.Fatalf("ShortAgeRFC3339(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestFileSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		bytes int64
		want  string
	}{
		{name: "negative", bytes: -5, want: "0 B"},
		{name: "bytes", bytes: 512, want: "512 B"},
		{name: "kilobytes", bytes: 2048, want: "2.0 KB"},
		{name: "megabytes", bytes: 3 * 1024 * 1024, want: "3.0 MB"},
		{name: "gigabytes", bytes: 2 * 1024 * 1024 * 1024, want: "2.0 GB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := FileSize(tc.bytes); got != tc.want {
				t.Fatalf("FileSize(%d) = %q, want %q", tc.bytes, got, tc.want)
			}
		})
	}
}

func TestFormatStars(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		n    int
		want string
	}{
		{name: "negative", n: -1, want: "0"},
		{name: "zero", n: 0, want: "0"},
		{name: "small", n: 42, want: "42"},
		{name: "thousands", n: 1250, want: "1.2k"},
		{name: "ten thousands", n: 12400, want: "12k"},
		{name: "millions", n: 1500000, want: "1.5m"},
		{name: "ten millions", n: 12000000, want: "12m"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := FormatStars(tc.n); got != tc.want {
				t.Fatalf("FormatStars(%d) = %q, want %q", tc.n, got, tc.want)
			}
		})
	}
}
