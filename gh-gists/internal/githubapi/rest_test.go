package githubapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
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

func TestRESTServiceListGistsPaginationAndMapping(t *testing.T) {
	t.Parallel()

	var requests []string
	svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.Method+" "+req.URL.String())
		if req.URL.Query().Get("page") == "2" {
			return jsonResponse(req, http.StatusOK, `[
				{
					"id": "g2",
					"description": "",
					"public": false,
					"html_url": "https://gist.github.com/g2",
					"created_at": "2026-11-20T00:00:00Z",
					"updated_at": "2026-11-21T00:00:00Z",
					"files": {
						"secret.txt": {
							"filename": "secret.txt",
							"language": "Text",
							"size": 2000000,
							"truncated": true,
							"raw_url": "https://gist.githubusercontent.com/raw/secret.txt"
						}
					}
				}
			]`), nil
		}
		return jsonResponse(req, http.StatusOK, `[
			{
				"id": "g1",
				"description": "Line1\t\"quoted\"\nLine2",
				"public": true,
				"html_url": "https://gist.github.com/g1",
				"created_at": "2026-11-18T00:00:00Z",
				"updated_at": "2026-11-22T00:00:00Z",
				"files": {
					"z.go": {"filename": "z.go", "language": "Go", "size": 50},
					"a.md": {"filename": "a.md", "language": "Markdown", "size": 20}
				}
			}
		]`, "Link", `<https://api.github.com/gists?page=2&per_page=100>; rel="next", <https://api.github.com/gists?page=2>; rel="last"`), nil
	})

	got, err := svc.ListGists(context.Background())
	if err != nil {
		t.Fatalf("ListGists error: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("requests = %v, want 2 pages", requests)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].PrimaryFilename != "a.md" || got[0].FileCount != 2 || !got[0].Public {
		t.Fatalf("first gist mismatch: %+v", got[0])
	}
	if got[0].Description != "Line1\t\"quoted\"\nLine2" ||
		got[0].HTMLURL != "https://gist.github.com/g1" {
		t.Fatalf("first gist metadata mismatch: %+v", got[0])
	}
	if want := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC); !got[0].CreatedAt.Equal(want) {
		t.Fatalf("first gist CreatedAt = %v, want %v", got[0].CreatedAt, want)
	}
	if want := time.Date(2026, 11, 22, 0, 0, 0, 0, time.UTC); !got[0].UpdatedAt.Equal(want) {
		t.Fatalf("first gist UpdatedAt = %v, want %v", got[0].UpdatedAt, want)
	}
	if len(got[0].Files) != 2 ||
		got[0].Files[0].Filename != "a.md" ||
		got[0].Files[1].Filename != "z.go" {
		t.Fatalf("first gist files = %+v, want a.md then z.go", got[0].Files)
	}
	if got[1].Public || !got[1].Files[0].Truncated ||
		got[1].Description != "" ||
		got[1].HTMLURL != "https://gist.github.com/g2" {
		t.Fatalf("second gist mismatch: %+v", got[1])
	}
}

func TestRESTServiceGetAndDeleteGist(t *testing.T) {
	t.Parallel()

	var deletedPath string
	svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
		switch req.Method {
		case http.MethodGet:
			return jsonResponse(req, http.StatusOK, `{
				"id": "g1",
				"description": "hello",
				"public": true,
				"html_url": "https://gist.github.com/g1",
				"files": {
					"main.go": {
						"filename": "main.go",
						"language": "Go",
						"size": 15,
						"truncated": false,
						"content": "package main\n"
					}
				}
			}`), nil
		case http.MethodDelete:
			deletedPath = req.URL.Path
			return jsonResponse(req, http.StatusNoContent, ""), nil
		default:
			return jsonResponse(req, http.StatusMethodNotAllowed, "{}"), nil
		}
	})

	gist, err := svc.GetGist(context.Background(), "g1")
	if err != nil {
		t.Fatalf("GetGist error: %v", err)
	}
	if len(gist.Files) != 1 || gist.Files[0].Content != "package main\n" {
		t.Fatalf("GetGist files = %+v, want content populated", gist.Files)
	}

	if err := svc.DeleteGist(context.Background(), "g1"); err != nil {
		t.Fatalf("DeleteGist error: %v", err)
	}
	if deletedPath != "/gists/g1" {
		t.Fatalf("deletedPath = %q, want /gists/g1", deletedPath)
	}
}

func TestRESTServiceErrorNormalization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		headers []string
		wantErr error
	}{
		{
			name:    "401 maps to ErrAuth",
			status:  http.StatusUnauthorized,
			body:    `{"message":"Bad credentials"}`,
			wantErr: domain.ErrAuth,
		},
		{
			name:    "403 without rate limit maps to ErrAuth",
			status:  http.StatusForbidden,
			body:    `{"message":"Forbidden"}`,
			wantErr: domain.ErrAuth,
		},
		{
			name:    "403 with Retry-After maps to ErrRateLimited",
			status:  http.StatusForbidden,
			body:    `{"message":"Forbidden"}`,
			headers: []string{"Retry-After", "60"},
			wantErr: domain.ErrRateLimited,
		},
		{
			name:    "404 maps to ErrNotFound",
			status:  http.StatusNotFound,
			body:    `{"message":"Not Found"}`,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "429 maps to ErrRateLimited",
			status:  http.StatusTooManyRequests,
			body:    `{"message":"Too Many Requests"}`,
			headers: []string{"Retry-After", "30"},
			wantErr: domain.ErrRateLimited,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := newTestRESTService(t, func(req *http.Request) (*http.Response, error) {
				return jsonResponse(req, tc.status, tc.body, tc.headers...), nil
			})
			_, err := svc.GetGist(context.Background(), "missing")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("GetGist err = %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
		})
	}
}
