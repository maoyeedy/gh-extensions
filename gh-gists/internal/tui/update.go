package tui

import (
	"slices"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/maoyeedy/gh-extensions/internal/tuikit"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.cfg.colors.Handle(msg) {
		m.applyTheme()
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		if m.modal != nil && m.modal.kind == modalCopyFile {
			m.modal = nil // it was placed for the old size
		}
		m.fit()
	case tea.InterruptMsg:
		return m, tea.Quit
	case statusExpiredMsg:
		if msg.seq == m.statusSeq {
			m.statusMsg, m.statusIsErr = "", false
		}
	case spinner.TickMsg:
		if m.anySpinnerActive() {
			var cmd tea.Cmd
			m.spin, cmd = m.spin.Update(msg)
			return m, cmd
		}
	case gistsLoadedMsg:
		if msg.seq != m.listSeq {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			if len(m.gists) > 0 {
				return m, m.setStatus("Could not refresh: "+msg.err.Error(), true)
			}
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.gists = msg.gists
		m.invalidatePreviewLines()
		m.applyFilter()
		return m, m.ensureFocusedDetailCmd()
	case gistDetailLoadedMsg:
		if msg.seq != m.detailSeq[msg.id] {
			return m, nil
		}
		if msg.edit != nil {
			return m.applyEditDetail(msg)
		}
		delete(m.detailLoading, msg.id)
		if msg.err != nil {
			m.detailErr[msg.id] = msg.err
			return m, nil
		}
		delete(m.detailErr, msg.id)
		m.detailCache[msg.id] = msg.gist
		m.invalidatePreviewLines(msg.id)
		return m, nil
	case editRetryMsg:
		if m.detailSeq[msg.edit.id] != msg.edit.seq {
			return m, nil
		}
		edit := msg.edit
		cmd := m.loadDetailAfterEditCmd(edit.id, &edit)
		return m, cmd
	case editDoneMsg:
		if msg.err != nil {
			return m, m.setStatus("Could not edit: "+msg.err.Error(), true)
		}
		m.app.Invalidate()
		from := m.knownUpdatedAt(msg.gistID)
		baseline, hasBaseline := "", false
		if d, ok := m.detailCache[msg.gistID]; ok {
			baseline, hasBaseline = gistContent(d), true
		}
		delete(m.detailCache, msg.gistID)
		delete(m.detailErr, msg.gistID)
		delete(m.detailSeq, msg.gistID)
		m.invalidatePreviewLines(msg.gistID)
		m.loading = true
		edit := &editReq{
			id:          msg.gistID,
			from:        from,
			hasFrom:     !from.IsZero(),
			baseline:    baseline,
			hasBaseline: hasBaseline,
		}
		listCmd := m.startListLoad()
		detailCmd := m.loadDetailAfterEditCmd(msg.gistID, edit)
		return m, tea.Batch(m.spin.Tick, listCmd, detailCmd)
	case deleteDoneMsg:
		m.deleting = false
		for _, id := range msg.deleted {
			delete(m.selected, id)
			delete(m.detailCache, id)
			delete(m.detailErr, id)
			delete(m.detailLoading, id)
			delete(m.detailSeq, id)
		}
		if len(msg.deleted) > 0 {
			kept := m.gists[:0]
			for _, g := range m.gists {
				if !slices.Contains(msg.deleted, g.ID) {
					kept = append(kept, g)
				}
			}
			m.gists = kept
			m.applyFilter()
		}
		m.invalidatePreviewLines(msg.deleted...)
		m.app.Invalidate()
		m.loading = true
		statusCmd := m.setStatus(formatDeleteSummary(msg.deleted, msg.failed), len(msg.failed) > 0)
		listCmd := m.startListLoad()
		return m, tea.Batch(statusCmd, m.spin.Tick, listCmd)
	case tuikit.CopiedMsg:
		return m, m.setStatus(msg.Status())
	case openBrowserDoneMsg:
		m.opening = false
		if msg.err != nil {
			return m, m.setStatus("Could not open the browser: "+msg.err.Error(), true)
		}
		if m.statusMsg == "Opening in browser..." || m.statusMsg == "The browser is already opening" {
			m.statusMsg = ""
		}
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.PasteMsg:
		return m.handlePaste(msg)
	case tea.MouseClickMsg:
		return m.handleClick(msg)
	case tea.MouseWheelMsg:
		return m.handleWheel(msg)
	case tea.MouseMotionMsg:
		m.handleHover(msg.X, msg.Y)
	}
	return m, nil
}

// applyEditDetail checks a reload after an edit. Unchanged content is re-read
// up to three times, a second apart, without caching it meanwhile.
func (m model) applyEditDetail(msg gistDetailLoadedMsg) (tea.Model, tea.Cmd) {
	edit := *msg.edit
	if msg.err != nil {
		delete(m.detailLoading, msg.id)
		delete(m.detailCache, msg.id)
		delete(m.detailErr, msg.id)
		delete(m.detailSeq, msg.id)
		m.invalidatePreviewLines(msg.id)
		return m, m.setStatus("Could not load the edited gist: "+msg.err.Error(), true)
	}
	changed := (edit.hasFrom && msg.gist.UpdatedAt.After(edit.from)) ||
		(edit.hasBaseline && gistContent(msg.gist) != edit.baseline)
	if changed {
		delete(m.detailLoading, msg.id)
		delete(m.detailErr, msg.id)
		m.detailCache[msg.id] = msg.gist
		m.invalidatePreviewLines(msg.id)
		return m, m.setStatus("Updated "+cleanSingleLine(msg.gist.DisplayTitle()), false)
	}
	if edit.tries < 3 {
		edit.tries++
		edit.seq = msg.seq
		tick := m.cfg.tick(time.Second, func(time.Time) tea.Msg {
			return editRetryMsg{edit: edit}
		})
		return m, tea.Batch(m.spin.Tick, tick)
	}
	delete(m.detailLoading, msg.id)
	delete(m.detailErr, msg.id)
	m.detailCache[msg.id] = msg.gist
	m.invalidatePreviewLines(msg.id)
	return m, m.setStatus("No changes to "+cleanSingleLine(msg.gist.DisplayTitle()), false)
}
