package tui

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/maoyeedy/gh-extensions/gh-repos/internal/app"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-repos/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

type pane int

const (
	paneList pane = iota
	paneDetail
)

type modelConfig struct {
	colors ui.Colors
	tick   func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	now    func() time.Time
}

type model struct {
	ctx  context.Context
	app  *app.RepoService
	opts Options
	cfg  modelConfig

	theme ui.Theme
	w, h  int
	focus pane
	hover string
	modal *modal
	input textinput.Model
	spin  spinner.Model

	repos         []domain.RepoRow
	filtered      []domain.RepoRow
	listCursor    int
	listOffset    int
	previewOffset int
	sortKey       sortKey
	sortDesc      bool
	filterMode    app.FilterMode
	detailCache   map[string]domain.RepoDetail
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
		app:           app.NewRepoService(svc),
		opts:          opts,
		cfg:           cfg,
		input:         ui.NewInput("Search repositories"),
		spin:          spinner.New(spinner.WithSpinner(spinner.Line)),
		detailCache:   make(map[string]domain.RepoDetail),
		detailLoading: make(map[string]bool),
		detailErr:     make(map[string]error),
		reqSeq:        1,
		listSeq:       1,
		detailSeq:     make(map[string]int),
		sortDesc:      true,
		loading:       true,
	}
	m.applyTheme()
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.cfg.colors.Ask(), m.spin.Tick, m.loadReposCmdAt(m.listSeq))
}

func (m *model) applyTheme() {
	m.theme = m.cfg.colors.Theme()
	m.theme.StyleInput(&m.input)
}

func (m model) now() time.Time { return m.cfg.now() }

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
	d, ok := m.detailCache[r.FullName]
	return d, ok
}

func (m *model) applyFilterAndSort() {
	prev := ""
	if r, ok := m.focusedRepo(); ok {
		prev = r.FullName
	}
	filtered := app.FilterRepos(m.repos, m.filterMode, m.input.Value())
	out := make([]domain.RepoRow, len(filtered))
	copy(out, filtered)
	sortRepos(out, m.sortKey, m.sortDesc)
	m.filtered = out
	if len(m.filtered) == 0 {
		m.listCursor, m.listOffset, m.previewOffset = 0, 0, 0
		return
	}
	found := -1
	if prev != "" {
		for i, r := range m.filtered {
			if r.FullName == prev {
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
	} else {
		m.listCursor = max(0, min(m.listCursor, len(m.filtered)-1))
		m.listOffset = clampInt(m.listOffset, max(0, m.listCursor-lay.rows+1), m.listCursor)
	}
}

func (m model) anySpinnerActive() bool {
	if m.loading {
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

func cleanSingleLine(s string) string {
	return strings.TrimSpace(ansi.Strip(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)))
}
