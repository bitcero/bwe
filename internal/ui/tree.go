package ui

import (
	"slices"
	"strings"
	"time"

	"github.com/bitcero/bwe/internal/git"
)

type tree struct {
	rows    []row
	cursor  int
	offset  int
	free    bool
	filter  string
	editing bool
	changed bool
	byName  bool
	shown   int
	total   int
}

func (t *tree) narrowed() bool {
	return t.filter != "" || t.changed
}

type row struct {
	path     string
	name     string
	worktree bool
	last     bool
	context  bool
	match    int
}

func (m *Model) rebuildTree() {
	t := &m.tree
	t.rows = t.rows[:0]
	t.shown, t.total = 0, 0
	query := strings.ToLower(t.filter)
	repos := m.repos
	if !t.byName {
		repos = m.byActivity()
	}
	for _, repo := range repos {
		t.total += 1 + len(repo.Worktrees)
		repoAt, repoMatch := m.match(query, repo.Path, repo.Name)
		var wts []row
		for _, wt := range repo.Worktrees {
			at, ok := m.match(query, wt.Path, wt.Name)
			if (ok || repoMatch) && m.keeps(wt.Path) {
				wts = append(wts, row{path: wt.Path, name: wt.Name, worktree: true, match: at})
			}
		}
		repoShown := repoMatch && m.keeps(repo.Path)
		if !repoShown && len(wts) == 0 {
			continue
		}
		if len(wts) > 0 {
			wts[len(wts)-1].last = true
		}
		t.rows = append(t.rows, row{path: repo.Path, name: repo.Name, match: repoAt, context: !repoShown})
		t.rows = append(t.rows, wts...)
	}
	for _, r := range t.rows {
		if !r.context {
			t.shown++
		}
	}
	t.cursor = m.rowOf(m.sel)
}

// keeps says whether a repo passes the "only with changes" view; a repo git
// could not read stays, since its state is unknown.
func (m *Model) keeps(path string) bool {
	if !m.tree.changed {
		return true
	}
	if _, failed := m.failures[path]; failed {
		return true
	}
	return len(m.summaries[path].Status.Changes) > 0
}

// byActivity orders repos by their latest activity, counting their worktrees,
// and the worktrees of each repo by theirs; ties keep the name order.
func (m *Model) byActivity() []git.Repo {
	latest := func(path string) time.Time { return m.summaries[path].Activity }
	newer := func(a, b time.Time) int { return b.Compare(a) }

	repos := make([]git.Repo, len(m.repos))
	activity := make(map[string]time.Time, len(m.repos))
	for i, r := range m.repos {
		r.Worktrees = slices.Clone(r.Worktrees)
		slices.SortStableFunc(r.Worktrees, func(a, b git.Worktree) int { return newer(latest(a.Path), latest(b.Path)) })
		at := latest(r.Path)
		for _, wt := range r.Worktrees {
			if l := latest(wt.Path); l.After(at) {
				at = l
			}
		}
		repos[i], activity[r.Path] = r, at
	}
	slices.SortStableFunc(repos, func(a, b git.Repo) int { return newer(activity[a.Path], activity[b.Path]) })
	return repos
}

func (m *Model) match(query, path, name string) (int, bool) {
	if query == "" {
		return -1, true
	}
	lower := strings.ToLower(name)
	if i := strings.Index(lower, query); i >= 0 {
		if len(lower) != len(name) {
			return -1, true
		}
		return i, true
	}
	return -1, strings.Contains(strings.ToLower(m.summaries[path].Status.Branch), query)
}

func (m *Model) rowOf(path string) int {
	first := -1
	for i, r := range m.tree.rows {
		if r.context {
			continue
		}
		if r.path == path {
			return i
		}
		if first < 0 {
			first = i
		}
	}
	return first
}

func (m *Model) moveTree(delta int) {
	rows := m.tree.rows
	i := m.tree.cursor
	for step := 0; step != delta; {
		dir := 1
		if delta < 0 {
			dir = -1
		}
		next := i + dir
		for next >= 0 && next < len(rows) && rows[next].context {
			next += dir
		}
		if next < 0 || next >= len(rows) {
			break
		}
		i = next
		step += dir
	}
	m.tree.cursor = i
	m.tree.free = false
}

func (m *Model) treeEdge(last bool) {
	m.tree.free = false
	m.tree.cursor = -1
	for i, r := range m.tree.rows {
		if r.context {
			continue
		}
		if m.tree.cursor < 0 || last {
			m.tree.cursor = i
		}
	}
}

func (m *Model) selectedPath() string {
	if m.tree.cursor < 0 || m.tree.cursor >= len(m.tree.rows) {
		return ""
	}
	return m.tree.rows[m.tree.cursor].path
}

func (m *Model) repoName(path string) string {
	for _, r := range m.repos {
		if r.Path == path {
			return r.Name
		}
		for _, wt := range r.Worktrees {
			if wt.Path == path {
				return wt.Name
			}
		}
	}
	return path
}

func (m *Model) paths() []string {
	var list []string
	for _, r := range m.repos {
		list = append(list, r.Path)
		for _, wt := range r.Worktrees {
			list = append(list, wt.Path)
		}
	}
	return list
}
