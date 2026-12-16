package syntax

import (
	"strings"

	"github.com/bitcero/bwe/internal/diff"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

type Class uint8

const (
	Plain Class = iota
	Keyword
	Func
	Type
	String
	Number
	Comment
)

type Span struct {
	Text  string
	Class Class
}

// Highlight tokenises each hunk as the old and the new version of the code, so
// constructs that span several lines keep their colour.
func Highlight(filename string, f *diff.File) (string, [][]Span) {
	lexer := lexers.Match(filename)
	if lexer == nil {
		return "", nil
	}
	lang := lexer.Config().Name
	lexer = chroma.Coalesce(lexer)
	spans := make([][]Span, len(f.Lines))
	for i, start := range f.Hunks {
		end := len(f.Lines)
		if i+1 < len(f.Hunks) {
			end = f.Hunks[i+1]
		}
		highlightSide(lexer, f.Lines, spans, start+1, end, diff.Removed)
		highlightSide(lexer, f.Lines, spans, start+1, end, diff.Added)
	}
	return lang, spans
}

func highlightSide(lexer chroma.Lexer, lines []diff.Line, spans [][]Span, start, end int, side diff.Kind) {
	var indexes []int
	var text strings.Builder
	for i := start; i < end; i++ {
		k := lines[i].Kind
		if k != diff.Context && k != side {
			continue
		}
		indexes = append(indexes, i)
		text.WriteString(lines[i].Text)
		text.WriteByte('\n')
	}
	if len(indexes) == 0 {
		return
	}
	it, err := lexer.Tokenise(nil, text.String())
	if err != nil {
		return
	}
	row := 0
	var current []Span
	for tok := it(); tok != chroma.EOF; tok = it() {
		class := classify(tok.Type)
		for part := range strings.SplitAfterSeq(tok.Value, "\n") {
			value, newline := strings.CutSuffix(part, "\n")
			if value != "" {
				current = append(current, Span{Text: value, Class: class})
			}
			if newline {
				if row < len(indexes) && (side == diff.Added || lines[indexes[row]].Kind != diff.Context) {
					spans[indexes[row]] = current
				}
				current = nil
				row++
			}
		}
	}
}

func classify(t chroma.TokenType) Class {
	switch {
	case t.InCategory(chroma.Comment):
		return Comment
	case t.InSubCategory(chroma.LiteralString):
		return String
	case t.InSubCategory(chroma.LiteralNumber):
		return Number
	case t == chroma.KeywordType, t == chroma.NameClass, t == chroma.NameBuiltin:
		return Type
	case t.InCategory(chroma.Keyword):
		return Keyword
	case t == chroma.NameFunction, t == chroma.NameFunctionMagic, t == chroma.NameDecorator:
		return Func
	}
	return Plain
}
