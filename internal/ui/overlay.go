package ui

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
