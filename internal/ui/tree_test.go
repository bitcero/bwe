package ui

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bitcero/bwe/internal/git"
)

func treePaths(m *Model) []string {
	var out []string
	for _, r := range m.tree.rows {
		out = append(out, r.path)
	}
	return out
}

func TestTreeOrdersReposAndWorktreesByActivity(t *testing.T) {
	now := time.Now()
	m := &Model{
		repos: []git.Repo{
			{Path: "/a", Name: "a"},
			{Path: "/b", Name: "b", Worktrees: []git.Worktree{{Path: "/b-old", Name: "old"}, {Path: "/b-new", Name: "new"}}},
			{Path: "/c", Name: "c"},
		},
		summaries: map[string]git.Summary{
			"/a":     {Activity: now.Add(-2 * time.Hour)},
			"/b":     {Activity: now.Add(-5 * time.Hour)},
			"/b-old": {Activity: now.Add(-4 * time.Hour)},
			"/b-new": {Activity: now.Add(-time.Hour)},
		},
	}
	m.rebuildTree()

	want := []string{"/b", "/b-new", "/b-old", "/a", "/c"}
	if got := treePaths(m); !slices.Equal(got, want) {
		t.Fatalf("rows %v, want %v", got, want)
	}
}

func TestTreeSortsByNameWhenAsked(t *testing.T) {
	m := &Model{
		repos: []git.Repo{
			{Path: "/a", Name: "a"},
			{Path: "/b", Name: "b", Worktrees: []git.Worktree{{Path: "/b-new", Name: "new"}, {Path: "/b-old", Name: "old"}}},
		},
		summaries: map[string]git.Summary{
			"/b":     {Activity: time.Now()},
			"/b-old": {Activity: time.Now()},
		},
	}
	m.tree.byName = true
	m.rebuildTree()

	if got := treePaths(m); !slices.Equal(got, []string{"/a", "/b", "/b-new", "/b-old"}) {
		t.Fatalf("rows %v", got)
	}
}

func TestTreeShowsOnlyReposWithChanges(t *testing.T) {
	changed := git.Summary{Status: git.Status{Changes: []git.Change{{Path: "x", Unstaged: 'M'}}}}
	m := &Model{
		repos: []git.Repo{
			{Path: "/a", Name: "a"},
			{Path: "/b", Name: "b", Worktrees: []git.Worktree{{Path: "/b-wt", Name: "wt"}, {Path: "/b-clean", Name: "clean"}}},
			{Path: "/c", Name: "c"},
		},
		summaries: map[string]git.Summary{"/b-wt": changed, "/c": changed},
	}
	m.tree.changed = true
	m.rebuildTree()

	if got := treePaths(m); !slices.Equal(got, []string{"/b", "/b-wt", "/c"}) {
		t.Fatalf("rows %v", got)
	}
	if !m.tree.rows[0].context || m.tree.rows[1].context || m.tree.shown != 2 {
		t.Fatalf("clean parent must be context only: %+v shown %d", m.tree.rows, m.tree.shown)
	}
}

func TestChangesViewKeepsReposGitCouldNotRead(t *testing.T) {
	m := &Model{
		repos:     []git.Repo{{Path: "/broken", Name: "broken"}, {Path: "/clean", Name: "clean"}},
		summaries: map[string]git.Summary{},
		failures:  map[string]error{"/broken": errors.New("bad object")},
	}
	m.tree.changed = true
	m.rebuildTree()

	if got := treePaths(m); !slices.Equal(got, []string{"/broken"}) {
		t.Fatalf("rows %v", got)
	}
}

func TestSelectionFollowsWhenTheSelectedRepoLeavesTheChangesView(t *testing.T) {
	changed := git.Summary{Status: git.Status{Head: "abc", Changes: []git.Change{{Path: "x", Unstaged: 'M'}}}}
	m := &Model{
		repos:     []git.Repo{{Path: "/a", Name: "a"}, {Path: "/b", Name: "b"}},
		summaries: map[string]git.Summary{"/a": changed, "/b": changed},
		failures:  map[string]error{},
	}
	m.tree.changed = true
	m.rebuildTree()
	m.selectionChanged()
	if m.sel != "/a" {
		t.Fatalf("selected %q", m.sel)
	}

	m.onDetail(detailMsg{path: "/a", summary: git.Summary{Status: git.Status{Head: "abc"}}})

	if m.sel != "/b" || m.detail.path != "/b" {
		t.Fatalf("selected %q, detail of %q", m.sel, m.detail.path)
	}
}
