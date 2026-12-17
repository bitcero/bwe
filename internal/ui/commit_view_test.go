package ui

import (
	"testing"

	"github.com/bitcero/bwe/internal/git"
	"github.com/bitcero/bwe/internal/i18n"
)

func commitViewModel() *Model {
	m := &Model{t: i18n.Languages[0], width: 160, height: 40, focus: panelCommits}
	m.detail.history = git.History{Base: []git.Commit{{Hash: "a", Short: "a"}, {Hash: "b", Short: "b"}}, AheadDone: true, BaseDone: true}
	return m
}

func TestCommitViewKeepsTheSameHeightsForEveryCommit(t *testing.T) {
	m := commitViewModel()
	m.run("enter")
	first := m.layout()
	m.detail.commitFiles = make([]fileItem, 30)
	second := m.layout()

	if !m.detail.inCommit() || first.commitsHeight != second.commitsHeight || first.filesHeight != second.filesHeight {
		t.Fatalf("heights changed: %+v then %+v", first, second)
	}
}

func TestPanelKeysFollowTheScreenOrderInTheCommitView(t *testing.T) {
	m := commitViewModel()
	m.run("enter")

	m.run("1")
	m.run("right")
	if m.focus != panelCommits {
		t.Fatalf("right from repos went to panel %d", m.focus)
	}
	m.run("tab")
	if m.focus != panelFiles {
		t.Fatalf("tab from commits went to panel %d", m.focus)
	}
	m.run("2")
	if m.focus != panelCommits || m.numberKey(panelFiles) != "3" {
		t.Fatalf("2 went to panel %d; files is number %s", m.focus, m.numberKey(panelFiles))
	}
}

func TestEscLeavesTheCommitBeforeClearingTheFilter(t *testing.T) {
	m := commitViewModel()
	m.tree.filter = "x"
	m.run("enter")
	m.run("esc")

	if m.detail.inCommit() || m.tree.filter != "x" {
		t.Fatalf("in commit %v, filter %q", m.detail.inCommit(), m.tree.filter)
	}
}
