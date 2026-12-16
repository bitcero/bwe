package diff

import (
	"bytes"
	"strconv"
	"strings"
)

type Kind uint8

const (
	Context Kind = iota
	Added
	Removed
	Hunk
	NoNewline
)

type Line struct {
	Kind Kind
	Old  int
	New  int
	Text string
}

type File struct {
	Lines   []Line
	Hunks   []int
	Added   int
	Removed int
	Binary  bool
}

func (f *File) FirstChange() int {
	for _, l := range f.Lines {
		switch l.Kind {
		case Added:
			return l.New
		case Removed:
			return max(l.New, 1)
		}
	}
	return 0
}

func Parse(b []byte) File {
	var f File
	var oldNo, newNo int
	inHunk := false
	for raw := range bytes.Lines(b) {
		text := strings.TrimRight(string(raw), "\r\n")
		if strings.HasPrefix(text, "@@") {
			oldNo, newNo = hunkStart(text)
			f.Hunks = append(f.Hunks, len(f.Lines))
			f.Lines = append(f.Lines, Line{Kind: Hunk, Text: text})
			inHunk = true
			continue
		}
		if !inHunk {
			if strings.HasPrefix(text, "Binary files ") {
				f.Binary = true
			}
			continue
		}
		if text == "" {
			f.Lines = append(f.Lines, Line{Kind: Context, Old: oldNo, New: newNo})
			oldNo++
			newNo++
			continue
		}
		switch text[0] {
		case ' ':
			f.Lines = append(f.Lines, Line{Kind: Context, Old: oldNo, New: newNo, Text: text[1:]})
			oldNo++
			newNo++
		case '+':
			f.Lines = append(f.Lines, Line{Kind: Added, New: newNo, Text: text[1:]})
			newNo++
			f.Added++
		case '-':
			f.Lines = append(f.Lines, Line{Kind: Removed, Old: oldNo, New: newNo, Text: text[1:]})
			oldNo++
			f.Removed++
		case '\\':
			f.Lines = append(f.Lines, Line{Kind: NoNewline, Text: text[2:]})
		default:
			inHunk = false
		}
	}
	return f
}

func hunkStart(header string) (int, int) {
	fields := strings.Fields(header)
	if len(fields) < 3 {
		return 0, 0
	}
	return rangeStart(fields[1]), rangeStart(fields[2])
}

func rangeStart(r string) int {
	if len(r) < 2 {
		return 0
	}
	start, _, _ := strings.Cut(r[1:], ",")
	n, _ := strconv.Atoi(start)
	return n
}
