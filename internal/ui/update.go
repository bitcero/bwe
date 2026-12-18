package ui

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bitcero/bwe/internal/editor"
	"github.com/bitcero/bwe/internal/git"

	tea "charm.land/bubbletea/v2"
)

type editorMsg struct {
	err error
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.fitScroll()
	return m, tea.Batch(cmd, m.moreCommitsIfNeeded())
}

// moreCommitsIfNeeded loads the next page of commits once the end of the list
// is on screen.
func (m *Model) moreCommitsIfNeeded() tea.Cmd {
	d := &m.detail
	if d.historyKey == "" || d.history.Complete() || m.pending.commits {
		return nil
	}
	l := m.layout()
	if !l.ok || d.commits.offset+l.commitsBody < commitLines(d) {
		return nil
	}
	m.pending.commits = true
	return loadMoreCommits(d.path, d.historyKey, d.history)
}

func (m *Model) onMoreCommits(msg moreCommitsMsg) {
	m.pending.commits = false
	d := &m.detail
	if msg.path != d.path || msg.key != d.historyKey {
		return
	}
	if msg.err != nil {
		m.say(msg.err.Error(), true)
		return
	}
	d.history = msg.history
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.FocusMsg:
		m.termFocused = true
		return m.refresh(false)
	case tea.BlurMsg:
		m.termFocused = false
	case tickMsg:
		if !m.notice.until.IsZero() && time.Now().After(m.notice.until) {
			m.notice = notice{}
		}
		if !m.termFocused {
			return tick()
		}
		cmds := []tea.Cmd{tick(), m.refresh(false)}
		if m.followsOmarchy() {
			cmds = append(cmds, checkTheme(m.themePath, m.themeMod))
		}
		return tea.Batch(cmds...)
	case themeMsg:
		m.onTheme(msg)
	case settleMsg:
		return m.onSettle(msg)
	case reposMsg:
		return m.onRepos(msg)
	case summariesMsg:
		return m.onSummaries(msg)
	case detailMsg:
		return m.onDetail(msg)
	case commitFilesMsg:
		return m.onCommitFiles(msg)
	case moreCommitsMsg:
		m.onMoreCommits(msg)
	case diffMsg:
		m.onDiff(msg)
	case fetchMsg:
		m.pending.fetch = ""
		if msg.err != nil {
			m.say(msg.err.Error(), true)
		} else {
			m.say(fmt.Sprintf(m.t.FetchDone, m.repoName(msg.path)), false)
		}
		return m.refresh(true)
	case pullRequestMsg:
		if msg.err != nil {
			m.say(msg.err.Error(), true)
		}
	case editorMsg:
		if msg.err != nil {
			m.say(msg.err.Error(), true)
			return nil
		}
		return tea.Batch(m.requestDetail(), m.requestDiff(true))
	case tea.KeyPressMsg:
		return m.onKey(msg)
	case tea.MouseClickMsg:
		return m.onClick(msg)
	case tea.MouseWheelMsg:
		m.onWheel(msg)
	}
	return nil
}

func (m *Model) refresh(full bool) tea.Cmd {
	cmds := []tea.Cmd{m.requestDetail(), m.requestDiff(true)}
	if !m.loadingAll && (full || time.Since(m.refreshedAt) >= refreshAll) {
		m.loadingAll = true
		cmds = append(cmds, discover(m.root))
	}
	return tea.Batch(cmds...)
}

func (m *Model) onRepos(msg reposMsg) tea.Cmd {
	m.repos = msg.repos
	m.rebuildTree()
	jobs := make([]summaryJob, 0, len(m.summaries))
	for _, path := range m.paths() {
		jobs = append(jobs, summaryJob{path: path, prev: m.summaries[path]})
	}
	return tea.Batch(loadSummaries(jobs), m.selectionChanged())
}

func (m *Model) onSummaries(msg summariesMsg) tea.Cmd {
	m.loadingAll = false
	m.refreshedAt = msg.at
	m.summaries = make(map[string]git.Summary, len(msg.results))
	m.failures = map[string]error{}
	for path, r := range msg.results {
		if r.err != nil {
			m.failures[path] = r.err
			continue
		}
		m.summaries[path] = r.summary
	}
	if m.detail.loaded {
		m.summaries[m.detail.path] = m.detail.summary
	}
	m.rebuildTree()
	return m.selectionChanged()
}

func (m *Model) selectionChanged() tea.Cmd {
	path := m.selectedPath()
	if path == m.sel {
		return nil
	}
	m.sel = path
	m.detail = detail{path: path}
	if s, ok := m.summaries[path]; ok {
		m.detail.summary = s
		m.detail.files = localItems(s.Status, nil, nil)
	}
	m.diff = diffView{}
	m.pending.detail, m.pending.diff, m.pending.commits = 0, 0, false
	m.gens.repo++
	if path == "" {
		return nil
	}
	return settle(settleRepo, m.gens.repo)
}

func (m *Model) onSettle(msg settleMsg) tea.Cmd {
	switch {
	case msg.kind == settleRepo && msg.gen == m.gens.repo:
		return tea.Batch(m.requestDetail(), m.requestDiff(false))
	case msg.kind == settleFile && msg.gen == m.gens.file:
		return m.requestDiff(false)
	case msg.kind == settleCommit && msg.gen == m.gens.commit:
		return m.loadCommit()
	}
	return nil
}

func (m *Model) requestDetail() tea.Cmd {
	if m.sel == "" || m.pending.detail != 0 {
		return nil
	}
	m.gens.detail++
	m.pending.detail = m.gens.detail
	d := &m.detail
	return loadDetail(m.gens.detail, m.sel, detailBase{summary: d.summary, historyKey: d.historyKey, staged: d.staged, known: d.loaded})
}

func (m *Model) onDetail(msg detailMsg) tea.Cmd {
	if msg.gen == m.pending.detail {
		m.pending.detail = 0
	}
	d := &m.detail
	if msg.path != d.path {
		return nil
	}
	d.err = msg.err
	if msg.err != nil {
		return nil
	}
	d.summary = msg.summary
	m.summaries[msg.path] = msg.summary
	delete(m.failures, msg.path)
	if msg.history != nil {
		d.history, d.historyKey = *msg.history, msg.historyKey
	}
	d.staged, d.unstaged, d.loaded = msg.staged, msg.unstaged, true
	d.setLocal(localItems(d.summary.Status, d.staged, d.unstaged))
	m.rebuildTree()
	if m.selectedPath() != m.sel {
		return m.selectionChanged()
	}
	return m.requestDiff(false)
}

func (m *Model) currentTarget() (diffTarget, bool) {
	d := &m.detail
	it, ok := d.selectedFile()
	if !ok {
		return diffTarget{}, false
	}
	t := diffTarget{repo: d.path, group: it.group, file: it.path, orig: it.orig}
	if d.inCommit() {
		t.hash = d.commit.Hash
	}
	return t, true
}

func (m *Model) requestDiff(refresh bool) tea.Cmd {
	t, ok := m.currentTarget()
	if !ok {
		m.diff = diffView{}
		return nil
	}
	if t == m.diff.target {
		if !refresh || t.hash != "" || m.pending.diff != 0 {
			return nil
		}
		m.gens.diff++
		m.pending.diff = m.gens.diff
		return loadDiff(m.gens.diff, t, m.diff.data.raw)
	}
	m.diff = diffView{target: t}
	if t.hash != "" {
		if data, ok := m.commitDiffs.Get(t); ok {
			m.diff.data, m.diff.loaded = data, true
			return nil
		}
	}
	m.gens.diff++
	m.pending.diff = m.gens.diff
	return loadDiff(m.gens.diff, t, nil)
}

func (m *Model) onDiff(msg diffMsg) {
	if msg.gen == m.pending.diff {
		m.pending.diff = 0
	}
	if msg.err == nil && !msg.unchanged && msg.target.hash != "" {
		m.commitDiffs.Put(msg.target, msg.data)
	}
	if msg.target != m.diff.target {
		return
	}
	m.diff.err = msg.err
	if msg.err != nil || msg.unchanged {
		return
	}
	m.diff.data, m.diff.loaded, m.diff.wrap = msg.data, true, wrapped{}
}

func (m *Model) loadCommit() tea.Cmd {
	d := &m.detail
	if d.commit == nil {
		return nil
	}
	if files, ok := m.commitFiles.Get(commitKey{repo: d.path, hash: d.commit.Hash}); ok {
		d.commitFiles, d.commitFileList, d.commitErr = commitItems(files), list{}, nil
		return m.requestDiff(false)
	}
	return loadCommitFiles(d.path, d.commit.Hash)
}

func (m *Model) onCommitFiles(msg commitFilesMsg) tea.Cmd {
	if msg.err == nil {
		m.commitFiles.Put(commitKey{repo: msg.path, hash: msg.hash}, msg.files)
	}
	d := &m.detail
	if msg.path != d.path || d.commit == nil || d.commit.Hash != msg.hash {
		return nil
	}
	d.commitFiles, d.commitFileList, d.commitErr = commitItems(msg.files), list{}, msg.err
	return m.requestDiff(false)
}

func (m *Model) chooseCommit(c git.Commit) tea.Cmd {
	d := &m.detail
	if d.commit != nil && d.commit.Hash == c.Hash {
		return nil
	}
	d.commit = &c
	d.commitFiles, d.commitFileList, d.commitErr = nil, list{}, nil
	m.diff = diffView{}
	m.gens.commit++
	return settle(settleCommit, m.gens.commit)
}

func (m *Model) leaveCommit() tea.Cmd {
	d := &m.detail
	d.commit, d.commitFiles, d.commitFileList, d.commitErr = nil, nil, list{}, nil
	m.gens.commit++
	return m.requestDiff(false)
}

// openEditor opens the target with the remembered editor for its kind, files
// or folders, and asks among the editors that can open it when there is none
// or when choose is set.
func (m *Model) openEditor(choose bool) tea.Cmd {
	t, ok := m.openTarget()
	if !ok {
		return nil
	}
	isFile := t.file != ""
	runs := isFile && runnable(t.file)
	var fit []editor.Editor
	for _, e := range m.editors {
		if e.Opens(isFile) && !(runs && e.Name == editor.DefaultApp) {
			fit = append(fit, e)
		}
	}
	switch len(fit) {
	case 0:
		m.say(m.t.NoEditors, true)
		return nil
	case 1:
		return launch(fit[0], t)
	}
	saved := m.folderEditor
	if isFile {
		saved = m.fileEditor
	}
	cursor := slices.IndexFunc(fit, func(e editor.Editor) bool { return e.Name == saved })
	if cursor >= 0 && !choose {
		return launch(fit[cursor], t)
	}
	m.picker = &picker{kind: pickEditor, cursor: max(cursor, 0), target: t, editors: fit}
	return nil
}

// runnable says whether a file could run when opened with its default
// application. Such files are only offered to editors, so a repo cannot run one
// through bwe. The system picks the application by the file's name and its
// content, so this follows links to the real file and looks at both: the
// execute permission, a .desktop name in any case, and content that starts as
// a launcher, a script or a compiled program. A file it cannot read counts as
// runnable.
func runnable(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return true
	}
	for _, p := range []string{path, real} {
		if strings.EqualFold(filepath.Ext(p), ".desktop") {
			return true
		}
	}
	f, err := os.Open(real)
	if err != nil {
		return true
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Mode()&0o111 != 0 {
		return true
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	return bytes.HasPrefix(head, []byte("#!")) || bytes.HasPrefix(head, []byte("\x7fELF")) ||
		bytes.Contains(head, []byte("[Desktop Entry]"))
}

func (m *Model) openTarget() (target, bool) {
	if m.sel == "" {
		return target{}, false
	}
	if m.focus != panelFiles && m.focus != panelDiff {
		return target{dir: m.sel}, true
	}
	it, ok := m.detail.selectedFile()
	if !ok {
		return target{dir: m.sel}, true
	}
	file := filepath.Join(m.sel, it.path)
	if _, err := os.Stat(file); err != nil {
		m.say(m.t.FileMissing, true)
		return target{}, false
	}
	t := target{dir: m.sel, file: file}
	if cur, ok := m.currentTarget(); ok && m.diff.loaded && cur == m.diff.target {
		t.line = m.diff.data.file.FirstChange()
	}
	return t, true
}

func launch(e editor.Editor, t target) tea.Cmd {
	if e.Terminal {
		return tea.ExecProcess(e.Command(t.dir, t.file, t.line), func(err error) tea.Msg { return editorMsg{err: err} })
	}
	return func() tea.Msg {
		return editorMsg{err: e.Start(t.dir, t.file, t.line)}
	}
}
