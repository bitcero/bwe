package ui

const (
	minWidth  = 100
	minHeight = 16
)

type layout struct {
	ok            bool
	left          int
	mid           int
	right         int
	body          int
	legend        [][]seg
	hint          [][]seg
	reposBody     int
	filesHeight   int
	filesBody     int
	commitsHeight int
	commitsBody   int
	diffMeta      int
	diffBody      int
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}

func (m *Model) layout() layout {
	l := layout{ok: m.width >= minWidth && m.height >= minHeight}
	if !l.ok {
		return l
	}
	inner := m.width - 2
	l.left = max(inner*22/100, 28)
	l.mid = max(inner*28/100, 36)
	l.right = inner - l.left - l.mid - 2
	l.body = m.height - 4

	l.legend = wrapSegs(m.legendItems(), l.left-4)
	if m.tree.filter != "" {
		l.hint = wrapWords(m.t.FilterHint, l.left-4, muted)
	}
	l.reposBody = max(l.body-2-2-1-len(l.legend)-len(l.hint), 1)

	d := &m.detail
	midPanels := l.body - 3
	if d.inCommit() {
		l.commitsHeight = midPanels / 2
		l.filesHeight = midPanels - l.commitsHeight
	} else {
		l.filesHeight = clamp(max(len(fileRows(d)), 1)+2, 3, midPanels/2)
		l.commitsHeight = midPanels - l.filesHeight
	}
	l.filesBody = max(l.filesHeight-2, 1)
	l.commitsBody = max(l.commitsHeight-2, 1)

	l.diffMeta = 1
	if d.inCommit() {
		l.diffMeta = 3
	}
	if m.search.active() {
		l.diffMeta++
	}
	l.diffBody = max(l.body-2-l.diffMeta, 1)
	return l
}

func (m *Model) fitScroll() {
	l := m.layout()
	if !l.ok {
		return
	}
	if m.palette != nil {
		m.fitPalette()
	}
	m.tree.offset = visible(m.tree.offset, m.tree.cursor, l.reposBody, len(m.tree.rows), m.tree.free)

	d := &m.detail
	rows := fileRows(d)
	fl := d.fileCursor()
	at := 0
	for i, r := range rows {
		if r.item == fl.cursor {
			at = i
			break
		}
	}
	fl.offset = visible(fl.offset, at, l.filesBody, len(rows), fl.free)
	headers := 0
	for at-headers > 0 && rows[at-headers-1].header() {
		headers++
	}
	if !fl.free && fl.offset > at-headers {
		fl.offset = max(at-headers, at-l.filesBody+1, 0)
	}

	cl := &d.commits
	cl.cursor = clamp(cl.cursor, 0, max(d.commitCount()-1, 0))
	cl.offset = visible(cl.offset, commitLine(d, cl.cursor), l.commitsBody, commitLines(d), cl.free)

	if m.diff.loaded && m.diff.wrap.width != l.right-2 {
		m.diff.wrap = wrapDiff(&m.diff.data, l.right-2)
		m.search.dirty = true
	}
	switch {
	case !m.diff.loaded:
		m.search.hits = m.search.hits[:0]
	case m.search.dirty:
		m.refreshHits()
	}
	m.diff.offset = clamp(m.diff.offset, 0, max(len(m.diff.wrap.rows)-l.diffBody, 0))
}

// visible keeps the cursor line on screen unless the list was scrolled freely
// with the mouse wheel.
func visible(offset, at, height, total int, free bool) int {
	if !free && at < offset {
		offset = at
	}
	if !free && at >= offset+height {
		offset = at - height + 1
	}
	return clamp(offset, 0, max(total-height, 0))
}

func commitLine(d *detail, i int) int {
	if d.separator() && i >= len(d.history.Ahead) {
		return i + 1
	}
	return i
}

func commitLines(d *detail) int {
	n := d.commitCount()
	if d.separator() {
		n++
	}
	return n
}
