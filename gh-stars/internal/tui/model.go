package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
	"github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"
	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/ui"
)

type pane int

const (
	paneList pane = iota
	paneDetail
)

type model struct {
	svc           githubapi.Service
	openBrowser   func(string) error
	copyClipboard func(string) error
	// now is the injectable clock for status-toast expiry and age rendering,
	// wired from Options.Now; newModel defaults it to time.Now.
	now func() time.Time
	// tick schedules the status-clear timer; newModel wires it to tea.Tick.
	tick func(time.Duration, func(time.Time) tea.Msg) tea.Cmd
	ctx  context.Context

	activePane  pane
	lists       []domain.StarList
	focusedList *domain.StarList

	preloader *preloader

	listsLoading    bool
	opening         bool
	mutationPending bool

	listCursor int
	listOffset int
	repoCursor int
	repoOffset int

	sortLists sortListsKey
	sortRepos sortReposKey

	err error

	width  int
	height int

	modal        *modal
	statusMsg    string
	statusIsErr  bool
	statusExpiry time.Time
	statusSeq    int

	listSearchActive bool
	listSearchQuery  string
	repoSearchActive bool
	repoSearchQuery  string
	displayedLists   []domain.StarList
	displayedRepos   []domain.Repository

	selected map[string]struct{} // NameWithOwner of checked repos

	// Removed items stay hidden while GitHub reads still show the old state.
	hiddenLists map[string]time.Time
	hiddenRepos map[string]map[string]time.Time // list ID -> NameWithOwner -> removed at

	listsGen uint64

	cfg        modelConfig
	theme      ui.Theme
	input      textinput.Model
	spin       spinner.Model
	hover      string
	wheelLines int
	lastClick  struct {
		zone string
		at   time.Time
	}
}

func newModel(ctx context.Context, svc githubapi.Service, opts Options) model {
	if opts.Tick == nil {
		opts.Tick = tea.Tick
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	cfg := modelConfig{colors: opts.Colors}
	m := model{
		svc:           svc,
		openBrowser:   opts.OpenBrowser,
		copyClipboard: opts.CopyClipboard,
		now:           opts.Now,
		tick:          opts.Tick,
		ctx:           ctx,
		listsLoading:  true,
		preloader:     newPreloader(),
		cfg:           cfg,
		input:         ui.NewInput("Search lists"),
		spin:          spinner.New(spinner.WithSpinner(spinner.Line)),
		wheelLines:    opts.WheelLines,
	}
	if m.wheelLines == 0 {
		m.wheelLines = 3
	}
	m.applyTheme()
	return m
}

type modelConfig struct {
	colors ui.Colors
}

// setStatus shows a toast and schedules its clear. The duration is the single
// source of toast timing: statusExpiry and the clear timer derive from it.
func (m *model) setStatus(msg string, isErr bool) tea.Cmd {
	m.statusMsg = msg
	m.statusIsErr = isErr
	d := tuikit.ToastDuration(isErr)
	m.statusExpiry = m.now().Add(d)
	m.statusSeq++
	seq := m.statusSeq
	return m.tick(d, func(time.Time) tea.Msg {
		return statusExpiredMsg{seq: seq}
	})
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.cfg.colors.Ask(), m.spin.Tick, loadListsCmd(m.ctx, m.svc, m.listsGen))
}

func (m *model) applyTheme() {
	m.theme = m.cfg.colors.Theme()
	m.theme.StyleInput(&m.input)
}

func (m model) queryForActivePane() string {
	if m.activePane == paneList {
		return m.listSearchQuery
	}
	return m.repoSearchQuery
}

func (m model) placeholderForActivePane() string {
	if m.activePane == paneList {
		return "Search lists"
	}
	return "Search repositories"
}

func (m model) focusedLoading() bool {
	if m.listsLoading || m.mutationPending {
		return true
	}
	if e := m.repoPaneCacheEntry(); e != nil && e.state == repoCacheLoading {
		return true
	}
	return false
}
