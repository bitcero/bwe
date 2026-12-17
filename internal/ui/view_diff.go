package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/syntax"
)

func (m *Model) diffPanel(l layout) []string {
	iw := l.right - 2
	t := m.diff.target
	d := &m.detail
	title := m.numberKey(panelDiff) + " " + m.t.DiffTitle
	var body []string
	if m.search.active() {
		body = append(body, m.searchLine(iw))
	}

	switch {
	case t.file == "":
	case t.hash != "" && d.commit != nil:
		title += " · " + filepath.Base(t.file) + " @ " + d.commit.Short
		body = append(body, m.commitMeta(iw)...)
	default:
		title += " · " + truncateLeft(t.file, max(iw-12, 8))
		body = append(body, m.localMeta(iw))
	}

	switch {
	case t.file == "":
	case m.diff.err != nil:
		body = append(body, padded(iw, []seg{{fg(red), m.diff.err.Error()}}))
	case !m.diff.loaded:
	case m.diff.data.file.Binary:
		body = append(body, padded(iw, []seg{{muted, m.t.Binary}}))
	case len(m.diff.data.file.Lines) == 0:
		body = append(body, padded(iw, []seg{{muted, m.t.NoContentChanges}}))
	default:
		body = append(body, m.diffLines(l.diffBody, iw)...)
	}
	return frame(title, m.focus == panelDiff, l.right, l.body, body)
}

func (m *Model) searchLine(iw int) string {
	s := &m.search
	var count []seg
	switch {
	case s.query == "":
	case len(s.hits) == 0:
		count = []seg{{fg(red), m.t.NoMatches}, {plain, " "}}
	default:
		count = []seg{{muted, fmt.Sprintf(m.t.SearchCount, s.cur+1, len(s.hits))}, {plain, " "}}
	}
	ln := newLine(iw, none)
	ln.split([]seg{{plain, " "}, {style{fg: amber, bold: true}, "/"}, {plain, " "}, {plain, s.query}}, count)
	return ln.String()
}

func (m *Model) localMeta(iw int) string {
	f := &m.diff.data.file
	var left []seg
	if m.diff.loaded && !f.Binary {
		if lang := m.diff.data.lang; lang != "" {
			left = append(left, seg{muted, lang + "   "})
		}
		left = append(left, seg{muted, plural(len(f.Hunks), m.t.Hunk) + "   "})
		left = append(left, seg{fg(green), "+" + strconv.Itoa(f.Added)}, seg{plain, " "}, seg{fg(red), "−" + strconv.Itoa(f.Removed)})
	}
	ln := newLine(iw, none)
	ln.add(plain, " ")
	ln.split(left, []seg{{muted, m.stateLabel(m.diff.target.group)}, {plain, " "}})
	return ln.String()
}

func (m *Model) stateLabel(g group) string {
	switch g {
	case groupStaged:
		return m.t.StateStaged
	case groupUnstaged:
		return m.t.StateUnstaged
	case groupConflict:
		return m.t.StateConflicted
	case groupUntracked:
		return m.t.StateUntracked
	}
	return ""
}

func (m *Model) commitMeta(iw int) []string {
	c := m.detail.commit
	added, removed := 0, 0
	for _, it := range m.detail.commitFiles {
		added += it.added
		removed += it.removed
	}
	info := newLine(iw, none)
	info.segs(
		seg{plain, " "},
		seg{muted, c.Author + " · " + m.commitDate(c.Time) + " · " + plural(len(m.detail.commitFiles), m.t.File) + " · "},
		seg{fg(green), "+" + strconv.Itoa(added)}, seg{plain, " "}, seg{fg(red), "−" + strconv.Itoa(removed)},
	)
	return []string{padded(iw, []seg{{strong, c.Subject}}), info.String(), innerRule(iw)}
}

func (m *Model) diffLines(height, iw int) []string {
	w := &m.diff.wrap
	lines := m.diff.data.file.Lines
	out := make([]string, 0, height)
	for i := m.diff.offset; i < m.diff.offset+height && i < len(w.rows); i++ {
		r := w.rows[i]
		out = append(out, diffLine(lines[r.line], r, w.numWidth, iw, m.search.query))
	}
	return out
}

func diffLine(dl diff.Line, r diffRow, nw, iw int, query string) string {
	switch dl.Kind {
	case diff.Hunk:
		ln := newLine(iw, bgHunk)
		ln.add(fg(hunkFg), " "+dl.Text)
		return ln.String()
	case diff.NoNewline:
		ln := newLine(iw, none)
		ln.add(style{fg: fgMuted, italic: true}, strings.Repeat(" ", 2*nw+2)+dl.Text)
		return ln.String()
	}

	bg, sign, signSt := none, " ", plain
	old, cur := number(dl.Old, nw), number(dl.New, nw)
	switch dl.Kind {
	case diff.Added:
		bg, sign, signSt, old = bgAdded, "+", fg(green), number(0, nw)
	case diff.Removed:
		bg, sign, signSt, cur = bgRemove, "-", fg(red), number(0, nw)
	}
	if !r.first {
		old, cur, sign = number(0, nw), number(0, nw), " "
	}
	ln := newLine(iw, bg)
	ln.segs(seg{fg(fgLineNo), old}, seg{fg(fgLineNo), cur}, seg{signSt, " " + sign + " "})
	ln.segs(codeSegs(r.spans, query)...)
	return ln.String()
}

func plural(n int, forms [2]string) string {
	if n == 1 {
		return "1 " + forms[0]
	}
	return strconv.Itoa(n) + " " + forms[1]
}

func number(n, w int) string {
	if n <= 0 {
		return strings.Repeat(" ", w)
	}
	s := strconv.Itoa(n)
	return strings.Repeat(" ", max(w-len(s), 0)) + s
}

func classStyle(c syntax.Class) style {
	switch c {
	case syntax.Keyword:
		return fg(purple)
	case syntax.Func:
		return fg(blue)
	case syntax.Type:
		return fg(hashFg)
	case syntax.String:
		return fg(stringFg)
	case syntax.Number:
		return fg(numberFg)
	case syntax.Comment:
		return style{fg: fgMuted, italic: true}
	}
	return plain
}
