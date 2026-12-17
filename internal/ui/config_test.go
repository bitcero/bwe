package ui

import (
	"testing"

	"github.com/bitcero/bwe/internal/config"
	"github.com/bitcero/bwe/internal/i18n"
)

func TestNewStartsWithTheSavedChoices(t *testing.T) {
	m := New(t.TempDir(), i18n.Languages[0], config.Config{SortByName: true, OnlyChanged: true}, nil)
	if !m.tree.byName || !m.tree.changed {
		t.Fatalf("by name %v, only changed %v", m.tree.byName, m.tree.changed)
	}
}

func TestChangingTheOrderSavesIt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := New(t.TempDir(), i18n.Languages[0], config.Config{}, nil)

	m.run("s")
	saved, err := config.Load()
	if err != nil || !saved.SortByName {
		t.Fatalf("saved %+v err %v", saved, err)
	}
}

func TestChoosingALanguageSavesIt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := New(t.TempDir(), i18n.Languages[0], config.Config{}, nil)
	m.openLanguages()

	m.pick(1)
	saved, err := config.Load()
	if err != nil || saved.Language != i18n.Languages[1].Code || m.t != i18n.Languages[1] {
		t.Fatalf("saved %+v err %v", saved, err)
	}
}

func TestChoosingOwnThemeUsesBweColorsAndSavesIt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Cleanup(func() { apply(defaultScheme) })
	m := New(t.TempDir(), i18n.Languages[0], config.Config{}, nil)
	m.openThemes()
	options := m.themeOptions()

	m.pick(len(options) - 1)

	saved, err := config.Load()
	if err != nil || !saved.OwnTheme || !m.ownTheme || current != defaultScheme {
		t.Fatalf("saved %+v err %v own %v", saved, err, m.ownTheme)
	}
	if options[len(options)-1] != ownThemeName {
		t.Fatalf("options %v", options)
	}
}

func TestQuickChangesAreAllSaved(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	m := New(t.TempDir(), i18n.Languages[0], config.Config{}, nil)

	m.run("s")
	m.run("c")
	saved, err := config.Load()
	if err != nil || !saved.SortByName || !saved.OnlyChanged {
		t.Fatalf("saved %+v err %v", saved, err)
	}
}
