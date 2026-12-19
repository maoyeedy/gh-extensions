package tui

import (
	"context"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

type pane int

const (
	paneList pane = iota
	paneDetail
)

// previewCacheKey identifies one assembled preview body: the gist it was
// built from and the pane width its section rules and banners were rendered
// at. noColor is immutable after newModel, so it stays out of the key.
type previewCacheKey struct {
	id    string
	width int
}

// previewCacheCap bounds the assembled-line cache; when full it is dropped
// wholesale, mirroring the highlight memo. Only the focused gist is ever
// assembled, so entries accrue one per gist visited per width.
const previewCacheCap = 16

type model struct {
	ctx  context.Context
	app  *app.GistService
	opts Options

	gists         []domain.GistRow
	filtered      []domain.GistRow
	listCursor    int
	listOffset    int
	activePane    pane
	detailCache   map[string]domain.GistRow
	detailLoading map[string]bool
	detailErr     map[string]error
	previewCache  map[previewCacheKey][]string
	previewOffset int
	selected      map[string]struct{}

	searchActive bool
	searchQuery  string
	filterMode   app.FilterMode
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
	gistSvc := app.NewGistService(svc)
	if opts.Tick == nil {
		opts.Tick = tea.Tick
	}
	return model{
		ctx:           ctx,
		app:           gistSvc,
		opts:          opts,
		detailCache:   make(map[string]domain.GistRow),
		detailLoading: make(map[string]bool),
		detailErr:     make(map[string]error),
		previewCache:  make(map[previewCacheKey][]string, previewCacheCap),
		selected:      make(map[string]struct{}),
		loading:       true,
		noColor:       opts.NoColor,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tuikit.SpinnerStart(m.spinnerTag), m.loadGistsCmd())
}

func (m model) now() time.Time {
	if m.opts.Now != nil {
		return m.opts.Now()
	}
	return time.Now()
}

func (m model) editCmd(id, filename string) *exec.Cmd {
	if m.opts.EditCommand != nil {
		return m.opts.EditCommand(id, filename)
	}
	if filename == "" {
		// gh prompts "Edit which file?" for a multi-file gist.
		return exec.Command("gh", "gist", "edit", id)
	}
	return exec.Command("gh", "gist", "edit", id, "--filename="+filename)
}

func (m model) focusedGist() (domain.GistRow, bool) {
	if len(m.filtered) == 0 || m.listCursor < 0 || m.listCursor >= len(m.filtered) {
		return domain.GistRow{}, false
	}
	summary := m.filtered[m.listCursor]
	if detailed, ok := m.detailCache[summary.ID]; ok {
		return detailed, true
	}
	return summary, true
}

func (m *model) applyFilter() {
	prevID := ""
	if g, ok := m.focusedGist(); ok {
		prevID = g.ID
	}
	m.filtered = app.FilterGistsByMode(m.gists, m.filterMode, m.searchQuery)
	if len(m.filtered) == 0 {
		m.listCursor = 0
		m.listOffset = 0
		m.previewOffset = 0
		return
	}
	if prevID != "" {
		for i, g := range m.filtered {
			if g.ID == prevID {
				m.listCursor = i
				m.ensureListCursorVisible()
				return
			}
		}
	}
	m.listCursor = max(min(m.listCursor, len(m.filtered)-1), 0)
	m.previewOffset = 0
	m.ensureListCursorVisible()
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
	// header(1) + footer(1) + pane title(1) + pane subtitle/search bar(1)
	return max(1, m.height-4)
}

func (m model) previewBodyHeight() int {
	if m.height <= 0 {
		return 10
	}
	// header(1) + footer(1) + title(1) + rule(1) + subtitle(1)
	return max(1, m.height-5)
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
	return tuikit.SpinnerStart(m.spinnerTag)
}

func (m *model) setStatus(msg string, isErr bool) tea.Cmd {
	m.statusMsg = msg
	m.statusIsErr = isErr
	duration := tuikit.ToastDuration(isErr)
	m.statusExpiry = m.now().Add(duration)
	m.statusSeq++
	seq := m.statusSeq
	return m.opts.Tick(duration, func(time.Time) tea.Msg {
		return statusExpiredMsg{seq: seq}
	})
}
