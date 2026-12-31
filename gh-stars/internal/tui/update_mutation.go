package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m model) handleMutationDone(msg mutationDoneMsg) (tea.Model, tea.Cmd) {
	m.mutationPending = false
	if msg.err != nil {
		// Keep modal open, show error inline.
		if m.modal != nil {
			m.modal.submitting = false
			m.modal.submitErr = msg.err.Error()
		}
		return m, nil
	}
	// Fall back to the dialog's bound target when the message carries none.
	removedListID := msg.removedListID
	removedRepoNWO := msg.removedRepoNWO
	removedFromListID := msg.removedFromListID
	if removedListID == "" && removedRepoNWO == "" && m.modal != nil &&
		m.modal.kind == modalConfirmDelete && m.modal.bulkRetry == nil {
		if m.modal.repo.NameWithOwner != "" && m.modal.list.ID != "" {
			removedFromListID = m.modal.list.ID
			removedRepoNWO = m.modal.repo.NameWithOwner
		} else if m.modal.list.ID != "" {
			removedListID = m.modal.list.ID
		}
	}
	if removedListID != "" {
		(&m).hideRemovedList(removedListID)
		m.lists = m.filterHiddenLists(m.lists, m.now())
	}
	if removedFromListID != "" && removedRepoNWO != "" {
		(&m).hideRemovedRepo(removedFromListID, removedRepoNWO)
	}
	m.modal = nil
	if removedListID != "" || removedRepoNWO != "" {
		m = m.rebuildDisplayed()
	}
	statusMsg := msg.statusMsg
	if statusMsg == "" {
		statusMsg = "Done."
	}
	m.listsLoading = true
	m.listsGen++
	cmds := []tea.Cmd{loadListsCmd(m.ctx, m.svc, m.listsGen), m.setStatus(statusMsg, false)}
	// Invalidate repo cache for focused list and Unlisted.
	if m.focusedList != nil {
		m.preloader.deleteCacheEntry(m.focusedList.ID)
	}
	m.preloader.deleteCacheEntry(virtualUnlistedListID)
	m.syncUnlistedCount()
	// For repo-pane mutations, trigger re-fetch of the focused list.
	if m.activePane == paneDetail && m.focusedList != nil {
		m.preloader.setCacheEntry(m.focusedList.ID, &repoCacheEntry{
			state: repoCacheLoading,
			gen:   m.preloader.generation,
		})
		cmds = append(
			cmds,
			loadReposCmd(m.ctx, m.svc, m.focusedList.ID, m.preloader.generation),
		)
	}
	return m, tea.Batch(cmds...)
}

func (m model) handleBulkDone(msg bulkDoneMsg) (tea.Model, tea.Cmd) {
	m.mutationPending = false
	now := m.now()
	(&m).pruneHidden(now)
	attempted := msg.attemptedNWOs
	if len(attempted) == 0 {
		if m.modal != nil && len(m.modal.targets) > 0 {
			attempted = m.modal.targets
		} else if len(m.selected) > 0 {
			attempted = m.selectedNWOs()
		}
	}
	removeListIDs := msg.removeListIDs
	if len(removeListIDs) == 0 && m.modal != nil && m.modal.list.ID != "" {
		removeListIDs = []string{m.modal.list.ID}
	}
	if len(removeListIDs) == 0 && m.focusedList != nil && m.focusedList.ID != "" {
		removeListIDs = []string{m.focusedList.ID}
	}
	if msg.verb == "removed" && msg.succeeded > 0 &&
		len(attempted) > 0 && len(removeListIDs) > 0 {
		failed := make(map[string]struct{}, len(msg.failedNWOs))
		for _, nwo := range msg.failedNWOs {
			failed[nwo] = struct{}{}
		}
		for _, nwo := range attempted {
			if _, bad := failed[nwo]; bad {
				continue
			}
			for _, listID := range removeListIDs {
				(&m).hideRemovedRepo(listID, nwo)
			}
		}
	}
	m.selected = nil
	m.statusIsErr = false
	if msg.verb == "removed" && msg.succeeded > 0 {
		m = m.rebuildDisplayed()
	}
	switch {
	case msg.failed > 0 && m.modal != nil:
		m.statusMsg = ""
		m.modal.submitting = false
		m.modal.submitErr = ""
		m.modal.bulkFailure = &bulkFailureState{
			verb:       msg.verb,
			succeeded:  msg.succeeded,
			failedNWOs: append([]string(nil), msg.failedNWOs...),
		}
		if msg.succeeded == 0 {
			return m, nil
		}
	case msg.failed > 0:
		m.modal = nil
		names := msg.failedNWOs
		var failDetail string
		switch {
		case len(names) == 0:
			failDetail = ""
		case len(names) <= 3:
			failDetail = " (" + strings.Join(names, ", ") + ")"
		default:
			failDetail = " (" + strings.Join(
				names[:3],
				", ",
			) + fmt.Sprintf(
				", +%d more)",
				len(names)-3,
			)
		}
		m.statusMsg = fmt.Sprintf(
			"%d %s, %d failed%s",
			msg.succeeded,
			msg.verb,
			msg.failed,
			failDetail,
		)
		m.statusIsErr = true
	default:
		m.modal = nil
		m.statusMsg = fmt.Sprintf("%d repos %s.", msg.succeeded, msg.verb)
	}
	var cmds []tea.Cmd
	if m.statusMsg != "" {
		cmds = append(cmds, m.setStatus(m.statusMsg, m.statusIsErr))
	}
	m.listsLoading = true
	m.listsGen++
	cmds = append(cmds, loadListsCmd(m.ctx, m.svc, m.listsGen))
	// Invalidate repo cache for focused list and Unlisted.
	if m.focusedList != nil {
		m.preloader.deleteCacheEntry(m.focusedList.ID)
	}
	m.preloader.deleteCacheEntry(virtualUnlistedListID)
	m.syncUnlistedCount()
	if m.activePane == paneDetail && m.focusedList != nil {
		m.preloader.setCacheEntry(m.focusedList.ID, &repoCacheEntry{
			state: repoCacheLoading,
			gen:   m.preloader.generation,
		})
		cmds = append(
			cmds,
			loadReposCmd(m.ctx, m.svc, m.focusedList.ID, m.preloader.generation),
		)
	}
	return m, tea.Batch(cmds...)
}
