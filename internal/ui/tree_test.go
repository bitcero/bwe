package ui

import (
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
