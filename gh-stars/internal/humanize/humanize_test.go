package humanize

import (
	"testing"
	"time"
)

func TestShortAge(t *testing.T) {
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
			if got := ShortAge(tt.value, now); got != tt.want {
				t.Fatalf("ShortAge(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
