package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bitcero/bwe/internal/config"
	"github.com/bitcero/bwe/internal/i18n"
	"github.com/bitcero/bwe/internal/ui"

	tea "charm.land/bubbletea/v2"
)

func main() {
	cfg, cfgErr := config.Load()
	t := i18n.ByCode(cfg.Language)
	if t == nil {
		t = i18n.Detect()
	}
	root, err := rootDir(t)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bwe:", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(ui.New(root, t, cfg, cfgErr)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "bwe:", err)
		os.Exit(1)
	}
}

func rootDir(t *i18n.Text) (string, error) {
	dir := "."
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf(t.NotADirectory, dir)
	}
	return abs, nil
}
