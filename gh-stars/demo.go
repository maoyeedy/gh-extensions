//go:build demo

package main

import (
	"context"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
)

type demoService struct{}

func newService() githubapi.Service { return &demoService{} }

func (*demoService) Invalidate() {}

func (*demoService) listsDemo() []domain.StarList {
	now := time.Now()
	return []domain.StarList{
		{
			ID:          "UL_demo1",
			Name:        "Unity",
			RepoCount:   6,
			LastAddedAt: now.Add(-2 * time.Hour).Format(time.RFC3339),
			URL:         "https://github.com/stars/unity",
		},
		{
			ID:          "UL_demo2",
			Name:        "Shaders",
			RepoCount:   4,
			LastAddedAt: now.Add(-3 * 24 * time.Hour).Format(time.RFC3339),
			URL:         "https://github.com/stars/shaders",
		},
		{
			ID:          "UL_demo3",
			Name:        "C#",
			RepoCount:   3,
			LastAddedAt: now.Add(-9 * 24 * time.Hour).Format(time.RFC3339),
			URL:         "https://github.com/stars/csharp",
		},
		{
			ID:          "UL_demo4",
			Name:        "Tools",
			RepoCount:   2,
			LastAddedAt: now.Add(-14 * 24 * time.Hour).Format(time.RFC3339),
			URL:         "https://github.com/stars/tools",
		},
	}
}

func reposDemo() []domain.Repository {
	now := time.Now()
	p := func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
	return []domain.Repository{
		{
			ID:             "R1",
			NameWithOwner:  "north/vertex-tools",
			Language:       "C#",
			StargazerCount: 1500,
			PushedAt:       p(2 * time.Hour),
			StarredAt:      p(2 * time.Hour),
			URL:            "https://github.com/north/vertex-tools",
		},
		{
			ID:             "R2",
			NameWithOwner:  "north/kit-bash",
			Language:       "C#",
			StargazerCount: 2000,
			PushedAt:       p(20 * time.Hour),
			StarredAt:      p(5 * time.Hour),
			URL:            "https://github.com/north/kit-bash",
		},
		{
			ID:             "R3",
			NameWithOwner:  "paper/soft-shadows",
			Language:       "ShaderLab",
			StargazerCount: 3500,
			PushedAt:       p(3 * 24 * time.Hour),
			StarredAt:      p(24 * time.Hour),
			URL:            "https://github.com/paper/soft-shadows",
		},
		{
			ID:             "R4",
			NameWithOwner:  "paper/fog-cards",
			Language:       "C++",
			StargazerCount: 31,
			PushedAt:       p(12 * 24 * time.Hour),
			StarredAt:      p(2 * 24 * time.Hour),
			URL:            "https://github.com/paper/fog-cards",
		},
		{
			ID:             "R5",
			NameWithOwner:  "loom/ui-kit",
			Language:       "C#",
			StargazerCount: 950,
			PushedAt:       p(30 * 24 * time.Hour),
			StarredAt:      p(4 * 24 * time.Hour),
			URL:            "https://github.com/loom/ui-kit",
		},
		{
			ID:             "R6",
			NameWithOwner:  "loom/grid-helper",
			Language:       "C#",
			StargazerCount: 120,
			PushedAt:       p(40 * 24 * time.Hour),
			StarredAt:      p(6 * 24 * time.Hour),
			URL:            "https://github.com/loom/grid-helper",
		},
		{
			ID:             "R7",
			NameWithOwner:  "orchard/tile-maps",
			Language:       "C#",
			StargazerCount: 840,
			PushedAt:       p(8 * 24 * time.Hour),
			StarredAt:      p(8 * 24 * time.Hour),
			URL:            "https://github.com/orchard/tile-maps",
		},
		{
			ID:             "R8",
			NameWithOwner:  "orchard/audio-mix",
			Language:       "TypeScript",
			StargazerCount: 64,
			PushedAt:       p(50 * 24 * time.Hour),
			StarredAt:      p(9 * 24 * time.Hour),
			URL:            "https://github.com/orchard/audio-mix",
		},
	}
}

func (*demoService) ListStarLists(context.Context, ...domain.ListOptions) ([]domain.StarList, error) {
	return (&demoService{}).listsDemo(), nil
}

func (*demoService) ListRepositories(
	_ context.Context,
	listID string,
	_ ...domain.ListOptions,
) ([]domain.Repository, error) {
	all := reposDemo()
	switch listID {
	case "UL_demo1":
		return all[:6], nil
	case "UL_demo2":
		return all[2:6], nil
	case "UL_demo3":
		return all[:3], nil
	case "UL_demo4":
		return all[4:], nil
	}
	return all, nil
}

func (*demoService) ListStarredRepositories(context.Context, ...domain.ListOptions) ([]domain.Repository, error) {
	return reposDemo()[4:], nil
}

func (*demoService) GetRepositoryMemberships(context.Context, string) (string, []string, error) {
	return "", nil, nil
}

func (*demoService) DeleteStarList(context.Context, string) error { return nil }

func (*demoService) UpdateRepositoryLists(context.Context, string, []string) error { return nil }
