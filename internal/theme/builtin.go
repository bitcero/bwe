package theme

// Builtin is a theme that ships with bwe, described with the color names of an
// Omarchy colors.toml so both go through the same mapping.
type Builtin struct {
	Name   string
	Colors Colors
}

// Builtins lists bwe's themes. Cenote and Caliza are bwe's own; the rest
// follow the published palettes of their projects.
var Builtins = []Builtin{
	{"Cenote", colors(map[string]string{
		"background": "#0E1A1F", "lighter_background": "#15262C", "selection": "#1E3A42", "muted": "#24414A",
		"foreground": "#E6DFD0", "bright_foreground": "#F5EFE2", "dark_foreground": "#8AA3A8",
		"accent": "#3FC1C0", "green": "#7BC47F", "red": "#F07A6A", "yellow": "#E3B265",
		"orange": "#E89A5B", "magenta": "#B9A2E8", "blue": "#7FB8E6", "cyan": "#6FD3D0",
	})},
	{"Caliza", colors(map[string]string{
		"background": "#F3EEE3", "lighter_background": "#EAE3D4", "selection": "#DCD3C0", "muted": "#CFC5B0",
		"foreground": "#1F3A40", "bright_foreground": "#0F2328", "dark_foreground": "#5A6C70",
		"accent": "#0B706E", "green": "#3A7330", "red": "#B23B2A", "yellow": "#7D6000",
		"orange": "#9C4E16", "magenta": "#7445A3", "blue": "#2A65A0", "cyan": "#0B6F79",
	})},
	{"Dracula", colors(map[string]string{
		"background": "#282A36", "lighter_background": "#343746", "selection": "#44475A", "muted": "#44475A",
		"foreground": "#F8F8F2", "bright_foreground": "#FFFFFF", "dark_foreground": "#6272A4",
		"accent": "#BD93F9", "green": "#50FA7B", "red": "#FF5555", "yellow": "#F1FA8C",
		"orange": "#FFB86C", "magenta": "#FF79C6", "blue": "#8BE9FD", "cyan": "#8BE9FD",
	})},
	{"One Dark", colors(map[string]string{
		"background": "#282C34", "lighter_background": "#2C313A", "selection": "#3E4451", "muted": "#4B5263",
		"foreground": "#ABB2BF", "bright_foreground": "#D7DAE0", "dark_foreground": "#5C6370",
		"accent": "#61AFEF", "green": "#98C379", "red": "#E06C75", "yellow": "#E5C07B",
		"orange": "#D19A66", "magenta": "#C678DD", "blue": "#61AFEF", "cyan": "#56B6C2",
	})},
	{"One Light", colors(map[string]string{
		"background": "#FAFAFA", "lighter_background": "#F0F0F1", "selection": "#E5E5E6", "muted": "#D4D4D6",
		"foreground": "#383A42", "bright_foreground": "#202227", "dark_foreground": "#A0A1A7",
		"accent": "#4078F2", "green": "#50A14F", "red": "#E45649", "yellow": "#C18401",
		"orange": "#986801", "magenta": "#A626A4", "blue": "#4078F2", "cyan": "#0184BC",
	})},
	{"Solarized Dark", colors(map[string]string{
		"background": "#002B36", "lighter_background": "#073642", "selection": "#073642", "muted": "#0E4B59",
		"foreground": "#839496", "bright_foreground": "#93A1A1", "dark_foreground": "#586E75",
		"accent": "#268BD2", "green": "#859900", "red": "#DC322F", "yellow": "#B58900",
		"orange": "#CB4B16", "magenta": "#D33682", "blue": "#268BD2", "cyan": "#2AA198",
	})},
	{"Solarized Light", colors(map[string]string{
		"background": "#FDF6E3", "lighter_background": "#EEE8D5", "selection": "#EEE8D5", "muted": "#DCD4BE",
		"foreground": "#657B83", "bright_foreground": "#073642", "dark_foreground": "#93A1A1",
		"accent": "#268BD2", "green": "#859900", "red": "#DC322F", "yellow": "#B58900",
		"orange": "#CB4B16", "magenta": "#D33682", "blue": "#268BD2", "cyan": "#2AA198",
	})},
	{"Ayu Light", colors(map[string]string{
		"background": "#FCFCFC", "lighter_background": "#F3F4F5", "selection": "#E1E9F3", "muted": "#DCDEE1",
		"foreground": "#5C6166", "bright_foreground": "#2E3338", "dark_foreground": "#8A9199",
		"accent": "#FF9940", "green": "#86B300", "red": "#F07171", "yellow": "#F2AE49",
		"orange": "#FA8D3E", "magenta": "#A37ACC", "blue": "#399EE6", "cyan": "#4CBF99",
	})},
}

// FindBuiltin returns the builtin theme with that name.
func FindBuiltin(name string) (Builtin, bool) {
	for _, b := range Builtins {
		if b.Name == name {
			return b, true
		}
	}
	return Builtin{}, false
}

func colors(hex map[string]string) Colors {
	c := make(Colors, len(hex))
	for key, value := range hex {
		rgb, ok := parseHex(value)
		if !ok {
			panic("theme: invalid color " + value)
		}
		c[key] = rgb
	}
	return c
}
