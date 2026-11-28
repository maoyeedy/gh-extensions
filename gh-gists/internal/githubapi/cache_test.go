package githubapi

import (
	"context"
	"testing"
	"time"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

func TestCacheServiceHitExpiryAndInvalidate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	inner := &stubService{
		listFn: func() ([]domain.GistRow, error) {
			return []domain.GistRow{{ID: "g1", PrimaryFilename: "a.go"}}, nil
		},
		getFn: func(id string) (domain.GistRow, error) {
			return domain.GistRow{
				ID:    id,
				Files: []domain.GistFile{{Filename: "a.go", Content: "package a"}},
			}, nil
		},
	}

	svc := NewCacheServiceWithOptions(inner, CacheOptions{
		TTL: 5 * time.Minute,
		Now: func() time.Time { return now },
	})

	ctx := context.Background()
	list1, err := svc.ListGists(ctx)
	if err != nil {
		t.Fatalf("ListGists #1 error: %v", err)
	}
	list2, err := svc.ListGists(ctx)
	if err != nil {
		t.Fatalf("ListGists #2 error: %v", err)
	}
	for _, got := range [][]domain.GistRow{list1, list2} {
		if len(got) != 1 || got[0].ID != "g1" || got[0].PrimaryFilename != "a.go" {
			t.Fatalf("ListGists = %+v, want cached g1/a.go", got)
		}
	}
	if inner.listCalls != 1 {
		t.Fatalf("listCalls = %d, want 1 (cache hit)", inner.listCalls)
	}

	gist1, err := svc.GetGist(ctx, "g1")
	if err != nil {
		t.Fatalf("GetGist #1 error: %v", err)
	}
	gist2, err := svc.GetGist(ctx, "g1")
	if err != nil {
		t.Fatalf("GetGist #2 error: %v", err)
	}
	for _, got := range []domain.GistRow{gist1, gist2} {
		if got.ID != "g1" || len(got.Files) != 1 || got.Files[0].Content != "package a" {
			t.Fatalf("GetGist = %+v, want cached g1 content", got)
		}
	}
	if inner.getCalls != 1 {
		t.Fatalf("getCalls = %d, want 1 (cache hit)", inner.getCalls)
	}

	now = now.Add(6 * time.Minute)
	if _, err := svc.ListGists(ctx); err != nil {
		t.Fatalf("ListGists after TTL error: %v", err)
	}
	if inner.listCalls != 2 {
		t.Fatalf("listCalls after TTL = %d, want 2", inner.listCalls)
	}

	svc.(interface{ Invalidate() }).Invalidate()
	if _, err := svc.GetGist(ctx, "g1"); err != nil {
		t.Fatalf("GetGist after Invalidate error: %v", err)
	}
	if inner.getCalls != 2 {
		t.Fatalf("getCalls after Invalidate = %d, want 2", inner.getCalls)
	}

	if err := svc.DeleteGist(ctx, "g1"); err != nil {
		t.Fatalf("DeleteGist error: %v", err)
	}
	if _, err := svc.ListGists(ctx); err != nil {
		t.Fatalf("ListGists after DeleteGist error: %v", err)
	}
	if inner.listCalls != 3 {
		t.Fatalf("listCalls after DeleteGist = %d, want 3", inner.listCalls)
	}
}
