package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Config holds the choices bwe remembers between sessions.
type Config struct {
	Language     string `json:"language,omitempty"`
	Editor       string `json:"editor,omitempty"`
	FolderEditor string `json:"folder_editor,omitempty"`
	SortByName   bool   `json:"sort_by_name,omitempty"`
	OnlyChanged  bool   `json:"only_changed,omitempty"`
	Theme        string `json:"theme,omitempty"`
	// OwnTheme is how files saved before Theme existed recorded the choice of
	// bwe's own colors; it is read, and replaced by Theme on the next save.
	OwnTheme bool `json:"own_theme,omitempty"`
}

// ThemeName returns the chosen theme, or "" when none was chosen.
func (c Config) ThemeName() string {
	if c.Theme == "" && c.OwnTheme {
		return "bwe"
	}
	return c.Theme
}

func (c *Config) SetTheme(name string) {
	c.Theme, c.OwnTheme = name, false
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "bwe", "config.json"), nil
}

// Load returns the saved choices; without a saved file it returns none.
func Load() (Config, error) {
	p, err := path()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", p, err)
	}
	return c, nil
}

// Save writes the file whole and replaces the old one in one step, so a crash
// never leaves it half written.
func (c Config) Save() error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := c.write(p); err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	return nil
}

func (c Config) write(p string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), "config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}
