package tui

import (
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
	"github.com/maoyeedy/gh-extensions/internal/wheel"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.cfg.colors.Handle(msg) {
		m.applyTheme()
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case listsLoadedMsg:
		return m.handleListsLoaded(msg)

	case reposLoadedMsg:
		return m.handleReposLoaded(msg)

	case starredAtEnrichedMsg:
		return m.handleStarredAtEnriched(msg)

	case errMsg:
		if msg.gen != m.listsGen {
			return m, nil
		}
		m.err = msg.err
		m.listsLoading = false
		return m, nil

	case mutationDoneMsg:
		return m.handleMutationDone(msg)

	case bulkDoneMsg:
		return m.handleBulkDone(msg)

	case tuikit.CopiedMsg:
		return m, m.setStatus(msg.Status())

	case browserDoneMsg:
		m.opening = false
		if m.modal != nil {
			m.modal.opening = false
		}
		if msg.err != nil {
			return m, m.setStatus("Could not open the browser: "+msg.err.Error(), true)
		}
		if m.statusMsg == "Opening in browser..." || m.statusMsg == "The browser is already opening" {
			m.statusMsg = ""
		}
		return m, nil

	case statusExpiredMsg:
		if msg.seq != m.statusSeq {
			return m, nil
		}
		m.statusMsg = ""
		m.statusIsErr = false
		return m, nil

	case spinner.TickMsg:
		if !m.anyPending() && !m.listsLoading && !m.mutationPending {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case tea.PasteMsg:
		return m.handlePaste(msg)

	case tea.MouseClickMsg:
		return m.handleClick(msg)

	case tea.MouseWheelMsg:
		return m.handleWheel(msg)

	case tea.MouseMotionMsg:
		m.hover = m.frame().Hit(msg.X, msg.Y)
		return m, nil

	case tea.KeyPressMsg:
		if tuikit.Matches(msg, keys.Quit) {
			return m, tea.Quit
		}
		if m.modal != nil {
			updated, cmd := m.modal.update(msg)
			if updated == nil && cmd != nil {
				m.modal.submitting = true
				m.modal.submitErr = ""
				m.modal.bulkFailure = nil
				m.mutationPending = true
				return m, tea.Batch(cmd, m.spin.Tick)
			}
			m.modal = updated
			return m, cmd
		}
		if m.listSearchActive || m.repoSearchActive {
			return m.handleSearchKey(msg)
		}
		return m.handleKey(msg)
	}

	return m, nil
}

func (m model) handleClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	if m.layout().TooSmall {
		return m, nil
	}
	zone := m.frame().Hit(msg.X, msg.Y)
	kind, arg, _ := strings.Cut(zone, ":")
	double := false
	if msg.Button == tea.MouseLeft {
		var ok bool
		if double, ok = m.clicks.Press(zone, msg.X, msg.Y, m.now()); !ok {
			return m, nil
		}
	}
	if m.modal != nil {
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		switch {
		case m.modal.kind == modalHelp:
			m.modal = nil
			return m, nil
		case m.modal.kind == modalConfirmDelete && arg == "yes":
			return m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
		case m.modal.kind == modalConfirmDelete && arg == "no":
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		case arg == "open" || arg == "retry":
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		case arg == "close":
			return m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		}
		return m, nil
	}
	if msg.Button != tea.MouseLeft {
		return m, nil
	}
	if zone != "cmd:search" {
		m = m.endSearchInput()
	}
	switch kind {
	case "cmd":
		return m.runFooterCommand(arg)
	case "sort":
		return m.clickSort(arg)
	case "list":
		i := atoiStar(arg)
		if i < len(m.displayedLists) && m.listCursor != i {
			if m.listFocusFrozen() {
				return m, m.setStatus("Clear the selection to change lists", true)
			}
			cmd := (&m).focusList(i)
			m = m.slideListOffset()
			m.activePane = paneList
			if double {
				return m.activateRepoPaneWith(cmd)
			}
			return m, cmd
		}
		m.activePane = paneList
		if double {
			cmd := (&m).focusList(i)
			m = m.slideListOffset()
			return m.activateRepoPaneWith(cmd)
		}
		return m, nil
	case "repo":
		i := atoiStar(arg)
		m.activePane = paneDetail
		m.recordRepoCursor(i)
		m = m.slideRepoOffset()
		if double {
			return m.openFocusedRepoURL()
		}
		return m, nil
	}
	return m, nil
}

func (m model) activateRepoPaneWith(cmd tea.Cmd) (tea.Model, tea.Cmd) {
	next, c2 := m.activateRepoPane()
	return next, tea.Batch(cmd, c2)
}

func (m *model) recordRepoCursor(i int) {
	if i >= 0 && i < len(m.displayedRepos) {
		m.repoCursor = i
	}
}

func (m model) runFooterCommand(arg string) (tea.Model, tea.Cmd) {
	switch arg {
	case "/":
		return m.activateSearch()
	case "s":
		return m.cycleSort()
	case "?":
		m.modal = newHelpModal()
		return m, nil
	case "ctrl+d":
		return m.handleDelete()
	case "ctrl+y":
		return m.handleCopyURL()
	case "p":
		switch {
		case m.activePane == paneList && len(m.displayedLists) > 0:
			m.modal = newListDetailModal(m.displayedLists[m.listCursor])
		case m.activePane == paneDetail && len(m.displayedRepos) > 0:
			m.modal = newRepoDetailModal(m.displayedRepos[m.repoCursor], m.openBrowser)
		}
		return m, nil
	case "esc":
		return m.handleBack()
	case "space":
		return m.handleSelect()
	case "enter":
		return m.handleEnter()
	}
	return m, nil
}

func (m model) clickSort(arg string) (tea.Model, tea.Cmd) {
	id := atoiStar(arg)
	switch {
	case id >= 100 && id < 110:
		m.sortLists = sortListsKey(id - 100)
		m = m.rebuildDisplayed()
		return m, nil
	case id >= 200 && id < 210:
		m.sortRepos = sortReposKey(id - 200)
		m.displayedRepos = m.deriveRepos(m.currentRepos())
		return m, nil
	}
	return m, nil
}

func (m model) handleWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	lay := m.layout()
	if lay.TooSmall || m.modal != nil || m.listSearchActive || m.repoSearchActive {
		return m, nil
	}
	step := wheel.Step(m.wheelLines, lay.Rows)
	d := step
	if msg.Button == tea.MouseWheelUp {
		d = -step
	} else if msg.Button != tea.MouseWheelDown {
		return m, nil
	}
	overList := lay.single && m.activePane == paneList || !lay.single && msg.X <= lay.ListW
	if overList {
		n := len(m.displayedLists)
		m.listOffset = clampInt(m.listOffset+d, 0, max(0, n-lay.Rows))
		if m.listCursor < m.listOffset {
			m.listCursor = m.listOffset
		} else if m.listCursor >= m.listOffset+lay.Rows {
			m.listCursor = min(n-1, m.listOffset+lay.Rows-1)
		}
		return m, nil
	}
	n := len(m.displayedRepos)
	m.repoOffset = clampInt(m.repoOffset+d, 0, max(0, n-lay.Rows))
	if m.repoCursor < m.repoOffset {
		m.repoCursor = m.repoOffset
	} else if m.repoCursor >= m.repoOffset+lay.Rows {
		m.repoCursor = min(n-1, m.repoOffset+lay.Rows-1)
	}
	return m, nil
}

func atoiStar(s string) int {
	n := 0
	for i := range s {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}
