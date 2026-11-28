package tui

const headingRows = 3 // app header(1) + footer(1) + pane title(1)

func (m model) listPaneH() int {
	h := m.height - headingRows
	if m.listSearchActive && m.activePane == paneList {
		h--
	}
	return max(1, h)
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

// repoPaneH returns the effective number of scrollable repo rows in the repo
// pane after subtracting app chrome, pane title, and any active search bar.
func (m model) repoPaneH() int {
	h := m.height - headingRows
	if m.repoSearchActive && m.activePane == paneDetail {
		h--
	}
	return max(1, h)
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
