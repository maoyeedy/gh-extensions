//go:build demo

package main

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/githubapi"
)

type demoService struct{}

func newService() githubapi.Service { return demoService{} }

func (demoService) Invalidate() {}

func (demoService) ListRepos(context.Context) ([]domain.RepoRow, error) {
	now := time.Now()
	return []domain.RepoRow{
		{
			ID:             1,
			Owner:          "harbor",
			Name:           "harbor-cli",
			FullName:       "harbor/harbor-cli",
			Description:    "Terminal launcher for daily workspaces",
			Visibility:     "public",
			Language:       "Go",
			License:        "MIT",
			StargazerCount: 248,
			SizeKB:         320,
			HTMLURL:        "https://github.com/harbor/harbor-cli",
			PushedAt:       now.Add(-35 * time.Minute),
			UpdatedAt:      now.Add(-40 * time.Minute),
			DefaultBranch:  "main",
			Topics:         []string{"cli", "terminal"},
		},
		{
			ID:             2,
			Owner:          "harbor",
			Name:           "night-market",
			FullName:       "harbor/night-market",
			Description:    "Shader playground and lighting studies",
			Visibility:     "private",
			Language:       "C#",
			StargazerCount: 3,
			SizeKB:         2048,
			HTMLURL:        "https://github.com/harbor/night-market",
			PushedAt:       now.Add(-5 * time.Hour),
			UpdatedAt:      now.Add(-6 * time.Hour),
			DefaultBranch:  "main",
		},
		{
			ID:             3,
			Owner:          "harbor",
			Name:           "paper-planes",
			FullName:       "harbor/paper-planes",
			Description:    "Small browser game about folding paper",
			Visibility:     "public",
			Language:       "TypeScript",
			License:        "Apache-2.0",
			StargazerCount: 17,
			SizeKB:         640,
			Fork:           true,
			HTMLURL:        "https://github.com/harbor/paper-planes",
			PushedAt:       now.Add(-26 * time.Hour),
			UpdatedAt:      now.Add(-26 * time.Hour),
			DefaultBranch:  "trunk",
		},
		{
			ID:             4,
			Owner:          "harbor",
			Name:           "field-notes",
			FullName:       "harbor/field-notes",
			Description:    "Notes from field recordings",
			Visibility:     "internal",
			Language:       "",
			StargazerCount: 0,
			SizeKB:         12,
			HTMLURL:        "https://github.com/harbor/field-notes",
			PushedAt:       now.Add(-3 * 24 * time.Hour),
			UpdatedAt:      now.Add(-3 * 24 * time.Hour),
			DefaultBranch:  "main",
		},
		{
			ID:             5,
			Owner:          "harbor",
			Name:           "pocket-kart",
			FullName:       "harbor/pocket-kart",
			Description:    "Tiny arcade racer",
			Visibility:     "public",
			Language:       "C++",
			License:        "BSD-3-Clause",
			StargazerCount: 1320,
			SizeKB:         51200,
			HTMLURL:        "https://github.com/harbor/pocket-kart",
			PushedAt:       now.Add(-9 * 24 * time.Hour),
			UpdatedAt:      now.Add(-8 * 24 * time.Hour),
			DefaultBranch:  "main",
			Topics:         []string{"gamedev", "arcade"},
		},
		{
			ID:             6,
			Owner:          "harbor",
			Name:           "museum-vr",
			FullName:       "harbor/museum-vr",
			Description:    "Walkthrough viewer for a small gallery",
			Visibility:     "private",
			Language:       "Rust",
			License:        "MIT",
			StargazerCount: 42,
			SizeKB:         960,
			Archived:       true,
			HTMLURL:        "https://github.com/harbor/museum-vr",
			PushedAt:       now.Add(-30 * 24 * time.Hour),
			UpdatedAt:      now.Add(-30 * 24 * time.Hour),
			DefaultBranch:  "main",
		},
		{
			ID:             7,
			Owner:          "harbor",
			Name:           "tower-prototype",
			FullName:       "harbor/tower-prototype",
			Description:    "",
			Visibility:     "public",
			Language:       "C#",
			StargazerCount: 8,
			SizeKB:         1280,
			HTMLURL:        "https://github.com/harbor/tower-prototype",
			PushedAt:       now.Add(-70 * 24 * time.Hour),
			UpdatedAt:      now.Add(-69 * 24 * time.Hour),
			DefaultBranch:  "main",
		},
	}, nil
}

func (demoService) GetRepoDetail(_ context.Context, owner, name string) (domain.RepoDetail, error) {
	full := owner + "/" + name
	entries := map[string][]domain.RootEntry{
		"harbor/harbor-cli": {
			{Name: ".github", Type: "dir"},
			{Name: "cmd", Type: "dir"},
			{Name: "internal", Type: "dir"},
			{Name: "docs", Type: "dir"},
			{Name: ".gitignore", Type: "file", Size: 310},
			{Name: "go.mod", Type: "file", Size: 245},
			{Name: "README.md", Type: "file", Size: 1840},
			{Name: "justfile", Type: "file", Size: 92},
		},
		"harbor/night-market": {
			{Name: "Assets", Type: "dir"},
			{Name: "Packages", Type: "dir"},
			{Name: "ProjectSettings", Type: "dir"},
			{Name: ".gitattributes", Type: "file", Size: 620},
			{Name: "README.md", Type: "file", Size: 410},
		},
		"harbor/paper-planes": {
			{Name: "public", Type: "dir"},
			{Name: "src", Type: "dir"},
			{Name: "index.html", Type: "file", Size: 620},
			{Name: "package.json", Type: "file", Size: 780},
			{Name: "README.md", Type: "file", Size: 1200},
		},
	}
	readmes := map[string]string{
		"harbor/harbor-cli": "# harbor\n\n![Harbor](docs/harbor.png)\n\nOpen the editor, the terminals and the services of a project with one command.\n\n## Install\n\n```sh\ngo install github.com/harbor/harbor-cli@latest\n```\n\n## Use\n\n- `harbor up` opens the workspace of this folder\n- `harbor list` shows every workspace\n\nWorkspaces are described in `harbor.toml`. See the [guide](docs/guide.md) for all settings.\n",
	}
	detail := domain.RepoDetail{FullName: full, RootEntries: entries[full]}
	if text, ok := readmes[full]; ok {
		detail.ReadmeName, detail.ReadmeContent = "README.md", text
	}
	return detail, nil
}
