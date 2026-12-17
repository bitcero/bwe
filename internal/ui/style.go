package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/bitcero/bwe/internal/theme"

	"github.com/charmbracelet/x/ansi"
)

// color is an SGR truecolor value, "r;g;b".
type color string

const none color = ""

// The colors in use; apply sets them from a scheme.
var (
	bgApp, fgText, fgMuted, fgTree, fgLineNo                  color
	amber, green, red, blue, purple                           color
	hashFg, stringFg, numberFg, hunkFg, markFg                color
	border, rule, bgSelect, bgAdded, bgRemove, bgHunk, bgMark color
)

type scheme struct {
	bgApp, fgText, fgMuted, fgTree, fgLineNo                  theme.RGB
	amber, green, red, blue, purple                           theme.RGB
	hashFg, stringFg, numberFg, hunkFg, markFg                theme.RGB
	border, rule, bgSelect, bgAdded, bgRemove, bgHunk, bgMark theme.RGB
}

var defaultScheme = scheme{
	bgApp: theme.RGB{13, 16, 20}, fgText: theme.RGB{214, 218, 224}, fgMuted: theme.RGB{139, 149, 165},
	fgTree: theme.RGB{95, 104, 118}, fgLineNo: theme.RGB{122, 132, 148},
	amber: theme.RGB{232, 176, 79}, green: theme.RGB{127, 209, 139}, red: theme.RGB{240, 138, 138},
	blue: theme.RGB{124, 183, 255}, purple: theme.RGB{199, 155, 242},
	hashFg: theme.RGB{232, 192, 122}, stringFg: theme.RGB{154, 212, 143}, numberFg: theme.RGB{242, 160, 114},
	hunkFg: theme.RGB{143, 180, 230}, markFg: theme.RGB{244, 197, 106},
	border: theme.RGB{43, 49, 60}, rule: theme.RGB{29, 34, 43}, bgSelect: theme.RGB{31, 40, 54},
	bgAdded: theme.RGB{19, 38, 27}, bgRemove: theme.RGB{43, 22, 25}, bgHunk: theme.RGB{20, 27, 38},
	bgMark: theme.RGB{74, 58, 20},
}

// themeScheme maps an Omarchy theme onto bwe's colors. The theme has no
// colors for the background of diff lines or matches, so they are mixed from
// its own colors and background.
func themeScheme(c theme.Colors) scheme {
	d := defaultScheme
	pick := func(key string, fallback theme.RGB) theme.RGB {
		if v, ok := c[key]; ok {
			return v
		}
		return fallback
	}
	p := scheme{
		bgApp: pick("background", d.bgApp), fgText: pick("foreground", d.fgText),
		fgMuted: pick("dark_foreground", d.fgMuted), fgTree: pick("dark_foreground", d.fgTree),
		fgLineNo: pick("dark_foreground", d.fgLineNo),
		amber:    pick("accent", d.amber), green: pick("green", d.green), red: pick("red", d.red),
		blue: pick("blue", d.blue), purple: pick("magenta", d.purple),
		hashFg: pick("yellow", d.hashFg), stringFg: pick("green", d.stringFg), numberFg: pick("orange", d.numberFg),
		hunkFg: pick("cyan", d.hunkFg), markFg: pick("bright_foreground", d.markFg),
		border: pick("muted", d.border), rule: pick("lighter_background", d.rule),
		bgSelect: pick("selection", d.bgSelect), bgHunk: pick("lighter_background", d.bgHunk),
	}
	p.bgAdded = theme.Blend(p.green, p.bgApp, 0.15)
	p.bgRemove = theme.Blend(p.red, p.bgApp, 0.15)
	p.bgMark = theme.Blend(p.hashFg, p.bgApp, 0.35)
	return p
}

func sgrColor(c theme.RGB) color {
	return color(fmt.Sprintf("%d;%d;%d", c[0], c[1], c[2]))
}

func apply(p scheme) {
	bgApp, fgText, fgMuted, fgTree, fgLineNo = sgrColor(p.bgApp), sgrColor(p.fgText), sgrColor(p.fgMuted), sgrColor(p.fgTree), sgrColor(p.fgLineNo)
	amber, green, red, blue, purple = sgrColor(p.amber), sgrColor(p.green), sgrColor(p.red), sgrColor(p.blue), sgrColor(p.purple)
	hashFg, stringFg, numberFg, hunkFg, markFg = sgrColor(p.hashFg), sgrColor(p.stringFg), sgrColor(p.numberFg), sgrColor(p.hunkFg), sgrColor(p.markFg)
	border, rule, bgSelect = sgrColor(p.border), sgrColor(p.rule), sgrColor(p.bgSelect)
	bgAdded, bgRemove, bgHunk, bgMark = sgrColor(p.bgAdded), sgrColor(p.bgRemove), sgrColor(p.bgHunk), sgrColor(p.bgMark)
	muted = style{fg: fgMuted}
	current = p
}

var current scheme

func init() {
	apply(defaultScheme)
}

type style struct {
	fg     color
	bg     color
	bold   bool
	italic bool
}

var (
	plain  = style{}
	muted  style
	strong = style{bold: true}
)

func fg(c color) style { return style{fg: c} }

func (s style) with(bg color) style {
	if s.bg == none {
		s.bg = bg
	}
	return s
}

// sgr writes the style with both colors always set: a cell without its own
// color takes the theme's text and background, because not every terminal
// applies the default colors bwe asks it to use.
func (s style) sgr(sb *strings.Builder) {
	fg, bg := s.fg, s.bg
	if fg == none {
		fg = fgText
	}
	if bg == none {
		bg = bgApp
	}
	sb.WriteString("\x1b[0")
	if s.bold {
		sb.WriteString(";1")
	}
	if s.italic {
		sb.WriteString(";3")
	}
	sb.WriteString(";38;2;")
	sb.WriteString(string(fg))
	sb.WriteString(";48;2;")
	sb.WriteString(string(bg))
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
	text = printable(text)
	if w := width(text); w > room {
		text = ansi.Truncate(text, room, "…")
		l.used = l.limit
	} else {
		l.used += w
	}
	st.with(l.bg).sgr(&l.sb)
	l.sb.WriteString(text)
}

// printable replaces control characters with a visible mark. Every text on
// screen passes through here, and much of it comes from repos (commit
// messages, file and branch names, file contents), where control characters
// would let a repo send its own commands to the terminal.
// A tab becomes a space; bytes that are not valid UTF-8 become the same mark,
// which strings.Map gives them.
func printable(s string) string {
	if utf8.ValidString(s) && strings.IndexFunc(s, isControl) < 0 {
		return s
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case isControl(r):
			return utf8.RuneError
		}
		return r
	}, s)
}

func isControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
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
