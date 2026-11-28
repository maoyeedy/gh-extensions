package app

import (
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

type FilterMode int

const (
	FilterAll FilterMode = iota
	FilterPublic
	FilterSecret
	filterModeEnd
)

func (m FilterMode) Label() string {
	switch m {
	case FilterPublic:
		return "public"
	case FilterSecret:
		return "secret"
	default:
		return "all"
	}
}

func (m FilterMode) Next() FilterMode {
	return FilterMode((int(m) + 1) % int(filterModeEnd))
}

func (m FilterMode) matches(g domain.GistRow) bool {
	switch m {
	case FilterPublic:
		return g.Public
	case FilterSecret:
		return !g.Public
	default:
		return true
	}
}

// FilterGists returns gists matching query (case-insensitive substring) across
// primary filename, description, ID, and all file names/languages.
func FilterGists(gists []domain.GistRow, query string) []domain.GistRow {
	return FilterGistsByMode(gists, FilterAll, query)
}

// FilterGistsByMode returns gists matching mode and query.
func FilterGistsByMode(gists []domain.GistRow, mode FilterMode, query string) []domain.GistRow {
	q := strings.TrimSpace(strings.ToLower(query))
	if mode == FilterAll && q == "" {
		return gists
	}
	var out []domain.GistRow
	for _, g := range gists {
		if !mode.matches(g) {
			continue
		}
		if q != "" && !gistMatches(g, q) {
			continue
		}
		out = append(out, g)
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
