package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/githubapi"
)

type pane int

const (
	paneList pane = iota
	paneDetail
)

type previewTab int

const (
	tabFiles previewTab = iota
	tabReadme
)

type model struct {
	ctx  context.Context
	app  *app.RepoService
	opts Options

	repos               []domain.RepoRow
	filtered            []domain.RepoRow
	listCursor          int
	listOffset          int
	activePane          pane
	fullscreen          bool
	sortKey             sortKey
	filterMode          app.FilterMode
	detailCache         map[string]domain.RepoDetail
	detailLoading       map[string]bool
	detailErr           map[string]error
	previewTab          previewTab
	preFullscreenTab    previewTab
	hasPreFullscreenTab bool
	previewOffset       int
	selected            map[string]struct{}

	searchActive bool
	searchQuery  string
	modal        *modal

	loading      bool
	deleting     bool
	err          error
	statusMsg    string
	statusIsErr  bool
	statusExpiry time.Time
	statusSeq    int

	width        int
	height       int
	spinnerFrame int
	spinnerTag   int
	noColor      bool
}

func newModel(ctx context.Context, svc githubapi.Service, opts Options) model {
	if ctx == nil {
		ctx = context.Background()
	}
	repoSvc := app.NewRepoService(svc)
	if opts.Tick == nil {
		opts.Tick = tea.Tick
	}
	return model{
		ctx:           ctx,
		app:           repoSvc,
		opts:          opts,
		detailCache:   make(map[string]domain.RepoDetail),
		detailLoading: make(map[string]bool),
		detailErr:     make(map[string]error),
		selected:      make(map[string]struct{}),
		loading:       true,
		noColor:       opts.NoColor,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinnerStart(), m.loadReposCmd())
}

func (m model) now() time.Time {
	if m.opts.Now != nil {
		return m.opts.Now()
	}
	return time.Now()
}

func (m model) focusedRepo() (domain.RepoRow, bool) {
	if len(m.filtered) == 0 || m.listCursor < 0 || m.listCursor >= len(m.filtered) {
		return domain.RepoRow{}, false
	}
	return m.filtered[m.listCursor], true
}

func (m model) focusedDetail() (domain.RepoDetail, bool) {
	r, ok := m.focusedRepo()
	if !ok {
		return domain.RepoDetail{}, false
	}
	detail, cached := m.detailCache[r.FullName]
	return detail, cached
}

func (m *model) applyFilterAndSort() {
	prevFullName := ""
	if r, ok := m.focusedRepo(); ok {
		prevFullName = r.FullName
	}
	filtered := app.FilterRepos(m.repos, m.filterMode, m.searchQuery)
	out := make([]domain.RepoRow, len(filtered))
	copy(out, filtered)
	sortRepos(out, m.sortKey)
	m.filtered = out

	if len(m.filtered) == 0 {
		m.listCursor = 0
		m.listOffset = 0
		m.previewOffset = 0
		m.resetPreviewTabForFocused()
		return
	}
	if prevFullName != "" {
		for i, r := range m.filtered {
			if r.FullName == prevFullName {
				m.listCursor = i
				m.ensureListCursorVisible()
				return
			}
		}
	}
	m.listCursor = max(min(m.listCursor, len(m.filtered)-1), 0)
	m.previewOffset = 0
	m.resetPreviewTabForFocused()
	m.ensureListCursorVisible()
}

func (m *model) resetPreviewTabForFocused() {
	m.hasPreFullscreenTab = false
	if m.fullscreen {
		if detail, ok := m.focusedDetail(); ok && detail.ReadmeContent != "" {
			m.previewTab = tabReadme
			return
		}
	}
	m.previewTab = tabFiles
}

func (m *model) clampCursor() {
	if len(m.filtered) == 0 {
		m.listCursor = 0
		m.listOffset = 0
		return
	}
	if m.listCursor >= len(m.filtered) {
		m.listCursor = len(m.filtered) - 1
	}
	if m.listCursor < 0 {
		m.listCursor = 0
	}
	m.ensureListCursorVisible()
}

func (m model) listBodyHeight() int {
	if m.height <= 0 {
		return 10
	}
	// header(1) + footer(1) + pane title(1) + pane separator/search bar(1)
	return max(1, m.height-4)
}

func (m model) previewBodyHeight() int {
	if m.height <= 0 {
		return 10
	}
	// header(1) + footer(1) + title(1) + rule(1) + meta(1) + desc(1) + tab strip(1)
	h := m.height - 7
	if r, ok := m.focusedRepo(); ok {
		if d, cached := m.detailCache[r.FullName]; cached &&
			m.previewTab == tabReadme &&
			d.ReadmeTruncated {
			h--
		}
	}
	return max(1, h)
}

func cleanSingleLine(s string) string {
	if s == "" {
		return ""
	}
	return strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s))
}

func (m *model) ensureListCursorVisible() {
	vis := m.listBodyHeight()
	if m.listCursor < m.listOffset {
		m.listOffset = m.listCursor
	}
	if m.listCursor >= m.listOffset+vis {
		m.listOffset = m.listCursor - vis + 1
	}
	if m.listOffset < 0 {
		m.listOffset = 0
	}
}

func (m model) anySpinnerActive() bool {
	if m.loading || m.deleting {
		return true
	}
	for _, loading := range m.detailLoading {
		if loading {
			return true
		}
	}
	return false
}

func (m *model) restartSpinner() tea.Cmd {
	m.spinnerTag++
	return m.spinnerStart()
}

// toastDuration is the single source of toast timing: success clears after 2s,
// failure after 4s, whether one action failed or a bulk action partly failed.
func toastDuration(isErr bool) time.Duration {
	if isErr {
		return 4 * time.Second
	}
	return 2 * time.Second
}

func (m *model) setStatus(msg string, isErr bool) tea.Cmd {
	m.statusMsg = msg
	m.statusIsErr = isErr
	duration := toastDuration(isErr)
	m.statusExpiry = m.now().Add(duration)
	m.statusSeq++
	seq := m.statusSeq
	return m.opts.Tick(duration, func(time.Time) tea.Msg {
		return statusExpiredMsg{seq: seq}
	})
}
