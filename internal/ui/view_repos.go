package ui

import (
	"fmt"
	"strconv"
	"strings"
)

func (m *Model) reposPanel(l layout) []string {
	iw := l.left - 2
	body := make([]string, 0, l.body-2)

	ln := newLine(iw, none)
	ln.add(plain, " ")
	ln.add(style{fg: amber, bold: true}, "/")
	ln.add(plain, " ")
	var count []seg
	if m.tree.narrowed() {
		count = []seg{{muted, fmt.Sprintf(m.t.FilterCount, m.tree.shown, m.tree.total) + " "}}
	}
	if m.tree.filter == "" && !m.tree.editing {
		ln.split([]seg{{muted, m.t.FilterPlaceholder}}, count)
	} else {
		ln.split([]seg{{plain, m.tree.filter}}, count)
	}
	body = append(body, ln.String(), innerRule(iw))

	for i := m.tree.offset; i < m.tree.offset+l.reposBody; i++ {
		if i >= len(m.tree.rows) {
			body = append(body, blank(iw))
			continue
		}
		body = append(body, m.repoRow(m.tree.rows[i], i == m.tree.cursor, iw))
	}
	for _, h := range l.hint {
		body = append(body, padded(iw, h))
	}
	body = append(body, innerRule(iw))
	for _, lg := range l.legend {
		body = append(body, padded(iw, lg))
	}
	title := m.numberKey(panelRepos) + " " + m.t.ReposTitle
	if m.tree.changed {
		title += " · " + m.t.OnlyChanged
	}
	if m.tree.byName {
		title += " · " + m.t.ByName
	} else {
		title += " · " + m.t.ByActivity
	}
	return frame(title, m.focus == panelRepos, l.left, l.body, body)
}

func (m *Model) repoRow(r row, selected bool, iw int) string {
	bg := none
	if selected {
		bg = bgSelect
	}
	ln := newLine(iw, bg)
	left := []seg{{plain, " "}}
	if r.worktree {
		branch := "├─ "
		if r.last {
			branch = "└─ "
		}
		left = append(left, seg{fg(fgTree), branch})
	}
	nameSt := plain
	switch {
	case r.context:
		nameSt = muted
	case selected:
		nameSt = strong
	}
	left = append(left, highlight(r.name, r.match, len(m.tree.filter), nameSt)...)

	sum, known := m.summaries[r.path]
	if !r.worktree && known {
		left = append(left, seg{plain, " "}, seg{muted, branchLabel(sum.Status.Branch, sum.Status.Head)})
	}
	var right []seg
	if !r.context {
		right = m.indicators(r.path)
	}
	ln.split(left, right)
	return ln.String()
}

func (m *Model) indicators(path string) []seg {
	if _, failed := m.failures[path]; failed {
		return []seg{{fg(red), "✗"}, {plain, " "}}
	}
	sum, ok := m.summaries[path]
	if !ok {
		return nil
	}
	var out []seg
	if sum.Ahead > 0 {
		out = append(out, seg{fg(blue), "↑" + strconv.Itoa(sum.Ahead)}, seg{plain, " "})
	}
	if sum.Behind > 0 {
		out = append(out, seg{fg(purple), "↓" + strconv.Itoa(sum.Behind)}, seg{plain, " "})
	}
	if n := len(sum.Status.Changes); n > 0 {
		out = append(out, seg{fg(amber), "● " + strconv.Itoa(n)})
	} else {
		out = append(out, seg{fg(green), "✓"})
	}
	return append(out, seg{plain, " "})
}

func highlight(name string, at, n int, st style) []seg {
	if at < 0 || at+n > len(name) || n == 0 {
		return []seg{{st, name}}
	}
	mark := style{fg: markFg, bg: bgMark, bold: st.bold}
	return []seg{{st, name[:at]}, {mark, name[at : at+n]}, {st, name[at+n:]}}
}

func branchLabel(branch, head string) string {
	switch {
	case branch != "":
		return branch
	case head != "":
		return head[:min(7, len(head))]
	}
	return ""
}

func innerRule(iw int) string {
	ln := newLine(iw, none)
	ln.add(fg(rule), strings.Repeat("─", iw))
	return ln.String()
}

func padded(iw int, segs []seg) string {
	ln := newLine(iw, none)
	ln.add(plain, " ")
	ln.segs(segs...)
	return ln.String()
}
