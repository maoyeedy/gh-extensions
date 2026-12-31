package app

import (
	"slices"
	"strings"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type FilterMode int

const (
	FilterAll FilterMode = iota
	FilterPublic
	FilterPrivate
	FilterFork
	FilterArchived
	filterModeEnd
)

func (m FilterMode) Label() string {
	switch m {
	case FilterPublic:
		return "public"
	case FilterPrivate:
		return "private"
	case FilterFork:
		return "fork"
	case FilterArchived:
		return "archived"
	default:
		return "all"
	}
}

func (m FilterMode) Next() FilterMode {
	return FilterMode((int(m) + 1) % int(filterModeEnd))
}

func (m FilterMode) matches(r domain.RepoRow) bool {
	switch m {
	case FilterPublic:
		return r.EffectiveVisibility() == "public"
	case FilterPrivate:
		return r.EffectiveVisibility() == "private"
	case FilterFork:
		return r.Fork
	case FilterArchived:
		return r.Archived
	default:
		return true
	}
}

type parsedQuery struct {
	tokens []string
	terms  []string
}

func parseQuery(query string) parsedQuery {
	var pq parsedQuery
	for part := range strings.FieldsSeq(strings.ToLower(query)) {
		if strings.HasPrefix(part, "is:") ||
			strings.HasPrefix(part, "lang:") ||
			strings.HasPrefix(part, "language:") {
			pq.tokens = append(pq.tokens, part)
		} else {
			pq.terms = append(pq.terms, part)
		}
	}
	return pq
}

// SearchTerms returns the words of query that are looked for in the text of a
// repository, without its is: and lang: filters.
func SearchTerms(query string) []string { return parseQuery(query).terms }

// FilterRepos returns repos matching mode and query. Query supports tokens
// (is:public, is:private, is:internal, is:archived, is:active, is:fork,
// is:source, lang:<name>, language:<name>) plus case-insensitive substring
// terms across name, full name, description, language, and topics.
func FilterRepos(repos []domain.RepoRow, mode FilterMode, query string) []domain.RepoRow {
	pq := parseQuery(query)
	if mode == FilterAll && len(pq.tokens) == 0 && len(pq.terms) == 0 {
		return repos
	}

	var out []domain.RepoRow
	for _, r := range repos {
		if !mode.matches(r) {
			continue
		}
		if !repoMatchesQuery(r, pq) {
			continue
		}
		out = append(out, r)
	}
	return out
}

func repoMatchesQuery(r domain.RepoRow, pq parsedQuery) bool {
	for _, tok := range pq.tokens {
		if !repoMatchesToken(r, tok) {
			return false
		}
	}
	for _, term := range pq.terms {
		if !repoMatchesTerm(r, term) {
			return false
		}
	}
	return true
}

func repoMatchesToken(r domain.RepoRow, tok string) bool {
	switch tok {
	case "is:public":
		return r.EffectiveVisibility() == "public"
	case "is:private":
		return r.EffectiveVisibility() == "private"
	case "is:internal":
		return r.EffectiveVisibility() == "internal"
	case "is:archived":
		return r.Archived
	case "is:active":
		return !r.Archived
	case "is:fork":
		return r.Fork
	case "is:source":
		return !r.Fork
	}
	if val, ok := strings.CutPrefix(tok, "lang:"); ok {
		return langMatches(r.Language, val)
	}
	if val, ok := strings.CutPrefix(tok, "language:"); ok {
		return langMatches(r.Language, val)
	}
	return repoMatchesTerm(r, tok)
}

func langMatches(repoLang, want string) bool {
	if want == "" {
		return true
	}
	if repoLang == "" {
		return false
	}
	lower := strings.ToLower(repoLang)
	return lower == want || strings.HasPrefix(lower, want)
}

func repoMatchesTerm(r domain.RepoRow, term string) bool {
	if strings.Contains(strings.ToLower(r.Name), term) ||
		strings.Contains(strings.ToLower(r.FullName), term) ||
		strings.Contains(strings.ToLower(r.Description), term) ||
		strings.Contains(strings.ToLower(r.Language), term) {
		return true
	}
	return slices.ContainsFunc(r.Topics, func(topic string) bool {
		return strings.Contains(strings.ToLower(topic), term)
	})
}
