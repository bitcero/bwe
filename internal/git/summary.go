package git

import (
	"context"
	"strconv"
	"strings"
)

type Summary struct {
	Status  Status
	Compare Ref
	Ahead   int
	Behind  int
}

type Ref struct {
	Name string
	Oid  string
}

func (s Summary) HasCompare() bool {
	return s.Compare.Oid != ""
}

func LoadSummary(ctx context.Context, dir string, prev Summary) (Summary, error) {
	st, err := ReadStatus(ctx, dir)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Status: st}
	if st.Head == "" {
		return sum, nil
	}
	cmp, upstream, err := compareRef(ctx, dir, st)
	if err != nil || cmp.Oid == "" {
		return sum, err
	}
	sum.Compare = cmp
	switch {
	case upstream && st.HasAB:
		sum.Ahead, sum.Behind = st.Ahead, st.Behind
	case prev.Status.Head == st.Head && prev.Compare == cmp:
		sum.Ahead, sum.Behind = prev.Ahead, prev.Behind
	default:
		sum.Ahead, sum.Behind, err = aheadBehind(ctx, dir, cmp.Oid)
	}
	return sum, err
}

func compareRef(ctx context.Context, dir string, st Status) (Ref, bool, error) {
	var upstream []string
	if st.Upstream != "" {
		upstream = []string{"refs/remotes/" + st.Upstream, "refs/heads/" + st.Upstream}
	}
	var branch []string
	if st.Branch != "" {
		branch = []string{"refs/remotes/origin/" + st.Branch}
	}
	fallback := []string{"refs/remotes/origin/HEAD", "refs/remotes/origin/main"}

	args := []string{"for-each-ref", "--format=%(refname)%00%(objectname)%00%(symref:short)"}
	args = append(append(append(args, upstream...), branch...), fallback...)
	out, err := run(ctx, dir, args...)
	if err != nil {
		return Ref{}, false, err
	}

	found := map[string]Ref{}
	for line := range strings.Lines(string(out)) {
		parts := strings.Split(strings.TrimSuffix(line, "\n"), "\x00")
		if len(parts) != 3 {
			continue
		}
		name := parts[2]
		if name == "" {
			name = shortRef(parts[0])
		}
		found[parts[0]] = Ref{Name: name, Oid: parts[1]}
	}
	for _, ref := range upstream {
		if r, ok := found[ref]; ok {
			return r, true, nil
		}
	}
	for _, ref := range append(branch, fallback...) {
		if r, ok := found[ref]; ok {
			return r, false, nil
		}
	}
	return Ref{}, false, nil
}

func shortRef(ref string) string {
	if s, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
		return s
	}
	return strings.TrimPrefix(ref, "refs/heads/")
}

func aheadBehind(ctx context.Context, dir, oid string) (int, int, error) {
	out, err := run(ctx, dir, "rev-list", "--left-right", "--count", "HEAD..."+oid)
	if err != nil {
		return 0, 0, err
	}
	left, right, _ := strings.Cut(strings.TrimSpace(string(out)), "\t")
	ahead, err := strconv.Atoi(left)
	if err != nil {
		return 0, 0, err
	}
	behind, err := strconv.Atoi(right)
	return ahead, behind, err
}
