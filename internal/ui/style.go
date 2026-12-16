package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type color string

const (
	none     color = ""
	bgApp    color = "13;16;20"
	fgText   color = "214;218;224"
	fgMuted  color = "139;149;165"
	fgTree   color = "95;104;118"
	fgLineNo color = "122;132;148"
	amber    color = "232;176;79"
	green    color = "127;209;139"
	red      color = "240;138;138"
	blue     color = "124;183;255"
	purple   color = "199;155;242"
	hashFg   color = "232;192;122"
	stringFg color = "154;212;143"
	numberFg color = "242;160;114"
	hunkFg   color = "143;180;230"
	markFg   color = "244;197;106"
	border   color = "43;49;60"
	rule     color = "29;34;43"
	bgSelect color = "31;40;54"
	bgAdded  color = "19;38;27"
	bgRemove color = "43;22;25"
	bgHunk   color = "20;27;38"
	bgMark   color = "74;58;20"
)

type style struct {
	fg     color
	bg     color
	bold   bool
	italic bool
}

var (
	plain  = style{}
	muted  = style{fg: fgMuted}
	strong = style{bold: true}
)

func fg(c color) style { return style{fg: c} }

func (s style) with(bg color) style {
	if s.bg == none {
		s.bg = bg
	}
	return s
}

func (s style) sgr(sb *strings.Builder) {
	sb.WriteString("\x1b[0")
	if s.bold {
		sb.WriteString(";1")
	}
	if s.italic {
		sb.WriteString(";3")
	}
	if s.fg != none {
		sb.WriteString(";38;2;")
		sb.WriteString(string(s.fg))
	}
	if s.bg != none {
		sb.WriteString(";48;2;")
		sb.WriteString(string(s.bg))
	}
	sb.WriteByte('m')
}

type seg struct {
	st   style
	text string
}

func width(s string) int { return ansi.StringWidth(s) }

// line renders segments into exactly limit cells; bg fills the whole line.
type line struct {
	sb    strings.Builder
	used  int
	limit int
	bg    color
}

func newLine(limit int, bg color) *line {
	return &line{limit: limit, bg: bg}
}

func (l *line) add(st style, text string) {
	room := l.limit - l.used
	if room <= 0 || text == "" {
		return
	}
	if w := width(text); w > room {
		text = ansi.Truncate(text, room, "…")
		l.used = l.limit
	} else {
		l.used += w
	}
	st.with(l.bg).sgr(&l.sb)
	l.sb.WriteString(text)
}

func (l *line) segs(list ...seg) {
	for _, s := range list {
		l.add(s.st, s.text)
	}
}

func (l *line) pad(n int) {
	if n > l.limit-l.used {
		n = l.limit - l.used
	}
	if n > 0 {
		l.add(plain, strings.Repeat(" ", n))
	}
}

func (l *line) right(list ...seg) {
	w := 0
	for _, s := range list {
		w += width(s.text)
	}
	l.pad(l.limit - l.used - w)
	l.segs(list...)
}

func (l *line) split(left, right []seg) {
	w := 0
	for _, s := range right {
		w += width(s.text)
	}
	limit := l.limit
	l.limit = max(limit-w-1, l.used)
	l.segs(left...)
	l.limit = limit
	l.right(right...)
}

func (l *line) String() string {
	l.pad(l.limit - l.used)
	l.sb.WriteString("\x1b[0m")
	return l.sb.String()
}

func blank(limit int) string {
	return newLine(limit, none).String()
}

func truncateLeft(s string, limit int) string {
	if width(s) <= limit {
		return s
	}
	if limit <= 1 {
		return ansi.Truncate(s, limit, "")
	}
	return "…" + ansi.TruncateLeft(s, width(s)-limit+1, "")
}
