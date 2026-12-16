package ui

import (
	"bytes"
	"context"
	"runtime"
	"sync"
	"time"

	"github.com/bitcero/bwe/internal/diff"
	"github.com/bitcero/bwe/internal/gh"
	"github.com/bitcero/bwe/internal/git"
	"github.com/bitcero/bwe/internal/syntax"

	tea "charm.land/bubbletea/v2"
)

const (
	readTimeout  = 30 * time.Second
	fetchTimeout = 2 * time.Minute
)

type reposMsg struct {
	repos []git.Repo
}

func discover(root string) tea.Cmd {
	return func() tea.Msg {
		return reposMsg{repos: git.Discover(root)}
	}
}

type summaryJob struct {
	path string
	prev git.Summary
}

type summaryResult struct {
	summary git.Summary
	err     error
}

type summariesMsg struct {
	results map[string]summaryResult
	at      time.Time
}

func loadSummaries(jobs []summaryJob) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		results := make(map[string]summaryResult, len(jobs))
		var mu sync.Mutex
		var wg sync.WaitGroup
		slots := make(chan struct{}, runtime.NumCPU())
		for _, job := range jobs {
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				sum, err := git.LoadSummary(ctx, job.path, job.prev)
				mu.Lock()
				results[job.path] = summaryResult{summary: sum, err: err}
				mu.Unlock()
			})
		}
		wg.Wait()
		return summariesMsg{results: results, at: time.Now()}
	}
}

type detailMsg struct {
	gen        int
	path       string
	summary    git.Summary
	history    *git.History
	historyKey string
	staged     map[string]git.FileStat
	unstaged   map[string]git.FileStat
	err        error
}

type detailBase struct {
	summary    git.Summary
	historyKey string
	staged     map[string]git.FileStat
	known      bool
}

func loadDetail(gen int, path string, base detailBase) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		msg := detailMsg{gen: gen, path: path, historyKey: base.historyKey, staged: base.staged}
		sum, err := git.LoadSummary(ctx, path, base.summary)
		if err != nil {
			msg.err = err
			return msg
		}
		msg.summary = sum
		if key := git.HistoryKey(sum); key != base.historyKey {
			h, err := git.LoadHistory(ctx, path, sum)
			if err != nil {
				msg.err = err
				return msg
			}
			msg.history, msg.historyKey = &h, key
		}
		if !base.known || !sum.Status.SameAs(base.summary.Status) {
			if msg.staged, err = git.Numstat(ctx, path, true); err != nil {
				msg.err = err
				return msg
			}
		}
		msg.unstaged, msg.err = git.Numstat(ctx, path, false)
		return msg
	}
}

type moreCommitsMsg struct {
	path    string
	key     string
	history git.History
	err     error
}

func loadMoreCommits(path, key string, h git.History) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		more, err := h.More(ctx, path)
		return moreCommitsMsg{path: path, key: key, history: more, err: err}
	}
}

type commitFilesMsg struct {
	path  string
	hash  string
	files []git.FileStat
	err   error
}

func loadCommitFiles(path, hash string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		files, err := git.CommitFiles(ctx, path, hash)
		return commitFilesMsg{path: path, hash: hash, files: files, err: err}
	}
}

type diffTarget struct {
	repo  string
	group group
	file  string
	orig  string
	hash  string
}

type diffMsg struct {
	gen       int
	target    diffTarget
	data      diffData
	unchanged bool
	err       error
}

func loadDiff(gen int, t diffTarget, prev []byte) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		msg := diffMsg{gen: gen, target: t}
		paths := []string{t.file}
		if t.orig != "" {
			paths = []string{t.orig, t.file}
		}
		var raw []byte
		var err error
		switch t.group {
		case groupCommit:
			raw, err = git.CommitDiff(ctx, t.repo, t.hash, paths...)
		case groupUntracked:
			raw, err = git.UntrackedDiff(ctx, t.repo, t.file)
		case groupStaged:
			raw, err = git.WorktreeDiff(ctx, t.repo, true, paths...)
		default:
			raw, err = git.WorktreeDiff(ctx, t.repo, false, paths...)
		}
		if err != nil {
			msg.err = err
			return msg
		}
		if prev != nil && bytes.Equal(raw, prev) {
			msg.unchanged = true
			return msg
		}
		f := diff.Parse(raw)
		lang, spans := syntax.Highlight(t.file, &f)
		msg.data = diffData{raw: raw, lang: lang, file: f, spans: spans}
		return msg
	}
}

type pullRequestMsg struct {
	err error
}

func openPullRequest(bin, path string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		defer cancel()
		return pullRequestMsg{err: gh.OpenPR(ctx, bin, path)}
	}
}

type fetchMsg struct {
	path string
	err  error
}

func fetch(path string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		return fetchMsg{path: path, err: git.Fetch(ctx, path)}
	}
}
