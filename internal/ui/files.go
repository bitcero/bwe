package ui

import (
	"path"
	"slices"
	"strings"

	"github.com/bitcero/bwe/internal/git"
)

type group int

const (
	groupStaged group = iota
	groupUnstaged
	groupConflict
	groupUntracked
	groupCommit
)

type fileItem struct {
	group   group
	path    string
	orig    string
	code    byte
	added   int
	removed int
	binary  bool
	counted bool
}

func localItems(st git.Status, staged, unstaged map[string]git.FileStat) []fileItem {
	var items []fileItem
	for _, g := range []group{groupStaged, groupUnstaged, groupConflict, groupUntracked} {
		for _, c := range st.Changes {
			item := fileItem{group: g, path: c.Path}
			switch {
			case g == groupStaged && c.State == git.Tracked && c.Staged != 0:
				item.code, item.orig = c.Staged, c.Orig
				item.count(staged)
			case g == groupUnstaged && c.State == git.Tracked && c.Unstaged != 0:
				item.code = c.Unstaged
				item.count(unstaged)
			case g == groupConflict && c.State == git.Conflicted:
				item.code = 'U'
			case g == groupUntracked && c.State == git.Untracked:
				item.code = '?'
			default:
				continue
			}
			items = append(items, item)
		}
	}
	sortByFolder(items)
	return items
}

func sortByFolder(items []fileItem) {
	slices.SortStableFunc(items, func(a, b fileItem) int {
		if a.group != b.group {
			return int(a.group) - int(b.group)
		}
		if c := strings.Compare(folder(a.path), folder(b.path)); c != 0 {
			return c
		}
		return strings.Compare(a.path, b.path)
	})
}

func folder(p string) string {
	if dir := path.Dir(p); dir != "." {
		return dir + "/"
	}
	return ""
}

func (it *fileItem) count(stats map[string]git.FileStat) {
	st, ok := stats[it.path]
	if !ok {
		return
	}
	it.added, it.removed, it.binary, it.counted = st.Added, st.Removed, st.Binary, true
}

func commitItems(stats []git.FileStat) []fileItem {
	items := make([]fileItem, len(stats))
	for i, st := range stats {
		items[i] = fileItem{group: groupCommit, path: st.Path, orig: st.Orig, code: st.Status, added: st.Added, removed: st.Removed, binary: st.Binary, counted: true}
	}
	sortByFolder(items)
	return items
}

// inCommit says whether the files panel shows a commit instead of the local changes.
func (d *detail) inCommit() bool {
	return d.commit != nil
}

func (d *detail) items() []fileItem {
	if d.inCommit() {
		return d.commitFiles
	}
	return d.files
}

func (d *detail) fileCursor() *list {
	if d.inCommit() {
		return &d.commitFileList
	}
	return &d.fileList
}

func (d *detail) selectedFile() (fileItem, bool) {
	items := d.items()
	l := d.fileCursor()
	if l.cursor < 0 || l.cursor >= len(items) {
		return fileItem{}, false
	}
	return items[l.cursor], true
}

func (d *detail) setLocal(items []fileItem) {
	at := d.fileList.cursor
	if at < len(d.files) {
		prev := d.files[at]
		for i, it := range items {
			if it.group == prev.group && it.path == prev.path {
				at = i
				break
			}
		}
	}
	d.files = items
	d.fileList.cursor = max(min(at, len(items)-1), 0)
}

func (d *detail) separator() bool {
	return d.history.Ref != "" && d.history.AheadDone
}

func (d *detail) commitCount() int {
	return len(d.history.Ahead) + len(d.history.Base)
}

func (d *detail) commitAt(i int) (git.Commit, bool) {
	if i < 0 || i >= d.commitCount() {
		return git.Commit{}, false
	}
	if i < len(d.history.Ahead) {
		return d.history.Ahead[i], true
	}
	return d.history.Base[i-len(d.history.Ahead)], true
}

// fileRow is a group title, a folder header or a file; only files have an item.
type fileRow struct {
	label  group
	folder string
	item   int
	last   bool
}

func (r fileRow) header() bool { return r.item < 0 }

func fileRows(d *detail) []fileRow {
	items := d.items()
	rows := make([]fileRow, 0, len(items)*2)
	for i, it := range items {
		newGroup := i == 0 || items[i-1].group != it.group
		if !d.inCommit() && newGroup {
			rows = append(rows, fileRow{label: it.group, item: -1})
		}
		dir := folder(it.path)
		if dir != "" && (newGroup || folder(items[i-1].path) != dir) {
			rows = append(rows, fileRow{folder: dir, item: -1})
		}
		next := i + 1
		last := next == len(items) || items[next].group != it.group || folder(items[next].path) != dir
		rows = append(rows, fileRow{folder: dir, item: i, last: last})
	}
	return rows
}
