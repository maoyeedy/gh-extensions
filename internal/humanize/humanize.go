// Package humanize provides shared human-readable formatting for timestamps,
// file sizes, and star counts.
package humanize

import (
	"fmt"
	"strconv"
	"time"
)

// ShortAge converts a timestamp to a compact relative-age string
// (e.g., "3d ago", "now", "2mo ago"). A zero timestamp returns "-".
func ShortAge(t, now time.Time) string {
	if t.IsZero() {
		return "-"
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if t.After(now) {
		return t.UTC().Format("2006-01-02")
	}
	duration := now.Sub(t)
	switch {
	case duration < time.Minute:
		return "now"
	case duration < time.Hour:
		return fmt.Sprintf("%dm ago", int(duration.Minutes()))
	case duration < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(duration.Hours()))
	case duration < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(duration.Hours()/24))
	case duration < 365*24*time.Hour:
		return fmt.Sprintf("%dmo ago", int(duration.Hours()/(24*30)))
	default:
		return fmt.Sprintf("%dy ago", int(duration.Hours()/(24*365)))
	}
}

// ShortAgeRFC3339 parses an RFC 3339 timestamp string and formats it with
// ShortAge. An empty value returns "-" and an unparseable string is returned
// as-is.
func ShortAgeRFC3339(value string, now time.Time) string {
	if value == "" {
		return "-"
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return ShortAge(parsed, now)
}

// FileSize formats a byte count into a human-readable size string.
func FileSize(n int64) string {
	if n < 0 {
		n = 0
	}
	const (
		kb = 1024
		mb = 1024 * 1024
		gb = 1024 * 1024 * 1024
	)
	switch {
	case n < kb:
		return fmt.Sprintf("%d B", n)
	case n < mb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	case n < gb:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/float64(gb))
	}
}

// FormatStars formats a stargazer count into a compact label (e.g., "42", "1.2k").
func FormatStars(n int) string {
	if n < 0 {
		n = 0
	}
	switch {
	case n >= 1_000_000:
		v := float64(n) / 1_000_000
		if v >= 10 {
			return fmt.Sprintf("%.0fm", v)
		}
		return fmt.Sprintf("%.1fm", v)
	case n >= 10_000:
		return fmt.Sprintf("%.0fk", float64(n)/1000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	default:
		return strconv.Itoa(n)
	}
}
