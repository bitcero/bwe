package git

import (
	"bytes"
	"context"
	"strconv"
	"strings"
)

type Change struct {
	Path     string
	Orig     string
	Staged   byte
	Unstaged byte
	State    State
}

type State uint8

const (
	Tracked State = iota
	Untracked
	Conflicted
)

type Status struct {
	Head     string
	Branch   string
	Upstream string
	HasAB    bool
	Ahead    int
	Behind   int
	Changes  []Change
	raw      []byte
}

func (s Status) SameAs(other Status) bool {
	return bytes.Equal(s.raw, other.raw)
}

func ReadStatus(ctx context.Context, dir string) (Status, error) {
	out, err := run(ctx, dir, "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}
	return parseStatus(out), nil
}

func parseStatus(out []byte) Status {
	st := Status{raw: out}
	fields := strings.Split(string(out), "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case '#':
			st.parseHeader(f)
		case '1':
			st.addTracked(f, 8, "")
		case '2':
			orig := ""
			if i+1 < len(fields) {
				i++
				orig = fields[i]
			}
			st.addTracked(f, 9, orig)
		case 'u':
			parts := strings.SplitN(f, " ", 11)
			if len(parts) == 11 {
				st.Changes = append(st.Changes, Change{Path: parts[10], State: Conflicted, Unstaged: 'U'})
			}
		case '?':
			st.Changes = append(st.Changes, Change{Path: f[2:], State: Untracked})
		}
	}
	return st
}

func (st *Status) addTracked(f string, pathField int, orig string) {
	parts := strings.SplitN(f, " ", pathField+1)
	if len(parts) != pathField+1 || len(parts[1]) != 2 {
		return
	}
	xy := parts[1]
	st.Changes = append(st.Changes, Change{Path: parts[pathField], Orig: orig, Staged: letter(xy[0]), Unstaged: letter(xy[1])})
}

func letter(c byte) byte {
	if c == '.' {
		return 0
	}
	return c
}

func (st *Status) parseHeader(line string) {
	key, value, _ := strings.Cut(strings.TrimPrefix(line, "# "), " ")
	switch key {
	case "branch.oid":
		if value != "(initial)" {
			st.Head = value
		}
	case "branch.head":
		if value != "(detached)" {
			st.Branch = value
		}
	case "branch.upstream":
		st.Upstream = value
	case "branch.ab":
		ahead, behind, ok := strings.Cut(value, " ")
		if !ok {
			return
		}
		a, errA := strconv.Atoi(strings.TrimPrefix(ahead, "+"))
		b, errB := strconv.Atoi(strings.TrimPrefix(behind, "-"))
		if errA == nil && errB == nil {
			st.HasAB, st.Ahead, st.Behind = true, a, b
		}
	}
}
