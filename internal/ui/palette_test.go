package ui

import (
	"testing"

	"github.com/bitcero/bwe/internal/i18n"
)

func paletteNames(m *Model) []string {
	var names []string
	for _, c := range m.paletteMatches() {
		names = append(names, c.name)
	}
	return names
}

func TestPaletteFindsCommandsByNameOrKey(t *testing.T) {
	m := &Model{t: i18n.Languages[0], palette: &palette{query: "HUNK"}}
	if got := paletteNames(m); len(got) != 2 || got[0] != "Next hunk" || got[1] != "Previous hunk" {
		t.Fatalf("by name: %q", got)
	}
	m.palette.query = "y"
	got := paletteNames(m)
	found := false
	for _, name := range got {
		if name == m.t.CmdCopy {
			found = true
		}
	}
	if !found {
		t.Fatalf("by key: %q", got)
	}
}

func TestPaletteRunsAPanelCommandOnItsPanel(t *testing.T) {
	m := &Model{t: i18n.Languages[0], focus: panelRepos, palette: &palette{query: "go to diff"}}
	m.runCommand(0)
	if m.palette != nil || m.focus != panelDiff {
		t.Fatalf("palette open %v focus %d", m.palette != nil, m.focus)
	}

	m.palette = &palette{query: "search the diff"}
	m.focus = panelRepos
	m.runCommand(0)
	if m.focus != panelDiff || !m.search.editing {
		t.Fatalf("focus %d searching %v", m.focus, m.search.editing)
	}
}
