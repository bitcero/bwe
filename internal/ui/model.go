package ui

import (
	"strconv"
	"time"

	"github.com/bitcero/bwe/internal/config"
	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/editor"
	"github.com/bitcero/bwe/internal/gh"
	"github.com/bitcero/bwe/internal/git"
	"github.com/bitcero/bwe/internal/i18n"
	"github.com/bitcero/bwe/internal/lru"
	"github.com/bitcero/bwe/internal/syntax"
	"github.com/bitcero/bwe/internal/theme"

	tea "charm.land/bubbletea/v2"
)

type panel int

const (
	panelRepos panel = iota
	panelFiles
	panelCommits
	panelDiff
)

const (
	tickEvery    = 2 * time.Second
	refreshAll   = 30 * time.Second
	settleDelay  = 50 * time.Millisecond
	noticeFor    = 5 * time.Second
	cacheEntries = 128
)

type Model struct {
	t             *i18n.Text
	cfg           config.Config
	themePath     string
	themeMod      time.Time
	themeName     string
	root          string
	width, height int
	termFocused   bool
	focus         panel

	repos       []git.Repo
	summaries   map[string]git.Summary
	failures    map[string]error
	refreshedAt time.Time
	loadingAll  bool

	tree tree
	sel  string

	detail detail
	diff   diffView
	search search

	editors []editor.Editor
	// fileEditor and folderEditor are the remembered editors for each kind.
	fileEditor   string
	folderEditor string
	gh           string
	picker       *picker
	palette      *palette
	notice       notice

	gens    gens
	pending pending

	commitFiles *lru.Cache[commitKey, []git.FileStat]
	commitDiffs *lru.Cache[diffTarget, diffData]
}

type commitKey struct {
	repo string
	hash string
}

type gens struct {
	repo, file, commit, detail, diff int
}

type pending struct {
	detail, diff int
	fetch        string
	commits      bool
}

type notice struct {
	text  string
	err   bool
	until time.Time
}

// panels lists the panels in screen order: the commit view puts the commits
// above the files, and the keys and titles follow that order.
func (m *Model) panels() [4]panel {
	if m.detail.inCommit() {
		return [4]panel{panelRepos, panelCommits, panelFiles, panelDiff}
	}
	return [4]panel{panelRepos, panelFiles, panelCommits, panelDiff}
}

func (m *Model) position(p panel) int {
	for i, q := range m.panels() {
		if q == p {
			return i
		}
	}
	return 0
}

func (m *Model) focusAt(i int) {
	m.focus = m.panels()[i]
}

// numberKey is the number key that goes to a panel, which is also the number
// in its title.
func (m *Model) numberKey(p panel) string {
	return strconv.Itoa(m.position(p) + 1)
}

type pickerKind int

const (
	pickEditor pickerKind = iota
	pickLanguage
	pickTheme
)

type picker struct {
	kind    pickerKind
	cursor  int
	target  target
	editors []editor.Editor
}

type target struct {
	dir  string
	file string
	line int
}

type detail struct {
	path    string
	summary git.Summary
	loaded  bool
	err     error

	history    git.History
	historyKey string

	staged   map[string]git.FileStat
	unstaged map[string]git.FileStat
	files    []fileItem
	fileList list

	commits        list
	commit         *git.Commit
	commitFiles    []fileItem
	commitFileList list
	commitErr      error
}

type list struct {
	cursor int
	offset int
	free   bool
}

type diffData struct {
	raw   []byte
	lang  string
	file  diff.File
	spans [][]syntax.Span
}

type diffView struct {
	target diffTarget
	data   diffData
	loaded bool
	err    error
	offset int
	wrap   wrapped
}

func New(root string, t *i18n.Text, cfg config.Config, cfgErr error) Model {
	m := Model{
		t:           t,
		cfg:         cfg,
		root:        root,
		termFocused: true,
		summaries:   map[string]git.Summary{},
		failures:    map[string]error{},
		editors:     editor.Installed(),
		gh:          gh.Find(),
		commitFiles: lru.New[commitKey, []git.FileStat](cacheEntries),
		commitDiffs: lru.New[diffTarget, diffData](cacheEntries),
	}
	m.themePath = theme.OmarchyPath()
	m.useTheme(cfg.ThemeName())
	m.tree.byName, m.tree.changed = cfg.SortByName, cfg.OnlyChanged
	m.fileEditor, m.folderEditor = cfg.Editor, cfg.FolderEditor
	if m.folderEditor == "" {
		// Before folders had their own choice, the one editor served both.
		for _, e := range m.editors {
			if e.Name == cfg.Editor && e.Folders {
				m.folderEditor = e.Name
			}
		}
	}
	if cfgErr != nil {
		m.say(cfgErr.Error(), true)
	}
	return m
}

type themeMsg struct {
	colors theme.Colors
	mod    time.Time
}

// readTheme reads the Omarchy palette when it changed since mod; outside
// Omarchy there is none and bwe keeps its own colors.
func readTheme(path string, mod time.Time) (themeMsg, bool) {
	newMod, changed, ok := theme.Changed(path, mod)
	if !ok || !changed {
		return themeMsg{}, false
	}
	colors, err := theme.Load(path)
	if err != nil {
		return themeMsg{}, false
	}
	return themeMsg{colors: colors, mod: newMod}, true
}

func checkTheme(path string, mod time.Time) tea.Cmd {
	return func() tea.Msg {
		if msg, ok := readTheme(path, mod); ok {
			return msg
		}
		return nil
	}
}

func (m *Model) onTheme(msg themeMsg) {
	if !m.followsOmarchy() {
		return
	}
	apply(themeScheme(msg.colors))
	m.themeMod = msg.mod
}

const (
	omarchyTheme = "Omarchy"
	ownTheme     = "bwe"
)

func (m *Model) omarchyAvailable() bool {
	_, _, ok := theme.Changed(m.themePath, time.Time{})
	return ok
}

// followsOmarchy says whether bwe paints with the Omarchy theme: when chosen,
// or when nothing was chosen and bwe runs on Omarchy.
func (m *Model) followsOmarchy() bool {
	return m.themeName == omarchyTheme || (m.themeName == "" && m.omarchyAvailable())
}

// themeOptions lists the themes to choose from; Omarchy only when bwe runs on it.
func (m *Model) themeOptions() []string {
	var names []string
	if m.omarchyAvailable() {
		names = append(names, omarchyTheme)
	}
	names = append(names, ownTheme)
	for _, b := range theme.Builtins {
		names = append(names, b.Name)
	}
	return names
}

// useTheme paints with the named theme; "" lets bwe follow Omarchy when it can.
func (m *Model) useTheme(name string) {
	m.themeName = name
	m.themeMod = time.Time{}
	apply(defaultScheme)
	if b, ok := theme.FindBuiltin(name); ok {
		apply(themeScheme(b.Colors))
		return
	}
	if !m.followsOmarchy() {
		return
	}
	if msg, ok := readTheme(m.themePath, m.themeMod); ok {
		m.onTheme(msg)
	}
}

// remember saves the choices right away, one change after the other, so a
// later change can never be overwritten by an earlier one.
func (m *Model) remember(change func(*config.Config)) {
	change(&m.cfg)
	if err := m.cfg.Save(); err != nil {
		m.say(err.Error(), true)
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(discover(m.root), tick())
}

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

type settleKind int

const (
	settleRepo settleKind = iota
	settleFile
	settleCommit
)

type settleMsg struct {
	kind settleKind
	gen  int
}

func settle(kind settleKind, gen int) tea.Cmd {
	return tea.Tick(settleDelay, func(time.Time) tea.Msg { return settleMsg{kind: kind, gen: gen} })
}

func (m *Model) say(text string, err bool) {
	m.notice = notice{text: text, err: err, until: time.Now().Add(noticeFor)}
}
