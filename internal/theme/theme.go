package theme

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type RGB [3]uint8

// Colors is the palette of an Omarchy theme, by the names its colors.toml uses.
type Colors map[string]RGB

// OmarchyPath is where Omarchy keeps the palette of the active theme.
func OmarchyPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", "omarchy", "current", "theme", "colors.toml")
}

// Changed returns the modification time of the palette when it differs from
// since; ok is false when there is no palette.
func Changed(path string, since time.Time) (mod time.Time, changed, ok bool) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, false, false
	}
	return info.ModTime(), !info.ModTime().Equal(since), true
}

// Load reads the "#rrggbb" entries of a colors.toml and skips everything else.
func Load(path string) (Colors, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	colors := Colors{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), "=")
		if !ok {
			continue
		}
		if c, ok := parseHex(strings.Trim(strings.TrimSpace(value), `"`)); ok {
			colors[strings.TrimSpace(key)] = c
		}
	}
	return colors, scanner.Err()
}

func parseHex(s string) (RGB, bool) {
	if len(s) != 7 || s[0] != '#' {
		return RGB{}, false
	}
	n, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{uint8(n >> 16), uint8(n >> 8), uint8(n)}, true
}

// Contrast is the WCAG contrast ratio between two colors, from 1 to 21; text
// reads well from 4.5.
func Contrast(a, b RGB) float64 {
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

// Blend mixes a into b; amount 0 gives b and 1 gives a.
func Blend(a, b RGB, amount float64) RGB {
	var out RGB
	for i := range out {
		out[i] = uint8(float64(a[i])*amount + float64(b[i])*(1-amount) + 0.5)
	}
	return out
}
