package ui

import (
	"fmt"
	imgcolor "image/color"
	"strconv"
	"strings"
	"time"

	"github.com/bitcero/bwe/internal/git"
	"github.com/bitcero/bwe/internal/theme"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func rgba(c theme.RGB) imgcolor.RGBA {
	return imgcolor.RGBA{R: c[0], G: c[1], B: c[2], A: 255}
}

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.ReportFocus = true
	v.MouseMode = tea.MouseModeCellMotion
	v.BackgroundColor = rgba(current.bgApp)
	v.ForegroundColor = rgba(current.fgText)
	v.WindowTitle = "bwe"
	switch {
	case m.picker != nil:
		return v
	case m.palette != nil:
		x, y, _, _ := m.paletteGeometry()
		v.Cursor = tea.NewCursor(x+4+width(m.palette.query), y+1)
	case m.tree.editing:
		v.Cursor = tea.NewCursor(5+width(m.tree.filter), 3)
	case m.search.editing:
		l := m.layout()
		v.Cursor = tea.NewCursor(l.left+l.mid+7+width(m.search.query), 3)
	default:
		return v
	}
	v.Cursor.Color = rgba(current.fgText)
	return v
}

func (m *Model) render() string {
	l := m.layout()
	if !l.ok {
		return fmt.Sprintf(m.t.TooSmall, minWidth, minHeight)
	}
	left := m.reposPanel(l)
	mid := m.middleColumn(l)
	right := m.diffPanel(l)

	gap := blank(1)
	out := make([]string, 0, m.height)
	out = append(out, m.header(), ruleLine(m.width))
	for i := range l.body {
		out = append(out, gap+left[i]+gap+mid[i]+gap+right[i]+gap)
	}
	out = append(out, ruleLine(m.width), m.footer())
	screen := strings.Join(out, "\n")

	var box []string
	switch {
	case m.picker != nil:
		box = m.pickerBox()
	case m.palette != nil:
		box = m.paletteBox()
	default:
		return screen
	}
	x := max((m.width-width(box[0]))/2, 0)
	y := max((m.height-len(box))/2, 0)
	layers := lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(strings.Join(box, "\n")).X(x).Y(y).Z(1),
	)
	return lipgloss.NewCanvas(m.width, m.height).Compose(layers).Render()
}

func ruleLine(w int) string {
	ln := newLine(w, none)
	ln.add(fg(rule), strings.Repeat("─", w))
	return ln.String()
}

func (m *Model) header() string {
	ln := newLine(m.width, none)
	ln.segs(seg{plain, " "}, seg{style{fg: amber, bold: true}, "bwe"}, seg{plain, " "}, seg{muted, git.HomeRelative(m.root)})

	var right []seg
	if m.notice.text != "" {
		st := fg(blue)
		if m.notice.err {
			st = fg(red)
		}
		right = append(right, seg{st, m.notice.text}, seg{plain, "   "})
	}
	wts, changed := 0, 0
	for _, r := range m.repos {
		wts += len(r.Worktrees)
	}
	for _, s := range m.summaries {
		if len(s.Status.Changes) > 0 {
			changed++
		}
	}
	right = append(right,
		seg{muted, fmt.Sprintf(m.t.Counts, len(m.repos), wts)}, seg{plain, "   "},
		seg{fg(amber), fmt.Sprintf(m.t.Changed, changed)}, seg{plain, "   "},
		seg{muted, m.updatedAgo()}, seg{plain, " "},
	)
	ln.split(nil, right)
	return ln.String()
}

func (m *Model) updatedAgo() string {
	if m.refreshedAt.IsZero() {
		return m.t.Updating
	}
	d := time.Since(m.refreshedAt)
	if d < time.Minute {
		return fmt.Sprintf(m.t.UpdatedSeconds, int(d.Seconds()))
	}
	return fmt.Sprintf(m.t.UpdatedMinutes, int(d.Minutes()))
}

type hint struct {
	key, label string
}

func (m *Model) footer() string {
	t := m.t
	var hints []hint
	switch {
	case m.picker != nil:
		action := t.Open
		if m.picker.kind != pickEditor {
			action = t.Select
		}
		hints = []hint{{"j k", t.Move}, {"enter", action}, {"esc", t.Cancel}}
	case m.palette != nil:
		hints = []hint{{"↑ ↓", t.Move}, {"enter", t.Run}, {"esc", t.Cancel}}
	case m.tree.editing:
		hints = []hint{{"esc", t.ClearFilter}, {"enter", t.Accept}, {"↑ ↓", t.Move}}
	case m.search.editing:
		hints = []hint{{"enter", t.Accept}, {"esc", t.Cancel}}
	default:
		hints = m.panelHints()
	}
	ln := newLine(m.width, none)
	ln.add(plain, " ")
	var left []seg
	for _, h := range hints {
		keySt := style{fg: fgText, bold: true}
		if h.key == "/" {
			keySt.fg = amber
		}
		left = append(left, seg{keySt, h.key}, seg{muted, " " + h.label + "   "})
	}
	ln.split(left, []seg{{style{fg: fgText, bold: true}, "q"}, {muted, " " + t.Quit + " "}})
	return ln.String()
}

func (m *Model) panelHints() []hint {
	t := m.t
	common := []hint{{"tab ← →", t.Panel}, {"1-4", t.GoToPanel}}
	leave := []hint{}
	if m.detail.inCommit() {
		leave = []hint{{"esc", t.LeaveCommit}}
	}
	var hints []hint
	switch m.focus {
	case panelRepos:
		hints = []hint{{"/", t.Filter}, {"j k", t.Move}, {"enter", t.Open}, {"c", t.OnlyChanged}, {"s", t.Sort}, {"e", t.Editor}, {"y", t.Copy}, {"p", "PR"}, {"f", t.Fetch}}
		if m.tree.filter != "" {
			hints = append([]hint{{"esc", t.ClearFilter}}, hints...)
		}
	case panelFiles:
		hints = append([]hint{{"j k", t.Move}, {"enter", t.ViewDiff}, {"e", t.Editor}, {"y", t.Copy}}, leave...)
	case panelCommits:
		hints = append([]hint{{"j k", t.Commit}, {"enter", t.ViewCommit}, {"y", t.Copy}}, leave...)
	case panelDiff:
		hints = []hint{{"j k", t.Scroll}, {"/", t.Search}, {"n N", t.NextMatch}, {"] [", t.HunkNav}, {"e", t.Editor}, {"y", t.Copy}}
	}
	hints = append(hints, common...)
	return append(hints, hint{"r", t.Refresh}, hint{"?", t.Help})
}

func frame(title string, focused bool, w, h int, body []string) []string {
	bc := fg(border)
	tc := style{fg: fgMuted, bold: true}
	if focused {
		bc, tc = fg(amber), style{fg: amber, bold: true}
	}
	out := make([]string, 0, h)

	top := newLine(w, none)
	top.add(bc, "╭─ ")
	top.limit = w - 3
	top.add(tc, title)
	top.limit = w
	top.add(bc, " ")
	top.add(bc, strings.Repeat("─", max(w-1-top.used, 0)))
	top.add(bc, "╮")
	out = append(out, top.String())

	side := newLine(1, none)
	side.add(bc, "│")
	edge := side.String()
	empty := blank(w - 2)
	for i := range h - 2 {
		content := empty
		if i < len(body) {
			content = body[i]
		}
		out = append(out, edge+content+edge)
	}

	bottom := newLine(w, none)
	bottom.add(bc, "╰"+strings.Repeat("─", max(w-2, 0))+"╯")
	return append(out, bottom.String())
}

func (m *Model) legendItems() []seg {
	return []seg{
		{fg(amber), "●"}, {muted, m.t.LegendChanges},
		{fg(blue), "↑"}, {muted, m.t.LegendUnpushed},
		{fg(purple), "↓"}, {muted, m.t.LegendToPull},
		{fg(green), "✓"}, {muted, m.t.LegendClean},
	}
}

func wrapSegs(items []seg, limit int) [][]seg {
	var lines [][]seg
	var cur []seg
	used := 0
	for i := 0; i+1 < len(items); i += 2 {
		w := width(items[i].text) + width(items[i+1].text)
		gap := 0
		if len(cur) > 0 {
			gap = 2
		}
		if len(cur) > 0 && used+gap+w > limit {
			lines = append(lines, cur)
			cur, used, gap = nil, 0, 0
		}
		if gap > 0 {
			cur = append(cur, seg{plain, "  "})
		}
		cur = append(cur, items[i], items[i+1])
		used += gap + w
	}
	if len(cur) > 0 {
		lines = append(lines, cur)
	}
	return lines
}

func wrapWords(text string, limit int, st style) [][]seg {
	var lines [][]seg
	var cur strings.Builder
	for _, word := range strings.Fields(text) {
		if cur.Len() > 0 && width(cur.String())+1+width(word) > limit {
			lines = append(lines, []seg{{st, cur.String()}})
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(word)
	}
	if cur.Len() > 0 {
		lines = append(lines, []seg{{st, cur.String()}})
	}
	return lines
}

func (m *Model) relative(at time.Time) string {
	d := time.Since(at)
	hours := d.Hours()
	var n float64
	var unit int
	switch {
	case d < time.Minute:
		return m.t.Now
	case d < time.Hour:
		n, unit = d.Minutes(), 0
	case d < 24*time.Hour:
		n, unit = hours, 1
	case d < 7*24*time.Hour:
		n, unit = hours/24, 2
	case d < 30*24*time.Hour:
		n, unit = hours/24/7, 3
	case d < 365*24*time.Hour:
		n, unit = hours/24/30, 4
	default:
		n, unit = hours/24/365, 5
	}
	return strconv.Itoa(int(n)) + " " + m.t.Units[unit]
}

func (m *Model) commitDate(at time.Time) string {
	now := time.Now()
	y, mo, d := at.Date()
	ny, nm, nd := now.Date()
	switch {
	case y == ny && mo == nm && d == nd:
		return m.t.Today + " " + at.Format("15:04")
	case at.AddDate(0, 0, 1).Format(time.DateOnly) == now.Format(time.DateOnly):
		return m.t.Yesterday + " " + at.Format("15:04")
	}
	day := strconv.Itoa(d) + " " + m.t.Months[mo-1]
	if !m.t.DayFirst {
		day = m.t.Months[mo-1] + " " + strconv.Itoa(d)
	}
	if y == ny {
		return day + " " + at.Format("15:04")
	}
	return day + " " + strconv.Itoa(y)
}
