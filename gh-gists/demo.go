//go:build demo

package main

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
)

type demoService struct {
	gists   []domain.GistRow
	details map[string]domain.GistRow
}

func newService() githubapi.Service {
	now := time.Now()
	list := []domain.GistRow{
		{
			ID:              "a1b2c3d4e5f6",
			Description:     "Shell profile helpers",
			Public:          true,
			FileCount:       2,
			PrimaryFilename: "profile-helpers.sh",
			UpdatedAt:       now.Add(-35 * time.Minute),
			HTMLURL:         "https://gist.github.com/a1b2c3d4e5f6",
			Files: []domain.GistFile{
				{Filename: "profile-helpers.sh", Language: "Shell", Size: 1240},
				{Filename: "notes.md", Language: "Markdown", Size: 320},
			},
		},
		{
			ID:              "b2c3d4e5f6a1",
			Description:     "Prompt symbols and colour notes",
			Public:          false,
			FileCount:       1,
			PrimaryFilename: "prompt-notes.md",
			UpdatedAt:       now.Add(-4 * time.Hour),
			HTMLURL:         "https://gist.github.com/b2c3d4e5f6a1",
			Files:           []domain.GistFile{{Filename: "prompt-notes.md", Language: "Markdown", Size: 880}},
		},
		{
			ID:              "c3d4e5f6a1b2",
			Description:     "Regex cheatsheet for log lines",
			Public:          true,
			FileCount:       1,
			PrimaryFilename: "log-patterns.regex",
			UpdatedAt:       now.Add(-26 * time.Hour),
			HTMLURL:         "https://gist.github.com/c3d4e5f6a1b2",
			Files:           []domain.GistFile{{Filename: "log-patterns.regex", Language: "Text", Size: 520}},
		},
		{
			ID:              "d4e5f6a1b2c3",
			Description:     "",
			Public:          false,
			FileCount:       1,
			PrimaryFilename: "scratchpad.txt",
			UpdatedAt:       now.Add(-3 * 24 * time.Hour),
			HTMLURL:         "https://gist.github.com/d4e5f6a1b2c3",
			Files:           []domain.GistFile{{Filename: "scratchpad.txt", Language: "Text", Size: 160}},
		},
		{
			ID:              "e5f6a1b2c3d4",
			Description:     "Editor key bindings I keep forgetting",
			Public:          true,
			FileCount:       1,
			PrimaryFilename: "bindings.json",
			UpdatedAt:       now.Add(-8 * 24 * time.Hour),
			HTMLURL:         "https://gist.github.com/e5f6a1b2c3d4",
			Files:           []domain.GistFile{{Filename: "bindings.json", Language: "JSON", Size: 740}},
		},
		{
			ID:              "f6a1b2c3d4e5",
			Description:     "Window manager rules",
			Public:          false,
			FileCount:       2,
			PrimaryFilename: "rules.conf",
			UpdatedAt:       now.Add(-21 * 24 * time.Hour),
			HTMLURL:         "https://gist.github.com/f6a1b2c3d4e5",
			Files: []domain.GistFile{
				{Filename: "rules.conf", Language: "Text", Size: 420},
				{Filename: "README.md", Language: "Markdown", Size: 260},
			},
		},
	}
	details := map[string]domain.GistRow{}
	for i, g := range list {
		d := g
		d.Files = append([]domain.GistFile(nil), g.Files...)
		for j := range d.Files {
			switch d.Files[j].Language {
			case "Shell":
				d.Files[j].Content = "#!/usr/bin/env bash\n# Small helpers I source from my profile.\n\nmkcd() {\n  mkdir -p \"$1\" && cd \"$1\"\n}\n\nalias ports='ss -tulpn'\nalias recent='ls -lt | head'\n"
			case "Markdown":
				d.Files[j].Content = "# Prompt notes\n\n- Keep the path short\n- Show the branch when it is not main\n- Colour the status line by exit code\n"
			case "JSON":
				d.Files[j].Content = "{\n  \"editor\": \"keybindings\",\n  \"quickOpen\": \"ctrl+p\",\n  \"commandPalette\": \"ctrl+shift+p\"\n}\n"
			default:
				d.Files[j].Content = "sample line one\nsample line two\n"
			}
		}
		if i == 0 {
			d.Files[1].Content = "# Shell profile helpers\n\nTwo tiny functions and a pair of aliases for the commands I type most often.\n\n## Install\n\nSource the file from your shell profile.\n"
		}
		details[g.ID] = d
	}
	return &demoService{gists: list, details: details}
}

func (s *demoService) Invalidate() {}

func (s *demoService) ListGists(context.Context) ([]domain.GistRow, error) {
	return s.gists, nil
}

func (s *demoService) GetGist(_ context.Context, id string) (domain.GistRow, error) {
	if d, ok := s.details[id]; ok {
		return d, nil
	}
	return domain.GistRow{}, &domain.NotFoundError{Resource: "gist", ID: id}
}

func (s *demoService) DeleteGist(_ context.Context, id string) error {
	out := s.gists[:0]
	for _, g := range s.gists {
		if g.ID != id {
			out = append(out, g)
		}
	}
	s.gists = out
	delete(s.details, id)
	return nil
}
