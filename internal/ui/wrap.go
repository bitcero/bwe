package ui

import (
	"strconv"
	"strings"

	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/syntax"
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
	ranges := rowRanges(text.String(), room)

	rows := make([][]syntax.Span, len(ranges))
	for i, r := range ranges {
		pos := 0
		for _, s := range spans {
			from, to := max(r[0], pos), min(r[1], pos+len(s.Text))
			if from < to {
				rows[i] = append(rows[i], syntax.Span{Text: s.Text[from-pos : to-pos], Class: s.Class})
			}
			pos += len(s.Text)
		}
	}
	return rows
}

// rowRanges splits text into byte ranges that fit in room cells. A row breaks
// after the last space that fits; a space that falls exactly on the break is
// dropped instead of starting the next row.
func rowRanges(text string, room int) [][2]int {
	var rows [][2]int
	start, used, space := 0, 0, -1
	for i, r := range text {
		w := width(string(r))
		if used+w > room && i > start {
			if r == ' ' {
				rows = append(rows, [2]int{start, i})
				start, used, space = i+1, 0, -1
				continue
			}
			end := i
			if space > start {
				end = space
			}
			rows = append(rows, [2]int{start, end})
			start, space = end, -1
			used = width(text[end:i])
		}
		used += w
		if r == ' ' {
			space = i + 1
		}
	}
	return append(rows, [2]int{start, len(text)})
}
