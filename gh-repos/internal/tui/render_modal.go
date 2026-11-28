package tui

const (
	modalBorderOverhead = 6
	modalHMargin        = 8
)

func (m model) renderModalBox() string {
	mo := m.modal
	mo.height = m.height

	mo.width = 0
	contentW := maxLineWidth(mo.view())

	inner := contentW
	if avail := m.width - modalHMargin - modalBorderOverhead; inner > avail {
		inner = avail
	}
	if inner < 1 {
		inner = 1
	}

	mo.width = inner
	return styleModalBorder.Width(inner + modalBorderOverhead).Render(mo.view())
}
