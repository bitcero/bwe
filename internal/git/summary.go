package git

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Summary struct {
	Status  Status
	Compare Ref
	Ahead   int
	Behind  int
	// Activity is the latest of the last commit and the last edit to a changed file.
	Activity time.Time
	headTime time.Time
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
		sum.Activity = lastEdit(dir, st.Changes)
		return sum, nil
	}
	if prev.Status.Head == st.Head && !prev.headTime.IsZero() {
		sum.headTime = prev.headTime
	} else if sum.headTime, err = headTime(ctx, dir); err != nil {
		return sum, err
	}
	sum.Activity = sum.headTime
	if edit := lastEdit(dir, st.Changes); edit.After(sum.Activity) {
		sum.Activity = edit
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

func headTime(ctx context.Context, dir string) (time.Time, error) {
	out, err := run(ctx, dir, "log", "-1", "--format=%ct", "HEAD", "--")
	if err != nil {
		return time.Time{}, err
	}
	unix, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(unix, 0), nil
}

func lastEdit(dir string, changes []Change) time.Time {
	var latest time.Time
	for _, c := range changes {
		info, err := os.Lstat(filepath.Join(dir, c.Path))
		if err == nil && info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	return latest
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
