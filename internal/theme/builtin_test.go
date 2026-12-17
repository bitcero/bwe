package theme

import "testing"

func TestOwnThemesTextIsReadableOnTheirBackground(t *testing.T) {
	for _, name := range []string{"Cenote", "Caliza"} {
		own, ok := FindBuiltin(name)
		if !ok {
			t.Fatalf("%s is missing", name)
		}
		bg := own.Colors["background"]
		for _, key := range []string{"foreground", "bright_foreground", "dark_foreground", "accent", "green", "red", "yellow", "orange", "magenta", "blue", "cyan"} {
			if ratio := Contrast(own.Colors[key], bg); ratio < 4.5 {
				t.Errorf("%s: %s has contrast %.2f on the background, below 4.5", name, key, ratio)
			}
		}
	}
}

func TestEveryBuiltinDefinesTheColorsBweUses(t *testing.T) {
	keys := []string{"background", "lighter_background", "selection", "muted", "foreground", "bright_foreground",
		"dark_foreground", "accent", "green", "red", "yellow", "orange", "magenta", "blue", "cyan"}
	for _, b := range Builtins {
		for _, key := range keys {
			if _, ok := b.Colors[key]; !ok {
				t.Errorf("%s lacks %s", b.Name, key)
			}
		}
	}
}
