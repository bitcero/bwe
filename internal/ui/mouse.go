package ui

import (
	tea "charm.land/bubbletea/v2"
)

const wheelStep = 3

// hit returns the panel under a screen cell and the body line of that panel it
// falls on; the line is negative on the panel's top border.
func (m *Model) hit(x, y int) (panel, int, bool) {
	l := m.layout()
	const top = 2
	if !l.ok || y < top || y >= top+l.body {
		return 0, 0, false
	}
	midX := 2 + l.left
	rightX := midX + l.mid + 1
	switch {
	case x >= 1 && x < 1+l.left:
		return panelRepos, y - top - 1, true
	case x >= midX && x < midX+l.mid:
		upper := top + 3
		first, second, split := panelFiles, panelCommits, upper+l.filesHeight
		if m.detail.inCommit() {
			first, second, split = panelCommits, panelFiles, upper+l.commitsHeight
		}
		switch {
		case y >= split:
			return second, y - split - 1, true
		case y >= upper:
			return first, y - upper - 1, true
		}
	case x >= rightX && x < rightX+l.right:
		return panelDiff, y - top - 1, true
	}
	return 0, 0, false
}

func (m *Model) onClick(msg tea.MouseClickMsg) tea.Cmd {
	ms := msg.Mouse()
	if ms.Button != tea.MouseLeft {
		return nil
	}
	switch {
	case m.picker != nil:
		return m.pickerClick(ms.X, ms.Y)
	case m.palette != nil:
		return m.paletteClick(ms.X, ms.Y)
	}
	p, line, ok := m.hit(ms.X, ms.Y)
	if !ok {
		return nil
	}
	m.tree.editing = false
	m.focus = p
	switch p {
	case panelRepos:
		return m.clickRepo(line)
	case panelFiles:
		return m.clickFile(line)
	case panelCommits:
		return m.clickCommit(line)
	}
	return nil
}

func (m *Model) clickRepo(line int) tea.Cmd {
	if line == 0 {
		m.tree.editing = true
		return nil
	}
	i := m.tree.offset + line - 2
	if line < 2 || i >= len(m.tree.rows) || m.tree.rows[i].context {
		return nil
	}
	m.tree.cursor, m.tree.free = i, false
	return m.selectionChanged()
}

func (m *Model) clickFile(line int) tea.Cmd {
	d := &m.detail
	if line < 0 {
		return nil
	}
	rows := fileRows(d)
	fl := d.fileCursor()
	i := fl.offset + line
	if i >= len(rows) || rows[i].item < 0 {
		return nil
	}
	fl.cursor, fl.free = rows[i].item, false
	m.gens.file++
	return settle(settleFile, m.gens.file)
}

func (m *Model) clickCommit(line int) tea.Cmd {
	d := &m.detail
	n := d.commits.offset + line
	if line < 0 || n >= commitLines(d) {
		return nil
	}
	ahead := len(d.history.Ahead)
	if d.separator() && n >= ahead {
		if n == ahead {
			return nil
		}
		n--
	}
	c, ok := d.commitAt(n)
	if !ok {
		return nil
	}
	d.commits.cursor, d.commits.free = n, false
	return m.chooseCommit(c)
}

func (m *Model) pickerClick(x, y int) tea.Cmd {
	box := m.pickerBox()
	bw := width(box[0])
	bx := max((m.width-bw)/2, 0)
	by := max((m.height-len(box))/2, 0)
	row := y - by - 3
	if x < bx || x >= bx+bw || row < 0 || row >= len(m.pickerOptions()) {
		return nil
	}
	return m.pick(row)
}

func (m *Model) onWheel(msg tea.MouseWheelMsg) {
	ms := msg.Mouse()
	delta := wheelStep
	switch ms.Button {
	case tea.MouseWheelUp:
		delta = -wheelStep
	case tea.MouseWheelDown:
	default:
		return
	}
	if m.palette != nil {
		m.paletteWheel(delta / wheelStep)
		return
	}
	if m.picker != nil {
		return
	}
	p, _, ok := m.hit(ms.X, ms.Y)
	if !ok {
		return
	}
	switch p {
	case panelRepos:
		m.tree.offset += delta
		m.tree.free = true
	case panelFiles:
		fl := m.detail.fileCursor()
		fl.offset += delta
		fl.free = true
	case panelCommits:
		m.detail.commits.offset += delta
		m.detail.commits.free = true
	case panelDiff:
		m.diff.offset += delta
	}
}
