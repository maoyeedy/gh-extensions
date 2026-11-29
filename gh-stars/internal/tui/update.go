package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.err = msg.err
		m.listsLoading = false
		for k, e := range m.preloader.cache {
			if e.state == repoCacheLoading {
				m.preloader.setCacheEntry(k, &repoCacheEntry{
					state: repoCacheError,
					err:   msg.err,
					gen:   e.gen,
				})
			}
		}
		return m, nil

	case mutationDoneMsg:
		return m.handleMutationDone(msg)

	case bulkDoneMsg:
		return m.handleBulkDone(msg)

	case statusExpiredMsg:
		if msg.seq != m.statusSeq {
			// A timer from a superseded toast: ignore it.
			return m, nil
		}
		m.statusMsg = ""
		m.statusIsErr = false
		return m, nil

	case tuikit.SpinnerTickMsg:
		if msg.Tag != m.spinnerTag {
			// A tick from a superseded chain: ignore it.
			return m, nil
		}
		m.spinnerFrame = (m.spinnerFrame + 1) % len(tuikit.SpinnerFrames)
		m.spinnerTag++
		if !m.anyPending() {
			// Nothing in flight: let the chain die.
			return m, nil
		}
		tag := m.spinnerTag
		return m, m.tick(tuikit.SpinnerFPS, func(time.Time) tea.Msg {
			return tuikit.SpinnerTickMsg{Tag: tag}
		})

	case tea.KeyPressMsg:
		if tuikit.Matches(msg, keys.Quit) {
			return m, tea.Quit
		}
		if m.modal != nil {
			updated, cmd := m.modal.update(msg)
			if updated == nil && cmd != nil {
				// Modal signalled submit: keep it open in submitting state.
				m.modal.submitting = true
				m.modal.submitErr = ""
				m.modal.bulkFailure = nil
				m.mutationPending = true
				return m, tea.Batch(cmd, tuikit.SpinnerStart(m.spinnerTag))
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
