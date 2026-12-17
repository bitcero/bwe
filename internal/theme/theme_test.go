package theme

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadReadsTheHexColorsOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.toml")
	content := "mode = \"dark\"\n\naccent = \"#82FB9C\"\nbackground = \"#0B0C16\"\nhyprland_active_border = \"rgba(26a269ee) rgba(2ec27eee) 45deg\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	colors, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Colors{"accent": {0x82, 0xfb, 0x9c}, "background": {0x0b, 0x0c, 0x16}}
	if len(colors) != len(want) || colors["accent"] != want["accent"] || colors["background"] != want["background"] {
		t.Fatalf("colors %v", colors)
	}
}

func TestChangedNoticesANewPalette(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.toml")
	if _, _, ok := Changed(path, time.Time{}); ok {
		t.Fatal("found a palette that does not exist")
	}
	if err := os.WriteFile(path, []byte("accent = \"#000000\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mod, changed, ok := Changed(path, time.Time{})
	if !ok || !changed {
		t.Fatal("missed the new palette")
	}
	if _, changed, _ := Changed(path, mod); changed {
		t.Fatal("reported an unchanged palette as changed")
	}
}

func TestBlendMixesTowardsTheFirstColor(t *testing.T) {
	if got := Blend(RGB{200, 100, 0}, RGB{0, 0, 0}, 0.5); got != (RGB{100, 50, 0}) {
		t.Fatalf("blend %v", got)
	}
}
