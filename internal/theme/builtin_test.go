package theme

import (
	"math"
	"testing"
)

// contrast is the WCAG contrast ratio between two colors.
func contrast(a, b RGB) float64 {
	luminance := func(c RGB) float64 {
		var l [3]float64
		for i, v := range c {
			s := float64(v) / 255
			if s <= 0.03928 {
				l[i] = s / 12.92
			} else {
				l[i] = math.Pow((s+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*l[0] + 0.7152*l[1] + 0.0722*l[2]
	}
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestCenoteTextIsReadableOnItsBackground(t *testing.T) {
	cenote, ok := FindBuiltin("Cenote")
	if !ok {
		t.Fatal("Cenote is missing")
	}
	bg := cenote.Colors["background"]
	for _, key := range []string{"foreground", "bright_foreground", "dark_foreground", "accent", "green", "red", "yellow", "orange", "magenta", "blue", "cyan"} {
		if ratio := contrast(cenote.Colors[key], bg); ratio < 4.5 {
			t.Errorf("%s has contrast %.2f on the background, below 4.5", key, ratio)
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
