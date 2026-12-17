package ui

import (
	"fmt"
	"unicode/utf8"

	"github.com/bitcero/bwe/internal/config"
	"github.com/bitcero/bwe/internal/editor"
	"github.com/bitcero/bwe/internal/i18n"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) onKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		return tea.Quit
	}
	switch {
	case m.picker != nil:
		return m.pickerKey(key)
	case m.palette != nil:
		return m.paletteKey(msg)
	case m.tree.editing:
		return m.filterKey(msg)
	case m.search.editing:
		return m.searchKey(msg)
	}
	return m.run(key)
}

// run performs what a key does outside of dialogs and text inputs; the command
// palette goes through here too.
func (m *Model) run(key string) tea.Cmd {
	switch key {
	case "q":
		return tea.Quit
	case "?":
		m.palette = &palette{}
	case "tab":
		m.focusAt((m.position(m.focus) + 1) % 4)
	case "shift+tab":
		m.focusAt((m.position(m.focus) + 3) % 4)
	case "right":
		m.focusAt(min(m.position(m.focus)+1, 3))
	case "left":
		m.focusAt(max(m.position(m.focus)-1, 0))
	case "1", "2", "3", "4":
		m.focusAt(int(key[0] - '1'))
	case "/":
		if m.focus == panelDiff {
			m.startSearch()
			return nil
		}
		m.focus = panelRepos
		m.tree.editing = true
	case "esc":
		if m.focus == panelDiff && m.search.query != "" {
			m.search = search{}
			return nil
		}
		if m.detail.inCommit() {
			return m.leaveCommit()
		}
		if m.tree.filter != "" {
			return m.setFilter("")
		}
	case "r":
		return m.refresh(true)
	case "f":
		return m.startFetch()
	case "e":
		return m.openEditor(false)
	case "E":
		return m.openEditor(true)
	case "L":
		m.openLanguages()
	case "T":
		m.openThemes()
	case "y":
		return m.copySelection()
	case "p":
		return m.pullRequest()
	case "c":
		m.tree.changed = !m.tree.changed
		m.tree.free = false
		m.rebuildTree()
		only := m.tree.changed
		m.remember(func(c *config.Config) { c.OnlyChanged = only })
		return m.selectionChanged()
	case "s":
		m.tree.byName = !m.tree.byName
		m.tree.free = false
		m.rebuildTree()
		byName := m.tree.byName
		m.remember(func(c *config.Config) { c.SortByName = byName })
	default:
		return m.panelKey(key)
	}
	return nil
}

func (m *Model) panelKey(key string) tea.Cmd {
	switch m.focus {
	case panelRepos:
		return m.reposKey(key)
	case panelFiles:
		return m.filesKey(key)
	case panelCommits:
		return m.commitsKey(key)
	default:
		m.diffKey(key)
		return nil
	}
}

func step(key string) (int, bool) {
	switch key {
	case "j", "down":
		return 1, true
	case "k", "up":
		return -1, true
	}
	return 0, false
}

func (m *Model) reposKey(key string) tea.Cmd {
	if d, ok := step(key); ok {
		m.moveTree(d)
		return m.selectionChanged()
	}
	switch key {
	case "g", "home":
		m.treeEdge(false)
	case "G", "end":
		m.treeEdge(true)
	case "enter":
		m.focus = panelFiles
		return nil
	default:
		return nil
	}
	return m.selectionChanged()
}

func (m *Model) filesKey(key string) tea.Cmd {
	l := m.detail.fileCursor()
	n := len(m.detail.items())
	if key == "enter" {
		m.focus = panelDiff
		return nil
	}
	if !moveList(l, n, key) {
		return nil
	}
	m.gens.file++
	return settle(settleFile, m.gens.file)
}

func (m *Model) commitsKey(key string) tea.Cmd {
	d := &m.detail
	if key == "enter" {
		if c, ok := d.commitAt(d.commits.cursor); ok {
			return m.chooseCommit(c)
		}
		return nil
	}
	if !moveList(&d.commits, d.commitCount(), key) || !d.inCommit() {
		return nil
	}
	if c, ok := d.commitAt(d.commits.cursor); ok {
		return m.chooseCommit(c)
	}
	return nil
}

func moveList(l *list, n int, key string) bool {
	if n == 0 {
		return false
	}
	prev := l.cursor
	if d, ok := step(key); ok {
		l.cursor += d
	} else {
		switch key {
		case "g", "home":
			l.cursor = 0
		case "G", "end":
			l.cursor = n - 1
		default:
			return false
		}
	}
	l.cursor = max(min(l.cursor, n-1), 0)
	l.free = false
	return l.cursor != prev
}

func (m *Model) diffKey(key string) {
	page := m.layout().diffBody
	v := &m.diff
	switch key {
	case "j", "down":
		v.offset++
	case "k", "up":
		v.offset--
	case "ctrl+d":
		v.offset += page / 2
	case "ctrl+u":
		v.offset -= page / 2
	case "pgdown", "space":
		v.offset += page
	case "pgup":
		v.offset -= page
	case "g", "home":
		v.offset = 0
	case "G", "end":
		v.offset = len(v.wrap.rows)
	case "n":
		m.nextHit(1)
	case "N":
		m.nextHit(-1)
	case "]":
		for _, h := range v.wrap.hunks {
			if h > v.offset {
				v.offset = h
				return
			}
		}
	case "[":
		for i := len(v.wrap.hunks) - 1; i >= 0; i-- {
			if h := v.wrap.hunks[i]; h < v.offset {
				v.offset = h
				return
			}
		}
	}
}

func (m *Model) filterKey(msg tea.KeyPressMsg) tea.Cmd {
	t := &m.tree
	switch key := msg.String(); key {
	case "esc":
		t.editing = false
		return m.setFilter("")
	case "enter":
		t.editing = false
	case "backspace":
		if t.filter != "" {
			_, size := utf8.DecodeLastRuneInString(t.filter)
			return m.setFilter(t.filter[:len(t.filter)-size])
		}
	case "ctrl+u":
		return m.setFilter("")
	case "up", "down":
		d, _ := step(key)
		m.moveTree(d)
		return m.selectionChanged()
	default:
		if text := msg.Text; text != "" && msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
			return m.setFilter(t.filter + text)
		}
	}
	return nil
}

func (m *Model) setFilter(filter string) tea.Cmd {
	m.tree.filter = filter
	m.tree.free = false
	m.rebuildTree()
	return m.selectionChanged()
}

func (m *Model) pickerKey(key string) tea.Cmd {
	p := m.picker
	switch key {
	case "esc", "q":
		m.picker = nil
	case "j", "down":
		p.cursor = min(p.cursor+1, len(m.pickerOptions())-1)
	case "k", "up":
		p.cursor = max(p.cursor-1, 0)
	case "enter":
		return m.pick(p.cursor)
	}
	return nil
}

func (m *Model) pickerOptions() []string {
	var names []string
	switch m.picker.kind {
	case pickLanguage:
		for _, t := range i18n.Languages {
			names = append(names, t.Name)
		}
		return names
	case pickTheme:
		return m.themeOptions()
	}
	for _, e := range m.picker.editors {
		names = append(names, m.editorLabel(e))
	}
	return names
}

func (m *Model) editorLabel(e editor.Editor) string {
	switch e.Name {
	case editor.FileManager:
		return m.t.FileManager
	case editor.DefaultApp:
		return m.t.DefaultApp
	}
	return e.Name
}

func (m *Model) pick(i int) tea.Cmd {
	p := m.picker
	m.picker = nil
	switch p.kind {
	case pickLanguage:
		m.t = i18n.Languages[i]
		code := m.t.Code
		m.remember(func(c *config.Config) { c.Language = code })
		return nil
	case pickTheme:
		name := m.themeOptions()[i]
		m.useTheme(name)
		m.remember(func(c *config.Config) { c.SetTheme(name) })
		return nil
	}
	e := p.editors[i]
	if p.target.file != "" {
		m.fileEditor = e.Name
		m.remember(func(c *config.Config) { c.Editor = e.Name })
	} else {
		m.folderEditor = e.Name
		m.remember(func(c *config.Config) { c.FolderEditor = e.Name })
	}
	return launch(e, p.target)
}

func (m *Model) openLanguages() {
	cursor := 0
	for i, t := range i18n.Languages {
		if t == m.t {
			cursor = i
		}
	}
	m.picker = &picker{kind: pickLanguage, cursor: cursor}
}

func (m *Model) openThemes() {
	cursor := 0
	for i, name := range m.themeOptions() {
		if name == m.themeName || (m.themeName == "" && name == omarchyTheme) {
			cursor = i
		}
	}
	m.picker = &picker{kind: pickTheme, cursor: cursor}
}

func (m *Model) copySelection() tea.Cmd {
	d := &m.detail
	var text string
	switch m.focus {
	case panelRepos:
		text = branchLabel(d.summary.Status.Branch, d.summary.Status.Head)
	case panelFiles, panelDiff:
		if it, ok := d.selectedFile(); ok {
			text = it.path
		}
	case panelCommits:
		if c, ok := d.commitAt(d.commits.cursor); ok {
			text = c.Hash
		}
	}
	if text == "" {
		return nil
	}
	m.say(fmt.Sprintf(m.t.Copied, text), false)
	return tea.SetClipboard(text)
}

func (m *Model) pullRequest() tea.Cmd {
	switch {
	case m.sel == "":
		return nil
	case m.gh == "":
		m.say(m.t.NeedGh, true)
		return nil
	}
	m.say(fmt.Sprintf(m.t.OpeningPR, m.repoName(m.sel)), false)
	return openPullRequest(m.gh, m.sel)
}

func (m *Model) startFetch() tea.Cmd {
	if m.sel == "" {
		return nil
	}
	if m.pending.fetch != "" {
		m.say(m.t.FetchBusy, true)
		return nil
	}
	m.pending.fetch = m.sel
	m.notice = notice{text: fmt.Sprintf(m.t.Fetching, m.repoName(m.sel))}
	return fetch(m.sel)
}
