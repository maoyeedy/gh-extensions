package githubapi

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestRESTService(t *testing.T, fn roundTripFunc) *restService {
	t.Helper()
	client, err := api.NewRESTClient(api.ClientOptions{
		Host:      "github.com",
		AuthToken: "test-token",
		Transport: fn,
	})
	if err != nil {
		t.Fatalf("NewRESTClient error: %v", err)
	}
	return newRESTService(client)
}

func jsonResponse(req *http.Request, status int, body string, headers ...string) *http.Response {
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		h.Set(headers[i], headers[i+1])
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func TestRESTServiceListReposPaginationAndMapping(t *testing.T) {
	t.Parallel()

	var requests []string
	svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.Method+" "+req.URL.String())
		if req.URL.Query().Get("page") == "2" {
			return jsonResponse(req, http.StatusOK, `[
				{
					"id": 2,
					"name": "secret-notes",
					"full_name": "alice/secret-notes",
					"owner": {"login": "alice"},
					"description": "",
					"private": true,
					"visibility": "private",
					"fork": true,
					"archived": true,
					"is_template": false,
					"language": "",
					"stargazers_count": 0,
					"forks_count": 0,
					"open_issues_count": 1,
					"size": 12,
					"default_branch": "main",
					"topics": [],
					"license": null,
					"html_url": "https://github.com/alice/secret-notes",
					"created_at": "2026-11-10T00:00:00Z",
					"updated_at": "2026-11-11T00:00:00Z",
					"pushed_at": "2026-11-12T00:00:00Z"
				}
			]`), nil
		}
		return jsonResponse(
			req,
			http.StatusOK,
			`[
				{
					"id": 1,
					"name": "cli-tool",
					"full_name": "alice/cli-tool",
					"owner": {"login": "alice"},
					"description": "Fast CLI helper",
					"private": false,
					"visibility": "public",
					"fork": false,
					"archived": false,
					"is_template": true,
					"language": "Go",
					"stargazers_count": 42,
					"forks_count": 5,
					"open_issues_count": 2,
					"size": 512,
					"default_branch": "main",
					"topics": ["cli", "go"],
					"license": {"key": "mit", "name": "MIT License", "spdx_id": "MIT"},
					"html_url": "https://github.com/alice/cli-tool",
					"homepage": "https://example.com",
					"created_at": "2026-11-01T00:00:00Z",
					"updated_at": "2026-11-20T00:00:00Z",
					"pushed_at": "2026-11-21T00:00:00Z"
				}
			]`,
			"Link",
			`<https://api.github.com/user/repos?affiliation=owner&page=2&per_page=100>; rel="next"`,
		), nil
	})

	got, err := svc.ListRepos(context.Background())
	if err != nil {
		t.Fatalf("ListRepos error: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("requests = %v, want 2 pages", requests)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].FullName != "alice/cli-tool" || got[0].License != "MIT" || !got[0].Template {
		t.Fatalf("first repo mismatch: %+v", got[0])
	}
	if want := time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC); !got[0].PushedAt.Equal(want) {
		t.Fatalf("first repo PushedAt = %v, want %v", got[0].PushedAt, want)
	}
	if got[1].EffectiveVisibility() != "private" || !got[1].Fork || !got[1].Archived {
		t.Fatalf("second repo flags mismatch: %+v", got[1])
	}
}

func TestRESTServiceGetRepoDetailReadmeAndRootFallback(t *testing.T) {
	t.Parallel()

	t.Run("decodes base64 readme and sorts dirs before files", func(t *testing.T) {
		t.Parallel()

		readmeRaw := base64.StdEncoding.EncodeToString([]byte("# Hello\n\nBody.\n"))
		svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
			switch {
			case strings.HasSuffix(req.URL.Path, "/readme"):
				return jsonResponse(req, http.StatusOK, `{
					"name": "README.md",
					"size": 15,
					"encoding": "base64",
					"content": "`+readmeRaw+`"
				}`), nil
			case strings.HasSuffix(req.URL.Path, "/contents"):
				return jsonResponse(req, http.StatusOK, `[
					{"name": "zeta.go", "type": "file", "size": 120},
					{"name": "src", "type": "dir", "size": 0},
					{"name": "Alpha.md", "type": "file", "size": 30},
					{"name": "cmd", "type": "dir", "size": 0}
				]`), nil
			default:
				return jsonResponse(req, http.StatusNotFound, `{"message":"Not Found"}`), nil
			}
		})

		detail, err := svc.GetRepoDetail(context.Background(), "alice", "cli-tool")
		if err != nil {
			t.Fatalf("GetRepoDetail error: %v", err)
		}
		if detail.ReadmeName != "README.md" || detail.ReadmeContent != "# Hello\n\nBody.\n" {
			t.Fatalf("readme mismatch: %+v", detail)
		}
		wantOrder := []string{"cmd", "src", "Alpha.md", "zeta.go"}
		if len(detail.RootEntries) != len(wantOrder) {
			t.Fatalf("len(RootEntries) = %d, want %d", len(detail.RootEntries), len(wantOrder))
		}
		for i, want := range wantOrder {
			if detail.RootEntries[i].Name != want {
				t.Fatalf("RootEntries[%d] = %q, want %q", i, detail.RootEntries[i].Name, want)
			}
		}
	})

	t.Run("treats 404 readme and 404 contents as empty without error", func(t *testing.T) {
		t.Parallel()

		svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
			return jsonResponse(req, http.StatusNotFound, `{"message":"Not Found"}`), nil
		})

		detail, err := svc.GetRepoDetail(context.Background(), "alice", "empty-repo")
		if err != nil {
			t.Fatalf("GetRepoDetail should ignore 404 for readme/contents, got: %v", err)
		}
		if detail.ReadmeContent != "" || len(detail.RootEntries) != 0 {
			t.Fatalf("expected empty detail, got: %+v", detail)
		}
	})
}

func TestRESTServiceDeleteAndErrorNormalization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		headers    []string
		body       string
		wantTarget error
	}{
		{
			name:       "unauthorized maps to ErrAuth",
			status:     http.StatusUnauthorized,
			body:       `{"message":"Bad credentials"}`,
			wantTarget: domain.ErrAuth,
		},
		{
			name:       "forbidden rate limit maps to ErrRateLimited",
			status:     http.StatusForbidden,
			headers:    []string{"X-RateLimit-Remaining", "0"},
			body:       `{"message":"API rate limit exceeded"}`,
			wantTarget: domain.ErrRateLimited,
		},
		{
			name:       "not found maps to ErrNotFound",
			status:     http.StatusNotFound,
			body:       `{"message":"Not Found"}`,
			wantTarget: domain.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
				return jsonResponse(req, tc.status, tc.body, tc.headers...), nil
			})
			err := svc.DeleteRepo(context.Background(), "alice", "gone")
			if !errors.Is(err, tc.wantTarget) {
				t.Fatalf("err = %v, want errors.Is(_, %v)", err, tc.wantTarget)
			}
		})
	}
}
