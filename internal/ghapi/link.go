package ghapi

import "strings"

// ParseNextLink extracts the URL for rel="next" from an HTTP Link header.
func ParseNextLink(header string) string {
	if header == "" {
		return ""
	}
	for part := range strings.SplitSeq(header, ",") {
		sections := strings.Split(strings.TrimSpace(part), ";")
		if len(sections) < 2 {
			continue
		}
		rawURL := strings.TrimSpace(sections[0])
		if !strings.HasPrefix(rawURL, "<") || !strings.HasSuffix(rawURL, ">") {
			continue
		}
		for _, param := range sections[1:] {
			trimmed := strings.TrimSpace(param)
			if trimmed == `rel="next"` || trimmed == `rel='next'` || trimmed == "rel=next" {
				return rawURL[1 : len(rawURL)-1]
			}
		}
	}
	return ""
}
