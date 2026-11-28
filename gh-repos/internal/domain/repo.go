package domain

import "time"

type RepoRow struct {
	ID              int64     `json:"id"`
	Owner           string    `json:"owner"`
	Name            string    `json:"name"`
	FullName        string    `json:"full_name"`
	Description     string    `json:"description"`
	Private         bool      `json:"private"`
	Visibility      string    `json:"visibility"`
	Fork            bool      `json:"fork"`
	Archived        bool      `json:"archived"`
	Template        bool      `json:"template"`
	Language        string    `json:"language"`
	StargazerCount  int       `json:"stargazer_count"`
	ForkCount       int       `json:"fork_count"`
	OpenIssuesCount int       `json:"open_issues_count"`
	SizeKB          int64     `json:"size_kb"`
	DefaultBranch   string    `json:"default_branch"`
	Topics          []string  `json:"topics"`
	License         string    `json:"license"`
	HTMLURL         string    `json:"html_url"`
	Homepage        string    `json:"homepage"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	PushedAt        time.Time `json:"pushed_at"`
}

func (r RepoRow) EffectiveVisibility() string {
	if r.Visibility != "" {
		return r.Visibility
	}
	if r.Private {
		return "private"
	}
	return "public"
}

func (r RepoRow) DisplayTitle() string {
	if r.Name != "" {
		return r.Name
	}
	return r.FullName
}

type RootEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

type RepoDetail struct {
	FullName        string      `json:"full_name"`
	ReadmeName      string      `json:"readme_name"`
	ReadmeContent   string      `json:"readme_content"`
	ReadmeSize      int64       `json:"readme_size"`
	ReadmeTruncated bool        `json:"readme_truncated"`
	RootEntries     []RootEntry `json:"root_entries"`
}
