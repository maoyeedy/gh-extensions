package tui

// paneH is the number of visible rows in either pane, read from layout so the
// panes drawn and the panes scrolled agree.
func (m model) paneH() int {
	return max(1, m.layout().rows)
}

func (m model) listPaneH() int {
	return m.paneH()
}

func (m model) slideListOffset() model {
	paneH := m.listPaneH()
	if m.listCursor < m.listOffset {
		m.listOffset = m.listCursor
	} else if m.listCursor >= m.listOffset+paneH {
		m.listOffset = m.listCursor - paneH + 1
	}
	m.listOffset = clampInt(m.listOffset, 0, max(0, len(m.displayedLists)-paneH))
	return m
}

// repoPaneH is the same height as the list pane.
func (m model) repoPaneH() int {
	return m.paneH()
}

func (m model) slideRepoOffset() model {
	paneH := m.repoPaneH()
	if m.repoCursor < m.repoOffset {
		m.repoOffset = m.repoCursor
	} else if m.repoCursor >= m.repoOffset+paneH {
		m.repoOffset = m.repoCursor - paneH + 1
	}
	m.repoOffset = clampInt(m.repoOffset, 0, max(0, len(m.displayedRepos)-paneH))
	return m
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
