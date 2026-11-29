package githubapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/internal/ghapi"
)

type restDoer interface {
	RequestWithContext(
		ctx context.Context,
		method string,
		path string,
		body io.Reader,
	) (*http.Response, error)
}

type restService struct {
	client restDoer
}

func newRESTService(client restDoer) *restService {
	return &restService{client: client}
}

type restGist struct {
	ID          string                  `json:"id"`
	Description string                  `json:"description"`
	Public      bool                    `json:"public"`
	Files       map[string]restGistFile `json:"files"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	HTMLURL     string                  `json:"html_url"`
}

type restGistFile struct {
	Filename  string `json:"filename"`
	Language  string `json:"language"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	RawURL    string `json:"raw_url"`
	Content   string `json:"content"`
}

func (s *restService) ListGists(ctx context.Context) ([]domain.GistRow, error) {
	var all []domain.GistRow
	nextPath := "gists?per_page=100"

	for nextPath != "" {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		resp, err := s.client.RequestWithContext(ctx, http.MethodGet, nextPath, nil)
		if err != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil, ghapi.NormalizeError(err, "gist")
		}

		page, linkHeader, readErr := decodeGistListResponse(resp)
		if readErr != nil {
			return nil, readErr
		}
		for _, item := range page {
			all = append(all, toDomainGist(item))
		}
		nextPath = ghapi.ParseNextLink(linkHeader)
	}

	return all, nil
}

func (s *restService) GetGist(ctx context.Context, id string) (domain.GistRow, error) {
	if err := ctx.Err(); err != nil {
		return domain.GistRow{}, err
	}

	path := "gists/" + url.PathEscape(id)
	resp, err := s.client.RequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		return domain.GistRow{}, ghapi.NormalizeError(err, "gist")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return domain.GistRow{}, ghapi.NormalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		}, "gist")
	}

	var item restGist
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return domain.GistRow{}, err
	}
	return toDomainGist(item), nil
}

func (s *restService) DeleteGist(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	path := "gists/" + url.PathEscape(id)
	resp, err := s.client.RequestWithContext(ctx, http.MethodDelete, path, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		return ghapi.NormalizeError(err, "gist")
	}
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if resp != nil && resp.StatusCode >= 400 {
		return ghapi.NormalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		}, "gist")
	}
	return nil
}

func decodeGistListResponse(resp *http.Response) ([]restGist, string, error) {
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, "", ghapi.NormalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		}, "gist")
	}

	var items []restGist
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, "", err
	}
	return items, resp.Header.Get("Link"), nil
}

func toDomainGist(item restGist) domain.GistRow {
	files := make([]domain.GistFile, 0, len(item.Files))
	for name, f := range item.Files {
		filename := f.Filename
		if filename == "" {
			filename = name
		}
		files = append(files, domain.GistFile{
			Filename:  filename,
			Language:  f.Language,
			Size:      f.Size,
			Truncated: f.Truncated,
			RawURL:    f.RawURL,
			Content:   f.Content,
		})
	}
	slices.SortFunc(files, func(a, b domain.GistFile) int {
		return strings.Compare(a.Filename, b.Filename)
	})

	primary := ""
	if len(files) > 0 {
		primary = files[0].Filename
	}

	return domain.GistRow{
		ID:              item.ID,
		Description:     item.Description,
		Public:          item.Public,
		FileCount:       len(files),
		PrimaryFilename: primary,
		Files:           files,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
		HTMLURL:         item.HTMLURL,
	}
}
