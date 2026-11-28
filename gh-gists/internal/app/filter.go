package app

import (
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// FilterGists returns gists matching query (case-insensitive substring) across
// primary filename, description, ID, and all file names/languages.
func FilterGists(gists []domain.GistRow, query string) []domain.GistRow {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return gists
	}
	var out []domain.GistRow
	for _, g := range gists {
		if gistMatches(g, q) {
			out = append(out, g)
		}
	}
	return out
}

func gistMatches(g domain.GistRow, q string) bool {
	if strings.Contains(strings.ToLower(g.ID), q) ||
		strings.Contains(strings.ToLower(g.PrimaryFilename), q) ||
		strings.Contains(strings.ToLower(g.Description), q) {
		return true
	}
	for _, f := range g.Files {
		if strings.Contains(strings.ToLower(f.Filename), q) ||
			strings.Contains(strings.ToLower(f.Language), q) {
			return true
		}
	}
	return false
}
