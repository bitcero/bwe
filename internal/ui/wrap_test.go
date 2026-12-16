package ui

import (
	"strings"
	"testing"

	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/syntax"
)

func rowsText(rows []diffRow) []string {
	var out []string
	for _, r := range rows {
		var sb strings.Builder
		for _, s := range r.spans {
			sb.WriteString(s.Text)
		}
		out = append(out, sb.String())
	}
	return out
}

// With 4-cell line numbers the code column is 30 cells wide in a 41-cell panel.
const testWidth = 41

func wrapLine(text string, spans []syntax.Span) wrapped {
	data := diffData{file: diff.File{Lines: []diff.Line{{Kind: diff.Added, New: 1, Text: text}}}}
	if spans != nil {
		data.spans = [][]syntax.Span{spans}
	}
	return wrapDiff(&data, testWidth)
}

func TestWrapBreaksAtSpaces(t *testing.T) {
	text := "the quick brown fox jumped over the lazy dog again"
	w := wrapLine(text, nil)

	got := rowsText(w.rows)
	want := []string{"the quick brown fox jumped ", "over the lazy dog again"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("rows %q", got)
	}
	if !w.rows[0].first || w.rows[1].first {
		t.Fatal("only the first row carries the line number")
	}
}

func TestWrapFillsTheRowWhenTheBreakFallsOnASpace(t *testing.T) {
	text := "the quick brown fox jumps over the lazy dog"
	got := rowsText(wrapLine(text, nil).rows)
	want := []string{"the quick brown fox jumps over", "the lazy dog"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("rows %q", got)
	}
}

func TestWrapCutsAWordLongerThanTheColumn(t *testing.T) {
	text := strings.Repeat("x", 45)
	got := rowsText(wrapLine(text, nil).rows)
	if len(got) != 2 || len(got[0]) != 30 || strings.Join(got, "") != text {
		t.Fatalf("rows %q", got)
	}
}

func TestWrapKeepsTheColourOfEachPiece(t *testing.T) {
	spans := []syntax.Span{
		{Text: "const value = ", Class: syntax.Keyword},
		{Text: `"a string long enough to wrap"`, Class: syntax.String},
	}
	w := wrapLine(spans[0].Text+spans[1].Text, spans)

	for _, r := range w.rows[1:] {
		for _, s := range r.spans {
			if s.Class != syntax.String {
				t.Fatalf("continuation span %q has class %d", s.Text, s.Class)
			}
		}
	}
	if strings.Join(rowsText(w.rows), "") != spans[0].Text+spans[1].Text {
		t.Fatalf("rows %q", rowsText(w.rows))
	}
}

func TestWrapExpandsTabsToTheNextStop(t *testing.T) {
	got := rowsText(wrapLine("a\tb\t\tc", nil).rows)
	if len(got) != 1 || got[0] != "a   b       c" {
		t.Fatalf("rows %q", got)
	}
}

func TestWrapMapsHunksToRows(t *testing.T) {
	long := strings.Repeat("word ", 10)
	data := diffData{file: diff.Parse([]byte("@@ -1,1 +1,1 @@\n-" + long + "\n+x\n@@ -9,1 +9,1 @@\n y\n"))}
	w := wrapDiff(&data, testWidth)
	if len(w.hunks) != 2 || w.hunks[0] != 0 || w.rows[w.hunks[1]].line != data.file.Hunks[1] {
		t.Fatalf("hunks %v", w.hunks)
	}
}
