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

func TestChoosingABuiltinThemeAppliesAndSavesIt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Cleanup(func() { apply(defaultScheme) })
	m := New(t.TempDir(), i18n.Languages[0], config.Config{}, nil)
	m.openThemes()
	options := m.themeOptions()

	m.pick(len(options) - 1)

	saved, err := config.Load()
	if err != nil || saved.ThemeName() != "Ayu Light" || m.themeName != "Ayu Light" || current == defaultScheme {
		t.Fatalf("saved %+v err %v theme %q", saved, err, m.themeName)
	}
	if options[len(options)-1] != "Ayu Light" {
		t.Fatalf("options %v", options)
	}
}

func TestChoosingBweUsesItsOwnColors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Cleanup(func() { apply(defaultScheme) })
	m := New(t.TempDir(), i18n.Languages[0], config.Config{Theme: "Dracula"}, nil)
	for i, name := range m.themeOptions() {
		if name == ownTheme {
			m.openThemes()
			m.pick(i)
		}
	}
	if m.themeName != ownTheme || current != defaultScheme || m.followsOmarchy() {
		t.Fatalf("theme %q follows Omarchy %v", m.themeName, m.followsOmarchy())
	}
}

func TestAnOldOwnThemeChoiceStillMeansBwe(t *testing.T) {
	m := New(t.TempDir(), i18n.Languages[0], config.Config{OwnTheme: true}, nil)
	if m.themeName != ownTheme {
		t.Fatalf("theme %q", m.themeName)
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
