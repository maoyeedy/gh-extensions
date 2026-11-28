package githubapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"golang.org/x/sync/errgroup"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
)

const maxReadmePreviewBytes = 1 << 20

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

type restRepoOwner struct {
	Login string `json:"login"`
}

type restRepoLicense struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	SPDXID string `json:"spdx_id"`
}

type restRepo struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	FullName        string           `json:"full_name"`
	Owner           restRepoOwner    `json:"owner"`
	Description     string           `json:"description"`
	Private         bool             `json:"private"`
	Visibility      string           `json:"visibility"`
	Fork            bool             `json:"fork"`
	Archived        bool             `json:"archived"`
	IsTemplate      bool             `json:"is_template"`
	Language        string           `json:"language"`
	StargazersCount int              `json:"stargazers_count"`
	ForksCount      int              `json:"forks_count"`
	OpenIssuesCount int              `json:"open_issues_count"`
	Size            int64            `json:"size"`
	DefaultBranch   string           `json:"default_branch"`
	Topics          []string         `json:"topics"`
	License         *restRepoLicense `json:"license"`
	HTMLURL         string           `json:"html_url"`
	Homepage        string           `json:"homepage"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
	PushedAt        time.Time        `json:"pushed_at"`
}

type restReadme struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

type restContentEntry struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

func (s *restService) ListRepos(ctx context.Context) ([]domain.RepoRow, error) {
	var all []domain.RepoRow
	nextPath := "user/repos?affiliation=owner&sort=pushed&direction=desc&per_page=100"

	for nextPath != "" {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		resp, err := s.client.RequestWithContext(ctx, http.MethodGet, nextPath, nil)
		if err != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil, normalizeError(err)
		}

		page, linkHeader, readErr := decodeRepoListResponse(resp)
		if readErr != nil {
			return nil, readErr
		}
		for _, item := range page {
			all = append(all, toDomainRepo(item))
		}
		nextPath = parseNextLink(linkHeader)
	}

	return all, nil
}

func (s *restService) GetRepoDetail(
	ctx context.Context,
	owner, name string,
) (domain.RepoDetail, error) {
	if err := ctx.Err(); err != nil {
		return domain.RepoDetail{}, err
	}

	detail := domain.RepoDetail{
		FullName: owner + "/" + name,
	}

	var (
		readmeName      string
		readmeContent   string
		readmeSize      int64
		readmeTruncated bool
		entries         []domain.RootEntry
	)

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(2)

	g.Go(func() error {
		rn, rc, rs, rt, err := s.fetchReadme(gctx, owner, name)
		if err != nil {
			return err
		}
		readmeName = rn
		readmeContent = rc
		readmeSize = rs
		readmeTruncated = rt
		return nil
	})

	g.Go(func() error {
		re, err := s.fetchRootContents(gctx, owner, name)
		if err != nil {
			return err
		}
		entries = re
		return nil
	})

	if err := g.Wait(); err != nil {
		return domain.RepoDetail{}, err
	}

	detail.ReadmeName = readmeName
	detail.ReadmeContent = readmeContent
	detail.ReadmeSize = readmeSize
	detail.ReadmeTruncated = readmeTruncated
	detail.RootEntries = entries
	return detail, nil
}

func (s *restService) fetchReadme(
	ctx context.Context,
	owner, name string,
) (string, string, int64, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", "", 0, false, err
	}

	path := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/readme"
	resp, err := s.client.RequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if isHTTPNotFound(err) {
			return "", "", 0, false, nil
		}
		return "", "", 0, false, normalizeError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return "", "", 0, false, nil
	}
	if resp.StatusCode >= 400 {
		return "", "", 0, false, normalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		})
	}

	var raw restReadme
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return "", "", 0, false, err
	}

	truncated := raw.Size > maxReadmePreviewBytes
	content := raw.Content
	if strings.EqualFold(raw.Encoding, "base64") {
		cleaned := strings.NewReplacer("\n", "", "\r", "").Replace(raw.Content)
		decoded, decErr := base64.StdEncoding.DecodeString(cleaned)
		if decErr != nil {
			return "", "", 0, false, decErr
		}
		if len(decoded) > maxReadmePreviewBytes {
			decoded = decoded[:maxReadmePreviewBytes]
			truncated = true
		}
		content = string(decoded)
	} else if len(content) > maxReadmePreviewBytes {
		content = content[:maxReadmePreviewBytes]
		truncated = true
	}

	return raw.Name, content, raw.Size, truncated, nil
}

func (s *restService) fetchRootContents(
	ctx context.Context,
	owner, name string,
) ([]domain.RootEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	path := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name) + "/contents"
	resp, err := s.client.RequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if isHTTPNotFound(err) {
			return nil, nil
		}
		return nil, normalizeError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode >= 400 {
		return nil, normalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		})
	}

	var raw []restContentEntry
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	entries := make([]domain.RootEntry, 0, len(raw))
	for _, item := range raw {
		entries = append(entries, domain.RootEntry{
			Name: item.Name,
			Type: item.Type,
			Size: item.Size,
		})
	}

	slices.SortFunc(entries, func(a, b domain.RootEntry) int {
		aDir := a.Type == "dir"
		bDir := b.Type == "dir"
		if aDir != bDir {
			if aDir {
				return -1
			}
			return 1
		}
		if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.Name, b.Name)
	})

	return entries, nil
}

func (s *restService) DeleteRepo(ctx context.Context, owner, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	path := "repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
	resp, err := s.client.RequestWithContext(ctx, http.MethodDelete, path, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		return normalizeError(err)
	}
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if resp != nil && resp.StatusCode >= 400 {
		return normalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		})
	}
	return nil
}

func isHTTPNotFound(err error) bool {
	if errors.Is(err, domain.ErrNotFound) {
		return true
	}
	if httpErr, ok := errors.AsType[*api.HTTPError](err); ok {
		return httpErr.StatusCode == http.StatusNotFound
	}
	return false
}

func decodeRepoListResponse(resp *http.Response) ([]restRepo, string, error) {
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return nil, "", normalizeError(&api.HTTPError{
			StatusCode: resp.StatusCode,
			Headers:    resp.Header,
		})
	}

	var items []restRepo
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, "", err
	}
	return items, resp.Header.Get("Link"), nil
}

func toDomainRepo(item restRepo) domain.RepoRow {
	owner := item.Owner.Login
	if owner == "" {
		if o, _, ok := strings.Cut(item.FullName, "/"); ok {
			owner = o
		}
	}
	fullName := item.FullName
	if fullName == "" && owner != "" && item.Name != "" {
		fullName = owner + "/" + item.Name
	}

	var license string
	if item.License != nil {
		if item.License.SPDXID != "" && item.License.SPDXID != "NOASSERTION" {
			license = item.License.SPDXID
		} else {
			license = item.License.Name
		}
	}

	var topics []string
	if len(item.Topics) > 0 {
		topics = make([]string, len(item.Topics))
		copy(topics, item.Topics)
	}

	return domain.RepoRow{
		ID:              item.ID,
		Owner:           owner,
		Name:            item.Name,
		FullName:        fullName,
		Description:     item.Description,
		Private:         item.Private,
		Visibility:      item.Visibility,
		Fork:            item.Fork,
		Archived:        item.Archived,
		Template:        item.IsTemplate,
		Language:        item.Language,
		StargazerCount:  item.StargazersCount,
		ForkCount:       item.ForksCount,
		OpenIssuesCount: item.OpenIssuesCount,
		SizeKB:          item.Size,
		DefaultBranch:   item.DefaultBranch,
		Topics:          topics,
		License:         license,
		HTMLURL:         item.HTMLURL,
		Homepage:        item.Homepage,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
		PushedAt:        item.PushedAt,
	}
}

func parseNextLink(header string) string {
	if header == "" {
		return ""
	}
	for part := range strings.SplitSeq(header, ",") {
		sections := strings.Split(strings.TrimSpace(part), ";")
		if len(sections) < 2 {
			continue
		}
		rawURL := strings.TrimSpace(sections[0])
		if !strings.HasPrefix(rawURL, "<") || !strings.HasSuffix(rawURL, ">") {
			continue
		}
		for _, param := range sections[1:] {
			trimmed := strings.TrimSpace(param)
			if trimmed == `rel="next"` || trimmed == `rel='next'` || trimmed == "rel=next" {
				return rawURL[1 : len(rawURL)-1]
			}
		}
	}
	return ""
}
