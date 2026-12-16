package ui

import (
	"strconv"
	"strings"

	"bwe/internal/diff"
	"bwe/internal/syntax"
)

const tabWidth = 4

type wrapped struct {
	width    int
	numWidth int
	rows     []diffRow
	hunks    []int
}

type diffRow struct {
	line  int
	first bool
	spans []syntax.Span
}

func wrapDiff(data *diffData, iw int) wrapped {
	lines := data.file.Lines
	w := wrapped{width: iw, numWidth: 4}
	for _, ln := range lines {
		w.numWidth = max(w.numWidth, len(strconv.Itoa(max(ln.Old, ln.New)))+1)
	}
	room := max(iw-2*w.numWidth-3, 1)
	for i, ln := range lines {
		if ln.Kind == diff.Hunk || ln.Kind == diff.NoNewline {
			if ln.Kind == diff.Hunk {
				w.hunks = append(w.hunks, len(w.rows))
			}
			w.rows = append(w.rows, diffRow{line: i, first: true})
			continue
		}
		spans := []syntax.Span{{Text: ln.Text}}
		if data.spans != nil && data.spans[i] != nil {
			spans = data.spans[i]
		}
		for j, part := range splitSpans(expandTabs(spans), room) {
			w.rows = append(w.rows, diffRow{line: i, first: j == 0, spans: part})
		}
	}
	return w
}

func expandTabs(spans []syntax.Span) []syntax.Span {
	col := 0
	out := make([]syntax.Span, len(spans))
	for i, s := range spans {
		if !strings.Contains(s.Text, "\t") {
			col += width(s.Text)
			out[i] = s
			continue
		}
		var sb strings.Builder
		for _, r := range s.Text {
			if r == '\t' {
				n := tabWidth - col%tabWidth
				sb.WriteString(strings.Repeat(" ", n))
				col += n
				continue
			}
			sb.WriteRune(r)
			col += width(string(r))
		}
		out[i] = syntax.Span{Text: sb.String(), Class: s.Class}
	}
	return out
}

func splitSpans(spans []syntax.Span, room int) [][]syntax.Span {
	var text strings.Builder
	for _, s := range spans {
		text.WriteString(s.Text)
	}
	cuts := append(breaks(text.String(), room), text.Len())

	rows := make([][]syntax.Span, 0, len(cuts))
	var cur []syntax.Span
	pos, next := 0, 0
	for _, s := range spans {
		t := s.Text
		for t != "" {
			end := cuts[next]
			if pos+len(t) <= end {
				cur = append(cur, syntax.Span{Text: t, Class: s.Class})
				pos += len(t)
				t = ""
			} else {
				cur = append(cur, syntax.Span{Text: t[:end-pos], Class: s.Class})
				t = t[end-pos:]
				pos = end
			}
			if pos == end && next < len(cuts)-1 {
				rows, cur = append(rows, cur), nil
				next++
			}
		}
	}
	return append(rows, cur)
}

// breaks returns the byte offsets where each continuation row starts,
// preferring the position after the last space that fits.
func breaks(text string, room int) []int {
	var cuts []int
	start, used, space := 0, 0, -1
	for i, r := range text {
		w := width(string(r))
		if used+w > room && i > start {
			cut := i
			if space > start {
				cut = space
			}
			cuts = append(cuts, cut)
			start, space = cut, -1
			used = width(text[cut:i])
		}
		used += w
		if r == ' ' {
			space = i + 1
		}
	}
	return cuts
}
