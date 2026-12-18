// Package humanize provides shared human-readable formatting for timestamps,
// file sizes, and star counts.
package humanize

import (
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
		return strconv.Itoa(int(duration.Minutes())) + "m ago"
	case duration < 24*time.Hour:
		return strconv.Itoa(int(duration.Hours())) + "h ago"
	case duration < 30*24*time.Hour:
		return strconv.Itoa(int(duration.Hours()/24)) + "d ago"
	case duration < 365*24*time.Hour:
		return strconv.Itoa(int(duration.Hours()/(24*30))) + "mo ago"
	default:
		return strconv.Itoa(int(duration.Hours()/(24*365))) + "y ago"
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
		return strconv.FormatInt(n, 10) + " B"
	case n < mb:
		return strconv.FormatFloat(float64(n)/float64(kb), 'f', 1, 64) + " KB"
	case n < gb:
		return strconv.FormatFloat(float64(n)/float64(mb), 'f', 1, 64) + " MB"
	default:
		return strconv.FormatFloat(float64(n)/float64(gb), 'f', 1, 64) + " GB"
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
			return strconv.FormatFloat(v, 'f', 0, 64) + "m"
		}
		return strconv.FormatFloat(v, 'f', 1, 64) + "m"
	case n >= 10_000:
		return strconv.FormatFloat(float64(n)/1000, 'f', 0, 64) + "k"
	case n >= 1_000:
		return strconv.FormatFloat(float64(n)/1000, 'f', 1, 64) + "k"
	default:
		return strconv.Itoa(n)
	}
}
