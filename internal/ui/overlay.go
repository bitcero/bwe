package ui

import "strings"

func (m *Model) helpBox() []string {
	t := m.t
	keys := []hint{
		{"/", t.HelpFilter},
		{"esc", t.HelpClear},
		{"j k  ↑ ↓", t.HelpMove},
		{"g G", t.HelpEdges},
		{"tab  shift+tab  → ←", t.HelpPanels},
		{"1-4", t.HelpGoTo},
		{"enter", t.HelpEnter},
		{"l", t.HelpToggle},
		{"] [", t.HelpHunks},
		{"ctrl+d ctrl+u", t.HelpHalfPage},
		{"/", t.HelpSearch},
		{"n N", t.HelpNextMatch},
		{"y", t.HelpCopy},
		{"e", t.HelpEditor},
		{"E", t.HelpPickAgain},
		{"L", t.HelpLanguage},
		{"f", t.HelpFetch},
		{"r", t.HelpRefresh},
		{"q", t.Quit},
	}
	keyW, w := 0, 0
	for _, h := range keys {
		keyW = max(keyW, width(h.key))
	}
	for _, h := range keys {
		w = max(w, keyW+3+width(h.label)+2)
	}
	body := make([]string, 0, len(keys))
	for _, h := range keys {
		ln := newLine(w, none)
		ln.segs(seg{plain, " "}, seg{style{fg: fgText, bold: true}, h.key}, seg{plain, strings.Repeat(" ", keyW-width(h.key)+2)}, seg{muted, h.label})
		body = append(body, ln.String())
	}
	return frame(t.HelpTitle, true, w+2, len(body)+2, body)
}

func (m *Model) pickerBox() []string {
	title, prompt := m.t.EditorTitle, m.t.OpenWith
	if m.picker.kind == pickLanguage {
		title, prompt = m.t.LanguageTitle, m.t.ChooseLanguage
	}
	w := 30
	body := []string{padded(w, []seg{{muted, prompt}}), blank(w)}
	for i, name := range m.pickerOptions() {
		bg := none
		st := plain
		if i == m.picker.cursor {
			bg, st = bgSelect, strong
		}
		ln := newLine(w, bg)
		ln.add(st, " "+name)
		body = append(body, ln.String())
	}
	return frame(title, true, w+2, len(body)+2, body)
}
