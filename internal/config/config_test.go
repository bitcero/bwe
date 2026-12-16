package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWithoutAFileReturnsNoChoices(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	c, err := Load()
	if err != nil || c != (Config{}) {
		t.Fatalf("config %+v err %v", c, err)
	}
}

func TestSaveAndLoadKeepTheChoices(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	want := Config{Language: "es", Editor: "Zed", SortByName: true, OnlyChanged: true}
	if err := want.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil || got != want {
		t.Fatalf("config %+v err %v", got, err)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "bwe"))
	if err != nil || len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("files left behind: %v %v", entries, err)
	}
}

func TestLoadReportsABrokenFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.MkdirAll(filepath.Join(dir, "bwe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bwe", "config.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "bwe", "config.json")) {
		t.Fatalf("error %v does not name the file", err)
	}
}
