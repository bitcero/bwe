package ui

import (
	"testing"

	"github.com/bitcero/bwe/internal/i18n"
)

func TestPullRequestAsksForGhWhenItIsMissing(t *testing.T) {
	m := &Model{t: i18n.Languages[0], sel: "/repo"}
	if cmd := m.run("p"); cmd != nil {
		t.Fatal("ran a command without gh")
	}
	if m.notice.text != m.t.NeedGh || !m.notice.err {
		t.Fatalf("notice %+v", m.notice)
	}
}
