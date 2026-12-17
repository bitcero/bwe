package git

import (
	"context"
	"strconv"
	"strings"
)

type FileStat struct {
	Path    string
	Orig    string
	Status  byte
	Added   int
	Removed int
	Binary  bool
}

// diffFlags keep diffs to git's own output: no colors, and no external diff or
// textconv programs, which a repo's configuration could point anywhere.
var diffFlags = []string{"--no-color", "--no-ext-diff", "--no-textconv"}

func Numstat(ctx context.Context, dir string, staged bool) (map[string]FileStat, error) {
	args := append([]string{"diff", "--numstat", "-z"}, diffFlags...)
	if staged {
		args = append(args, "--cached")
	}
	out, err := run(ctx, dir, args...)
	if err != nil {
		return nil, err
	}
	stats := map[string]FileStat{}
	tokens := strings.Split(string(out), "\x00")
	for i := 0; i < len(tokens); {
		var st FileStat
		var ok bool
		st, i, ok = readNumstat(tokens, i)
		if ok {
			stats[st.Path] = st
		}
	}
	return stats, nil
}

func CommitFiles(ctx context.Context, dir, hash string) ([]FileStat, error) {
	out, err := run(ctx, dir, "diff-tree", "-r", "-M", "--root", "--diff-merges=first-parent", "--no-commit-id", "--raw", "--numstat", "-z", hash)
	if err != nil {
		return nil, err
	}
	tokens := strings.Split(string(out), "\x00")
	var files []FileStat
	index := map[string]int{}
	for i := 0; i < len(tokens); {
		t := tokens[i]
		if t == "" {
			i++
			continue
		}
		if t[0] == ':' {
			fields := strings.Fields(t)
			if len(fields) < 5 || i+1 >= len(tokens) {
				break
			}
			st := FileStat{Status: fields[4][0], Path: tokens[i+1]}
			i += 2
			if st.Status == 'R' || st.Status == 'C' {
				if i >= len(tokens) {
					break
				}
				st.Orig, st.Path = st.Path, tokens[i]
				i++
			}
			index[st.Path] = len(files)
			files = append(files, st)
			continue
		}
		var st FileStat
		var ok bool
		st, i, ok = readNumstat(tokens, i)
		if j, found := index[st.Path]; ok && found {
			files[j].Added, files[j].Removed, files[j].Binary = st.Added, st.Removed, st.Binary
		}
	}
	return files, nil
}

func readNumstat(tokens []string, i int) (FileStat, int, bool) {
	parts := strings.SplitN(tokens[i], "\t", 3)
	if len(parts) != 3 {
		return FileStat{}, i + 1, false
	}
	st := FileStat{Path: parts[2]}
	i++
	if st.Path == "" {
		if i+1 >= len(tokens) {
			return FileStat{}, len(tokens), false
		}
		st.Orig, st.Path = tokens[i], tokens[i+1]
		i += 2
	}
	if parts[0] == "-" {
		st.Binary = true
		return st, i, true
	}
	st.Added, _ = strconv.Atoi(parts[0])
	st.Removed, _ = strconv.Atoi(parts[1])
	return st, i, true
}

func WorktreeDiff(ctx context.Context, dir string, staged bool, paths ...string) ([]byte, error) {
	args := append([]string{"diff"}, diffFlags...)
	if staged {
		args = append(args, "--cached")
	}
	return run(ctx, dir, append(append(args, "--"), paths...)...)
}

func UntrackedDiff(ctx context.Context, dir, path string) ([]byte, error) {
	args := append(append([]string{"diff", "--no-index"}, diffFlags...), "--", "/dev/null", path)
	out, code, err := runExit(ctx, dir, args...)
	if code == 1 {
		return out, nil
	}
	return out, err
}

func CommitDiff(ctx context.Context, dir, hash string, paths ...string) ([]byte, error) {
	args := append([]string{"diff-tree", "-p", "-r", "-M", "--root", "--diff-merges=first-parent", "--no-commit-id"}, diffFlags...)
	return run(ctx, dir, append(append(args, hash, "--"), paths...)...)
}
