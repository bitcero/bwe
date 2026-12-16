package git

import (
	"context"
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

type History struct {
	Ahead []Commit
	Base  []Commit
	Ref   string
}

const historyLimit = 100

func HistoryKey(s Summary) string {
	return s.Status.Head + ":" + s.Compare.Oid
}

func LoadHistory(ctx context.Context, dir string, s Summary) (History, error) {
	if s.Status.Head == "" {
		return History{}, nil
	}
	if !s.HasCompare() {
		base, err := commits(ctx, dir, "HEAD")
		return History{Base: base}, err
	}
	ahead, err := commits(ctx, dir, "HEAD", "^"+s.Compare.Oid)
	if err != nil {
		return History{}, err
	}
	out, code, err := runExit(ctx, dir, "merge-base", "--all", "HEAD", s.Compare.Oid)
	if err != nil && code != 1 {
		return History{}, err
	}
	bases := strings.Fields(string(out))
	if len(bases) == 0 {
		return History{Ahead: ahead, Ref: s.Compare.Name}, nil
	}
	base, err := commits(ctx, dir, bases...)
	return History{Ahead: ahead, Base: base, Ref: s.Compare.Name}, err
}

func commits(ctx context.Context, dir string, revs ...string) ([]Commit, error) {
	args := append([]string{"log", "-n", strconv.Itoa(historyLimit), "--format=%H%x1f%h%x1f%an%x1f%ct%x1f%s%x1e"}, revs...)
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
