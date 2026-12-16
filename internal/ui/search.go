package ui

import (
	"strings"
	"unicode/utf8"

	"github.com/bitcero/bwe/internal/syntax"

	tea "charm.land/bubbletea/v2"
)

type search struct {
	query   string
	editing bool
	origin  int
	hits    []int
	cur     int
	dirty   bool
}

func (s *search) active() bool {
	return s.editing || s.query != ""
}

func (m *Model) startSearch() {
	m.search = search{editing: true, origin: m.diff.offset}
}

func (m *Model) searchKey(msg tea.KeyPressMsg) tea.Cmd {
	s := &m.search
	switch key := msg.String(); key {
	case "esc":
		m.search = search{}
	case "enter":
		s.editing = false
	case "backspace":
		if s.query != "" {
			_, size := utf8.DecodeLastRuneInString(s.query)
			m.setQuery(s.query[:len(s.query)-size])
		}
	case "ctrl+u":
		m.setQuery("")
	default:
		if text := msg.Text; text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
			m.setQuery(s.query + text)
		}
	}
	return nil
}

// setQuery jumps to the first match at or after where the search started.
func (m *Model) setQuery(query string) {
	s := &m.search
	s.query = query
	m.refreshHits()
	s.cur = 0
	for i, h := range s.hits {
		if h >= s.origin {
			s.cur = i
			break
		}
	}
	if len(s.hits) > 0 {
		m.diff.offset = s.hits[s.cur]
	}
}

func (m *Model) nextHit(step int) {
	s := &m.search
	if len(s.hits) == 0 {
		return
	}
	s.cur = (s.cur + step + len(s.hits)) % len(s.hits)
	m.diff.offset = s.hits[s.cur]
}

func (m *Model) refreshHits() {
	s := &m.search
	s.dirty = false
	s.hits = s.hits[:0]
	query := strings.ToLower(s.query)
	if query == "" {
		return
	}
	lines := m.diff.data.file.Lines
	for i, r := range m.diff.wrap.rows {
		if r.first && strings.Contains(strings.ToLower(lines[r.line].Text), query) {
			s.hits = append(s.hits, i)
		}
	}
	s.cur = clamp(s.cur, 0, max(len(s.hits)-1, 0))
}

// codeSegs styles the spans of a diff row and marks where the query appears.
func codeSegs(spans []syntax.Span, query string) []seg {
	var text strings.Builder
	for _, s := range spans {
		text.WriteString(s.Text)
	}
	ranges := matchRanges(text.String(), query)
	mark := style{fg: markFg, bg: bgMark}

	out := make([]seg, 0, len(spans)+2*len(ranges))
	pos, next := 0, 0
	for _, s := range spans {
		st, rest := classStyle(s.Class), s.Text
		for rest != "" {
			for next < len(ranges) && ranges[next][1] <= pos {
				next++
			}
			if next == len(ranges) || ranges[next][0] >= pos+len(rest) {
				out = append(out, seg{st, rest})
				pos += len(rest)
				break
			}
			r := ranges[next]
			if pos < r[0] {
				n := r[0] - pos
				out = append(out, seg{st, rest[:n]})
				rest, pos = rest[n:], r[0]
				continue
			}
			n := min(r[1]-pos, len(rest))
			out = append(out, seg{mark, rest[:n]})
			rest, pos = rest[n:], pos+n
		}
	}
	return out
}

func matchRanges(text, query string) [][2]int {
	if query == "" {
		return nil
	}
	lower, q := strings.ToLower(text), strings.ToLower(query)
	if len(lower) != len(text) {
		return nil
	}
	var ranges [][2]int
	for from := 0; ; {
		i := strings.Index(lower[from:], q)
		if i < 0 {
			return ranges
		}
		start := from + i
		ranges = append(ranges, [2]int{start, start + len(q)})
		from = start + len(q)
	}
}
