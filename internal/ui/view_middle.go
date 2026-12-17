package ui

import (
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bitcero/bwe/internal/git"
	"github.com/bitcero/bwe/internal/theme"
)

func (m *Model) middleColumn(l layout) []string {
	w := l.mid
	out := make([]string, 0, l.body)
	if m.sel == "" {
		for range l.body {
			out = append(out, blank(w))
		}
		return out
	}
	name := newLine(w, none)
	name.add(strong, " "+filepath.Base(m.sel))
	out = append(out, name.String(), m.branchInfo(w), blank(w))
	commits := frame(m.commitsTitle(), m.focus == panelCommits, w, l.commitsHeight, m.commitRows(l))
	if m.detail.inCommit() {
		out = append(out, commits...)
		return append(out, m.filesPanel(l)...)
	}
	out = append(out, m.filesPanel(l)...)
	return append(out, commits...)
}

func (m *Model) branchInfo(w int) string {
	s := m.detail.summary
	st := s.Status
	prefix, name := m.t.Branch, st.Branch
	if name == "" {
		prefix, name = m.t.Detached, branchLabel("", st.Head)
	}

	var tail []seg
	switch {
	case st.Head == "" && st.Branch == "":
		prefix, name = m.t.NoBranchInfo, ""
	case st.Head == "":
		tail = []seg{{muted, m.t.NoCommitsYet}}
	case !s.HasCompare():
		tail = []seg{{muted, m.t.NoRemote}}
	default:
		ahead, behind := muted, muted
		if s.Ahead > 0 {
			ahead = fg(blue)
		}
		if s.Behind > 0 {
			behind = fg(purple)
		}
		tail = []seg{{muted, " · "}, {ahead, "↑" + strconv.Itoa(s.Ahead)}, {plain, " "}, {behind, "↓" + strconv.Itoa(s.Behind)}, {muted, fmt.Sprintf(m.t.Against, s.Compare.Name)}}
	}

	ln := newLine(w, none)
	ln.segs(append([]seg{{plain, " "}, {muted, prefix}, {plain, name}}, tail...)...)
	return ln.String()
}

func (m *Model) filesPanel(l layout) []string {
	d := &m.detail
	iw := l.mid - 2
	var body []string
	title := fmt.Sprintf(m.t.FilesTitle, len(d.files))
	if d.inCommit() {
		title = fmt.Sprintf(m.t.CommitFilesTitle, d.commit.Short)
	}
	title = m.numberKey(panelFiles) + " " + title

	if msg, st, ok := m.filesState(); ok {
		body = append(body, padded(iw, []seg{{st, msg}}))
		return frame(title, m.focus == panelFiles, l.mid, l.filesHeight, body)
	}

	rows := fileRows(d)
	items := d.items()
	fl := d.fileCursor()
	for i := fl.offset; i < fl.offset+l.filesBody && i < len(rows); i++ {
		r := rows[i]
		switch {
		case r.header() && r.folder != "":
			body = append(body, padded(iw, []seg{{plain, truncateLeft(r.folder, iw-2)}}))
		case r.header():
			body = append(body, padded(iw, []seg{m.groupLabel(r.label)}))
		default:
			body = append(body, fileRowLine(items[r.item], r, r.item == fl.cursor, iw))
		}
	}
	return frame(title, m.focus == panelFiles, l.mid, l.filesHeight, body)
}

func (m *Model) filesState() (string, style, bool) {
	d := &m.detail
	if d.inCommit() {
		switch {
		case d.commitErr != nil:
			return d.commitErr.Error(), fg(red), true
		case d.commitFiles == nil:
			return m.t.Loading, muted, true
		case len(d.commitFiles) == 0:
			return m.t.CommitNoFiles, muted, true
		}
		return "", plain, false
	}
	switch {
	case d.err != nil:
		return d.err.Error(), fg(red), true
	case len(d.files) > 0:
		return "", plain, false
	case !d.loaded:
		return m.t.Loading, muted, true
	}
	return m.t.NoLocalChanges, muted, true
}

func (m *Model) groupLabel(g group) seg {
	text, bg := m.t.Untracked, current.fgMuted
	switch g {
	case groupStaged:
		text, bg = m.t.Staged, current.green
	case groupUnstaged:
		text, bg = m.t.Unstaged, current.amber
	case groupConflict:
		text, bg = m.t.Conflicted, current.red
	}
	return seg{style{fg: sgrColor(readableOn(bg)), bg: sgrColor(bg), bold: true}, " " + text + " "}
}

// readableOn picks the text color for bg: the theme's background or text color,
// whichever reads better, or black or white when neither reads well, as on the
// middle tones some themes use.
func readableOn(bg theme.RGB) theme.RGB {
	best := current.bgApp
	if theme.Contrast(current.fgText, bg) > theme.Contrast(best, bg) {
		best = current.fgText
	}
	if theme.Contrast(best, bg) >= 4.5 {
		return best
	}
	black, white := theme.RGB{0, 0, 0}, theme.RGB{255, 255, 255}
	if theme.Contrast(black, bg) >= theme.Contrast(white, bg) {
		return black
	}
	return white
}

func codeColor(c byte) color {
	switch c {
	case 'A':
		return green
	case 'D', 'U':
		return red
	case 'R', 'C':
		return blue
	case '?':
		return fgMuted
	}
	return amber
}

func fileRowLine(it fileItem, r fileRow, selected bool, iw int) string {
	bg := none
	if selected {
		bg = bgSelect
	}
	var right []seg
	switch {
	case it.binary:
		right = []seg{{muted, "bin"}, {plain, " "}}
	case it.counted:
		if it.added > 0 {
			right = append(right, seg{fg(green), "+" + strconv.Itoa(it.added)}, seg{plain, " "})
		}
		if it.removed > 0 {
			right = append(right, seg{fg(red), "−" + strconv.Itoa(it.removed)}, seg{plain, " "})
		}
	}
	rw := 0
	for _, s := range right {
		rw += width(s.text)
	}
	nameSt := plain
	if selected {
		nameSt = strong
	}
	left := []seg{{plain, " "}}
	name := it.path
	if r.folder != "" {
		branch := "├─ "
		if r.last {
			branch = "└─ "
		}
		left = append(left, seg{fg(fgTree), branch})
		name = path.Base(it.path)
	}
	used := 1 + 2 + rw + 1
	for _, s := range left[1:] {
		used += width(s.text)
	}
	left = append(left, seg{fg(codeColor(it.code)), string(it.code)}, seg{plain, " "}, seg{nameSt, truncateLeft(name, max(iw-used, 1))})
	ln := newLine(iw, bg)
	ln.split(left, right)
	return ln.String()
}

func (m *Model) commitsTitle() string {
	title := m.numberKey(panelCommits) + " " + m.t.CommitsTitle
	st := m.detail.summary.Status
	if label := branchLabel(st.Branch, st.Head); label != "" {
		return title + " · " + label
	}
	return title
}

func (m *Model) commitRows(l layout) []string {
	d := &m.detail
	iw := l.mid - 2
	if d.commitCount() == 0 {
		msg := m.t.NoCommits
		if !d.loaded {
			msg = m.t.Loading
		}
		return []string{padded(iw, []seg{{muted, msg}})}
	}
	var body []string
	total := commitLines(d)
	for line := d.commits.offset; line < d.commits.offset+l.commitsBody && line < total; line++ {
		idx := line
		if d.separator() && line >= len(d.history.Ahead) {
			if line == len(d.history.Ahead) {
				body = append(body, separator(d.history.Ref, iw))
				continue
			}
			idx = line - 1
		}
		c, _ := d.commitAt(idx)
		body = append(body, m.commitRow(c, idx < len(d.history.Ahead), idx == d.commits.cursor, iw))
	}
	return body
}

func (m *Model) commitRow(c git.Commit, ahead, selected bool, iw int) string {
	bg := none
	if selected {
		bg = bgSelect
	}
	marker := seg{plain, " "}
	if ahead {
		marker = seg{fg(blue), "↑"}
	}
	subject := plain
	if d := m.detail; d.inCommit() && d.commit.Hash == c.Hash {
		subject = strong
	}
	ln := newLine(iw, bg)
	ln.split(
		[]seg{{plain, " "}, marker, {plain, " "}, {fg(hashFg), c.Short}, {plain, " "}, {subject, c.Subject}},
		[]seg{{muted, m.relative(c.Time)}, {plain, " "}},
	)
	return ln.String()
}

func separator(ref string, iw int) string {
	label := " " + ref + " "
	side := max(iw-2-width(label), 0)
	ln := newLine(iw, none)
	ln.segs(seg{plain, " "}, seg{fg(border), strings.Repeat("╌", side/2)}, seg{muted, label}, seg{fg(border), strings.Repeat("╌", side-side/2)})
	return ln.String()
}
