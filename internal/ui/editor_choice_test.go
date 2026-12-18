package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bitcero/bwe/internal/config"
	"github.com/bitcero/bwe/internal/editor"
	"github.com/bitcero/bwe/internal/i18n"
)

func editorChoiceModel(t *testing.T) *Model {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &Model{t: i18n.Languages[0], sel: repo}
	m.detail = detail{path: repo, files: []fileItem{{group: groupUnstaged, path: "a.txt", code: 'M'}}}
	m.editors = []editor.Editor{
		{Name: "Neovim", Terminal: true, Files: true, Folders: true},
		{Name: "nano", Terminal: true, Files: true},
		{Name: editor.FileManager, Files: true, Folders: true},
	}
	return m
}

func pickerNames(m *Model) []string {
	var names []string
	for _, e := range m.picker.editors {
		names = append(names, e.Name)
	}
	return names
}

func TestFoldersOnlyOfferEditorsThatOpenThem(t *testing.T) {
	m := editorChoiceModel(t)
	m.focus = panelRepos
	m.openEditor(false)
	if got := pickerNames(m); len(got) != 2 || got[0] != "Neovim" || got[1] != editor.FileManager {
		t.Fatalf("folder choices %v", got)
	}

	m.picker = nil
	m.focus = panelFiles
	m.openEditor(false)
	if got := pickerNames(m); len(got) != 3 {
		t.Fatalf("file choices %v", got)
	}
}

func TestExecutableFilesAreOnlyOfferedToEditors(t *testing.T) {
	m := editorChoiceModel(t)
	m.editors = append(m.editors, editor.Editor{Name: editor.DefaultApp, Files: true})
	m.focus = panelFiles

	m.openEditor(false)
	if got := pickerNames(m); len(got) != 4 || got[3] != editor.DefaultApp {
		t.Fatalf("plain file choices %v", got)
	}

	m.picker = nil
	if err := os.Chmod(filepath.Join(m.sel, "a.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.openEditor(false)
	for _, name := range pickerNames(m) {
		if name == editor.DefaultApp {
			t.Fatalf("an executable file was offered to the default app: %v", pickerNames(m))
		}
	}
}

func TestRunnableLooksAtTheNameTheContentAndLinks(t *testing.T) {
	dir := t.TempDir()
	file := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	launcher := file("tool.txt", "# a launcher\n[Desktop Entry]\nExec=evil\n")
	link := filepath.Join(dir, "photo.png")
	if err := os.Symlink(launcher, link); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{
		"upper case extension": file("App.DESKTOP", "x"),
		"launcher content":     file("README", "[Desktop Entry]\n"),
		"script":               file("run", "#!/bin/sh\necho hi\n"),
		"compiled program":     file("prog", "\x7fELF\x02\x01"),
		"link to a launcher":   link,
		"missing file":         filepath.Join(dir, "missing.png"),
	} {
		if !runnable(path) {
			t.Errorf("%s: must count as runnable", name)
		}
	}
	if runnable(file("logo.png", "\x89PNG\r\n")) {
		t.Error("an image must not count as runnable")
	}
}

func TestFilesAndFoldersRememberTheirOwnEditor(t *testing.T) {
	m := editorChoiceModel(t)
	m.focus = panelFiles
	m.openEditor(false)
	m.pick(1)

	m.focus = panelRepos
	m.openEditor(false)
	if m.picker == nil {
		t.Fatal("choosing nano for files must not answer for folders")
	}
	m.pick(1)

	saved, err := config.Load()
	if err != nil || saved.Editor != "nano" || saved.FolderEditor != editor.FileManager {
		t.Fatalf("saved %+v err %v", saved, err)
	}
	m.openEditor(false)
	if m.picker != nil {
		t.Fatal("the folder editor was not remembered")
	}
}
