package ui

import (
	"slices"
	"testing"

	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/syntax"
)

func searchModel(raw string) *Model {
	m := &Model{diff: diffView{loaded: true, data: diffData{file: diff.Parse([]byte(raw))}}}
	m.diff.wrap = wrapDiff(&m.diff.data, testWidth)
	return m
}

func TestSearchJumpsBetweenMatchingLines(t *testing.T) {
	m := searchModel("@@ -1,4 +1,4 @@\n alpha\n-Beta one\n+beta two\n gamma\n")
	m.startSearch()
	m.setQuery("BETA")

	if !slices.Equal(m.search.hits, []int{2, 3}) || m.diff.offset != 2 {
		t.Fatalf("hits %v offset %d", m.search.hits, m.diff.offset)
	}
	m.nextHit(1)
	if m.diff.offset != 3 {
		t.Fatalf("next offset %d", m.diff.offset)
	}
	m.nextHit(1)
	if m.diff.offset != 2 {
		t.Fatalf("next wraps to offset %d", m.diff.offset)
	}
	m.nextHit(-1)
	if m.diff.offset != 3 {
		t.Fatalf("previous wraps to offset %d", m.diff.offset)
	}
}

func TestSearchStartsFromWhereTheDiffWasScrolled(t *testing.T) {
	m := searchModel("@@ -1,3 +1,3 @@\n x\n y\n x\n")
	m.diff.offset = 2
	m.startSearch()
	m.setQuery("x")
	if m.search.cur != 1 || m.diff.offset != 3 {
		t.Fatalf("cur %d offset %d", m.search.cur, m.diff.offset)
	}
}

func TestCodeSegsMarksEveryMatchAcrossSpans(t *testing.T) {
	spans := []syntax.Span{{Text: "foo(ba", Class: syntax.Func}, {Text: "r) bar", Class: syntax.Plain}}
	segs := codeSegs(spans, "BAR")

	var marked, text string
	for _, s := range segs {
		text += s.text
		if s.st.bg == bgMark {
			marked += "[" + s.text + "]"
		}
	}
	if text != "foo(bar) bar" || marked != "[ba][r][bar]" {
		t.Fatalf("text %q marked %q", text, marked)
	}
}
