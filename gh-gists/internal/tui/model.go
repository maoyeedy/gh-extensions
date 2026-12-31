package tui

import (
	"context"
	"os/exec"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

type pane int

const (
	paneList pane = iota
	paneDetail
)

type previewCacheKey struct {
	id    string
	width int
}

const previewCacheCap = 16

type modelConfig struct {
	colors ui.Colors
	tick   func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	now    func() time.Time
}

type model struct {
	ctx  context.Context
	app  *app.GistService
	opts Options
	cfg  modelConfig

	theme    ui.Theme
	w, h     int
	focus    pane
	hover    string
	modal    *modal
	input    textinput.Model
	spin     spinner.Model
	selected map[string]struct{}

	gists         []domain.GistRow
	filtered      []domain.GistRow
	listCursor    int
	listOffset    int
	previewOffset int
	filterMode    app.FilterMode
	noColor       bool
	deleting      bool
	previewCache  map[previewCacheKey][]string
	detailCache   map[string]domain.GistRow
	detailLoading map[string]bool
	detailErr     map[string]error
	reqSeq        int
	listSeq       int
	detailSeq     map[string]int

	loading      bool
	opening      bool
	err          error
	statusMsg    string
	statusIsErr  bool
	statusExpiry time.Time
	statusSeq    int

	lastClick struct {
		zone string
		at   time.Time
	}
}

func newModel(ctx context.Context, svc githubapi.Service, opts Options) model {
	if ctx == nil {
		ctx = context.Background()
	}
	cfg := modelConfig{colors: opts.Colors, now: opts.Now, tick: opts.Tick}
	if cfg.tick == nil {
		cfg.tick = tea.Tick
	}
	if cfg.now == nil {
		cfg.now = time.Now
	}
	if opts.WheelLines == 0 {
		opts.WheelLines = wheel.DefaultLines
	}
	m := model{
		ctx:           ctx,
		app:           app.NewGistService(svc),
		opts:          opts,
		cfg:           cfg,
		input:         ui.NewInput("Search gists"),
		spin:          spinner.New(spinner.WithSpinner(spinner.Line)),
		selected:      make(map[string]struct{}),
		previewCache:  make(map[previewCacheKey][]string),
		detailCache:   make(map[string]domain.GistRow),
		detailLoading: make(map[string]bool),
		detailErr:     make(map[string]error),
		reqSeq:        1,
		listSeq:       1,
		detailSeq:     make(map[string]int),
		loading:       true,
	}
	m.applyTheme()
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.cfg.colors.Ask(), m.spin.Tick, m.loadGistsCmdAt(m.listSeq))
}

func (m *model) applyTheme() {
	m.theme = m.cfg.colors.Theme()
	m.noColor = m.cfg.colors.NoColor
	m.theme.StyleInput(&m.input)
}

func (m model) now() time.Time { return m.cfg.now() }

func (m model) editCmd(id, filename string) *exec.Cmd {
	if m.opts.EditCommand != nil {
		return m.opts.EditCommand(id, filename)
	}
	if filename == "" {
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
	prev := ""
	if g, ok := m.focusedGist(); ok {
		prev = g.ID
	}
	m.filtered = app.FilterGistsByMode(m.gists, m.filterMode, m.input.Value())
	if len(m.filtered) == 0 {
		m.listCursor, m.listOffset, m.previewOffset = 0, 0, 0
		return
	}
	found := -1
	if prev != "" {
		for i, g := range m.filtered {
			if g.ID == prev {
				found = i
				break
			}
		}
	}
	if found >= 0 {
		if m.listCursor != found {
			m.previewOffset = 0
		}
		m.listCursor = found
		m.fit()
		return
	}
	m.listCursor = max(min(m.listCursor, len(m.filtered)-1), 0)
	m.previewOffset = 0
	m.fit()
}

func (m *model) fit() {
	lay := m.layout()
	if len(m.filtered) == 0 {
		m.listCursor, m.listOffset = 0, 0
		return
	}
	m.listCursor = max(0, min(m.listCursor, len(m.filtered)-1))
	m.listOffset = clampInt(m.listOffset, max(0, m.listCursor-lay.rows+1), m.listCursor)
}

func (m model) anySpinnerActive() bool {
	if m.loading || m.deleting {
		return true
	}
	for _, v := range m.detailLoading {
		if v {
			return true
		}
	}
	return false
}

func (m *model) setStatus(msg string, isErr bool) tea.Cmd {
	m.statusMsg = msg
	m.statusIsErr = isErr
	d := tuikit.ToastDuration(isErr)
	m.statusExpiry = m.now().Add(d)
	m.statusSeq++
	seq := m.statusSeq
	return m.cfg.tick(d, func(time.Time) tea.Msg { return statusExpiredMsg{seq: seq} })
}
