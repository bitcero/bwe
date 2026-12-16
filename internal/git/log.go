package git

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Commit struct {
	Hash    string
	Short   string
	Author  string
	Time    time.Time
	Subject string
}

// History holds the commits above the compared reference (Ahead) and the ones
// it shares with it (Base), loaded one page at a time. Base starts loading only
// once Ahead is complete, so the line between both is always in its place.
type History struct {
	Ahead     []Commit
	Base      []Commit
	Ref       string
	AheadDone bool
	BaseDone  bool
	aheadRevs []string
	baseRevs  []string
}

const historyPage = 100

func HistoryKey(s Summary) string {
	return s.Status.Head + ":" + s.Compare.Oid
}

func (h History) Complete() bool {
	return h.AheadDone && h.BaseDone
}

func LoadHistory(ctx context.Context, dir string, s Summary) (History, error) {
	if s.Status.Head == "" {
		return History{AheadDone: true, BaseDone: true}, nil
	}
	if !s.HasCompare() {
		return History{AheadDone: true, baseRevs: []string{"HEAD"}}.More(ctx, dir)
	}
	out, code, err := runExit(ctx, dir, "merge-base", "--all", "HEAD", s.Compare.Oid)
	if err != nil && code != 1 {
		return History{}, err
	}
	bases := strings.Fields(string(out))
	h := History{
		Ref:       s.Compare.Name,
		aheadRevs: []string{"HEAD", "^" + s.Compare.Oid},
		baseRevs:  bases,
		BaseDone:  len(bases) == 0,
	}
	if h, err = h.More(ctx, dir); err != nil || !h.AheadDone {
		return h, err
	}
	return h.More(ctx, dir)
}

// More returns the history with the next page of commits appended.
func (h History) More(ctx context.Context, dir string) (History, error) {
	switch {
	case !h.AheadDone:
		page, err := commits(ctx, dir, len(h.Ahead), h.aheadRevs...)
		if err != nil {
			return h, err
		}
		h.Ahead, h.AheadDone = slices.Concat(h.Ahead, page), len(page) < historyPage
	case !h.BaseDone:
		page, err := commits(ctx, dir, len(h.Base), h.baseRevs...)
		if err != nil {
			return h, err
		}
		h.Base, h.BaseDone = slices.Concat(h.Base, page), len(page) < historyPage
	}
	return h, nil
}

func commits(ctx context.Context, dir string, skip int, revs ...string) ([]Commit, error) {
	args := append([]string{"log", "-n", strconv.Itoa(historyPage), "--skip", strconv.Itoa(skip), "--format=%H%x1f%h%x1f%an%x1f%ct%x1f%s%x1e"}, revs...)
	out, err := run(ctx, dir, append(args, "--")...)
	if err != nil {
		return nil, err
	}
	var list []Commit
	for record := range strings.SplitSeq(string(out), "\x1e") {
		parts := strings.Split(strings.TrimLeft(record, "\n"), "\x1f")
		if len(parts) != 5 {
			continue
		}
		unix, _ := strconv.ParseInt(parts[3], 10, 64)
		list = append(list, Commit{Hash: parts[0], Short: parts[1], Author: parts[2], Time: time.Unix(unix, 0), Subject: parts[4]})
	}
	return list, nil
}
