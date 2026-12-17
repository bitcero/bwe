package ui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

type palette struct {
	query  string
	cursor int
	offset int
}

type command struct {
	key     string
	name    string
	focus   panel
	inPanel bool
}

func (m *Model) commands() []command {
	t := m.t
	on := func(p panel, key, name string) command { return command{key: key, name: name, focus: p, inPanel: true} }
	return []command{
		on(panelRepos, "/", t.CmdFilter),
		on(panelDiff, "/", t.CmdSearch),
		on(panelDiff, "n", t.CmdNextMatch),
		on(panelDiff, "N", t.CmdPrevMatch),
		{key: "esc", name: t.CmdClear},
		{key: "j", name: t.CmdDown},
		{key: "k", name: t.CmdUp},
		{key: "g", name: t.CmdFirst},
		{key: "G", name: t.CmdLast},
		{key: "tab", name: t.CmdNextPanel},
		{key: "shift+tab", name: t.CmdPrevPanel},
		{key: m.numberKey(panelRepos), name: t.CmdGoRepos},
		{key: m.numberKey(panelFiles), name: t.CmdGoFiles},
		{key: m.numberKey(panelCommits), name: t.CmdGoCommits},
		{key: m.numberKey(panelDiff), name: t.CmdGoDiff},
		{key: "enter", name: t.CmdOpen},
		{key: "c", name: t.CmdOnlyChanged},
		{key: "s", name: t.CmdSort},
		on(panelDiff, "]", t.CmdNextHunk),
		on(panelDiff, "[", t.CmdPrevHunk),
		on(panelDiff, "ctrl+d", t.CmdHalfDown),
		on(panelDiff, "ctrl+u", t.CmdHalfUp),
		{key: "e", name: t.CmdEditor},
		{key: "E", name: t.CmdPickEditor},
		{key: "y", name: t.CmdCopy},
		{key: "L", name: t.CmdLanguage},
		{key: "T", name: t.CmdTheme},
		{key: "p", name: t.CmdPR},
		{key: "f", name: t.CmdFetch},
		{key: "r", name: t.CmdRefresh},
		{key: "q", name: t.CmdQuit},
	}
}

func (m *Model) paletteMatches() []command {
	query := strings.ToLower(m.palette.query)
	all := m.commands()
	if query == "" {
		return all
	}
	var out []command
	for _, c := range all {
		if strings.ToLower(c.key) == query || strings.Contains(strings.ToLower(c.name), query) {
			out = append(out, c)
		}
	}
	return out
}

func (m *Model) paletteKey(msg tea.KeyPressMsg) tea.Cmd {
	p := m.palette
	n := len(m.paletteMatches())
	switch key := msg.String(); key {
	case "esc":
		m.palette = nil
	case "enter":
		return m.runCommand(p.cursor)
	case "down", "ctrl+n":
		p.cursor = min(p.cursor+1, max(n-1, 0))
	case "up", "ctrl+p":
		p.cursor = max(p.cursor-1, 0)
	case "backspace":
		if p.query != "" {
			_, size := utf8.DecodeLastRuneInString(p.query)
			p.query, p.cursor, p.offset = p.query[:len(p.query)-size], 0, 0
		}
	case "ctrl+u":
		p.query, p.cursor, p.offset = "", 0, 0
	default:
		if text := msg.Text; text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
			p.query, p.cursor, p.offset = p.query+text, 0, 0
		}
	}
	return nil
}

func (m *Model) runCommand(i int) tea.Cmd {
	matches := m.paletteMatches()
	m.palette = nil
	if i < 0 || i >= len(matches) {
		return nil
	}
	c := matches[i]
	if c.inPanel {
		m.focus = c.focus
	}
	return m.run(c.key)
}

const paletteRows = 16

func (m *Model) paletteRowCount() int {
	return min(paletteRows, max(m.height-10, 3))
}

func (m *Model) fitPalette() {
	p := m.palette
	p.offset = visible(p.offset, p.cursor, m.paletteRowCount(), len(m.paletteMatches()), false)
}

func (m *Model) paletteBox() []string {
	p := m.palette
	matches := m.paletteMatches()
	w := min(max(m.width/2, 50), m.width-4) - 2
	rows := m.paletteRowCount()

	input := newLine(w, none)
	input.segs(seg{plain, " "}, seg{style{fg: amber, bold: true}, ">"}, seg{plain, " "})
	if p.query == "" {
		input.add(muted, m.t.PalettePlaceholder)
	} else {
		input.add(plain, p.query)
	}
	body := []string{input.String(), innerRule(w)}

	for i := p.offset; i < p.offset+rows; i++ {
		if i >= len(matches) {
			body = append(body, blank(w))
			continue
		}
		c := matches[i]
		bg, st := none, plain
		if i == p.cursor {
			bg, st = bgSelect, strong
		}
		ln := newLine(w, bg)
		ln.split([]seg{{plain, " "}, {st, c.name}}, []seg{{style{fg: fgText, bold: true}, c.key}, {plain, " "}})
		body = append(body, ln.String())
	}
	return frame(m.t.PaletteTitle, true, w+2, len(body)+2, body)
}

// paletteGeometry gives the screen position of the palette box and of its
// first command row.
func (m *Model) paletteGeometry() (x, y, w, firstRow int) {
	box := m.paletteBox()
	w = width(box[0])
	x = max((m.width-w)/2, 0)
	y = max((m.height-len(box))/2, 0)
	return x, y, w, y + 3
}

func (m *Model) paletteClick(x, y int) tea.Cmd {
	bx, _, bw, first := m.paletteGeometry()
	i := m.palette.offset + y - first
	if x < bx || x >= bx+bw || y < first || i >= len(m.paletteMatches()) {
		return nil
	}
	return m.runCommand(i)
}

func (m *Model) paletteWheel(delta int) {
	p := m.palette
	p.cursor = clamp(p.cursor+delta, 0, max(len(m.paletteMatches())-1, 0))
}
