package ui

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bitcero/bwe/internal/theme"
)

func TestTextFromReposCannotSendTerminalCommands(t *testing.T) {
	subject := "normal \x1b[31mRED\x1b[0m \x1b]8;;https://evil.example\x07click\x1b]8;;\x07 \x9b2J"
	ln := newLine(200, none)
	ln.add(plain, subject)
	got := ln.String()
	for _, bad := range []string{"\x1b[31m", "\x1b]8", "\x07", "\x9b"} {
		if strings.Contains(got, bad) {
			t.Fatalf("control sequence %q reached the terminal: %q", bad, got)
		}
	}
	if !strings.Contains(got, "click") {
		t.Fatalf("the visible text was lost: %q", got)
	}
}

func TestALoneInvalidByteIsShownAsAMark(t *testing.T) {
	if got := printable("a\x9b2Jb"); got != "a"+string(utf8.RuneError)+"2Jb" {
		t.Fatalf("printable gave %q", got)
	}
}

func TestATabIsShownAsASpace(t *testing.T) {
	if got := printable("@@ -1 +1 @@ func\tmain"); got != "@@ -1 +1 @@ func main" {
		t.Fatalf("printable gave %q", got)
	}
}

func TestPlainTextCarriesTheThemeColors(t *testing.T) {
	ln := newLine(5, none)
	ln.add(plain, "text")
	got := ln.String()
	if !strings.Contains(got, "38;2;"+string(fgText)) || !strings.Contains(got, "48;2;"+string(bgApp)) {
		t.Fatalf("plain text without the theme colors: %q", got)
	}
}

func TestGroupLabelsAreReadableInEveryTheme(t *testing.T) {
	t.Cleanup(func() { apply(defaultScheme) })
	schemes := map[string]scheme{"bwe": defaultScheme}
	for _, b := range theme.Builtins {
		schemes[b.Name] = themeScheme(b.Colors)
	}
	for name, s := range schemes {
		apply(s)
		for _, bg := range []theme.RGB{s.fgMuted, s.green, s.amber, s.red} {
			if ratio := theme.Contrast(readableOn(bg), bg); ratio < 4.5 {
				t.Errorf("%s: label text has contrast %.2f on %v", name, ratio, bg)
			}
		}
	}
}

func TestThemeSchemeTakesTheThemeColorsAndKeepsTheRest(t *testing.T) {
	accent, bg := theme.RGB{0x82, 0xfb, 0x9c}, theme.RGB{0x0b, 0x0c, 0x16}
	s := themeScheme(theme.Colors{"accent": accent, "background": bg})

	if s.amber != accent || s.bgApp != bg {
		t.Fatalf("accent %v background %v", s.amber, s.bgApp)
	}
	if s.blue != defaultScheme.blue {
		t.Fatalf("a color the theme lacks must keep bwe's own: %v", s.blue)
	}
	if s.bgAdded != theme.Blend(s.green, bg, 0.15) {
		t.Fatalf("added lines background %v", s.bgAdded)
	}
}
