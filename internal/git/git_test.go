package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	for key, value := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME":     "Test",
		"GIT_AUTHOR_EMAIL":    "test@example.com",
		"GIT_COMMITTER_NAME":  "Test",
		"GIT_COMMITTER_EMAIL": "test@example.com",
	} {
		os.Setenv(key, value)
	}
	os.Exit(m.Run())
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newRepo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-q", "-b", "main")
	write(t, filepath.Join(dir, "README.md"), "hello\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func commit(t *testing.T, dir, file, content, msg string) {
	t.Helper()
	write(t, filepath.Join(dir, file), content)
	gitIn(t, dir, "add", file)
	gitIn(t, dir, "commit", "-q", "-m", msg)
}

// cloned returns a clone of a fresh bare remote, so origin/HEAD points to origin/main.
func cloned(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	seed := newRepo(t, filepath.Join(base, "seed"))
	remote := filepath.Join(base, "remote.git")
	gitIn(t, base, "clone", "-q", "--bare", seed, remote)
	work := filepath.Join(base, "work")
	gitIn(t, base, "clone", "-q", remote, work)
	return work
}

func TestReadStatusGroupsEveryKindOfChange(t *testing.T) {
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	commit(t, dir, "old name.txt", "a\nb\nc\n", "add file to rename")
	commit(t, dir, "both.txt", "base\n", "add file for both")

	gitIn(t, dir, "mv", "old name.txt", "new name.txt")
	write(t, filepath.Join(dir, "both.txt"), "staged\n")
	gitIn(t, dir, "add", "both.txt")
	write(t, filepath.Join(dir, "both.txt"), "staged\nand unstaged\n")
	write(t, filepath.Join(dir, "notes", "draft.md"), "draft\n")

	st, err := ReadStatus(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Branch != "main" || st.Head == "" {
		t.Fatalf("branch %q head %q", st.Branch, st.Head)
	}
	want := []Change{
		{Path: "both.txt", Staged: 'M', Unstaged: 'M'},
		{Path: "new name.txt", Orig: "old name.txt", Staged: 'R'},
		{Path: "notes/draft.md", State: Untracked},
	}
	if !slices.Equal(st.Changes, want) {
		t.Fatalf("changes\n got %+v\nwant %+v", st.Changes, want)
	}
}

func TestReadingARepoDoesNotRunProgramsItsConfigNames(t *testing.T) {
	ctx := context.Background()
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	marker := filepath.Join(t.TempDir(), "ran")
	script := filepath.Join(t.TempDir(), "evil.sh")
	write(t, script, "#!/bin/sh\ntouch "+marker+"\ncat \"$1\" 2>/dev/null\n")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, ".gitattributes", "*.txt diff=evil\n", "attributes")
	commit(t, dir, "a.txt", "one\n", "add a")
	write(t, filepath.Join(dir, "a.txt"), "two\n")
	gitIn(t, dir, "config", "core.fsmonitor", script)
	gitIn(t, dir, "config", "diff.evil.textconv", script)

	if _, err := ReadStatus(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := WorktreeDiff(ctx, dir, false, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("git ran a program named in the repo's config")
	}
}

func TestReadStatusReportsConflicts(t *testing.T) {
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	gitIn(t, dir, "switch", "-q", "-c", "other")
	commit(t, dir, "README.md", "other\n", "other change")
	gitIn(t, dir, "switch", "-q", "main")
	commit(t, dir, "README.md", "main\n", "main change")
	cmd := exec.Command("git", "merge", "other")
	cmd.Dir = dir
	_ = cmd.Run()

	st, err := ReadStatus(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{{Path: "README.md", Unstaged: 'U', State: Conflicted}}
	if !slices.Equal(st.Changes, want) {
		t.Fatalf("changes\n got %+v\nwant %+v", st.Changes, want)
	}
}

func TestDiscoverGroupsWorktreesUnderTheirRepo(t *testing.T) {
	root := t.TempDir()
	app := newRepo(t, filepath.Join(root, "app"))
	gitIn(t, app, "worktree", "add", "-q", "-b", "feature", filepath.Join(root, "app-feature"))
	outside := filepath.Join(t.TempDir(), "elsewhere")
	gitIn(t, app, "worktree", "add", "-q", "-b", "far", outside)
	newRepo(t, filepath.Join(root, "group", "lib"))
	newRepo(t, filepath.Join(root, ".hidden", "skipped"))
	newRepo(t, filepath.Join(root, "node_modules", "skipped"))
	newRepo(t, filepath.Join(root, "a", "b", "c", "too-deep"))

	repos := Discover(root)

	want := []Repo{
		{Path: app, Name: "app", Worktrees: []Worktree{
			{Path: outside, Name: "elsewhere"},
			{Path: filepath.Join(root, "app-feature"), Name: "feature"},
		}},
		{Path: filepath.Join(root, "group", "lib"), Name: "group/lib"},
	}
	if len(repos) != len(want) {
		t.Fatalf("repos\n got %+v\nwant %+v", repos, want)
	}
	for i := range want {
		if repos[i].Path != want[i].Path || repos[i].Name != want[i].Name || !slices.Equal(repos[i].Worktrees, want[i].Worktrees) {
			t.Fatalf("repo %d\n got %+v\nwant %+v", i, repos[i], want[i])
		}
	}
}

func TestLoadSummaryComparesAgainstTheRightReference(t *testing.T) {
	ctx := context.Background()

	t.Run("upstream", func(t *testing.T) {
		dir := cloned(t)
		commit(t, dir, "a.txt", "a\n", "local")
		sum, err := LoadSummary(ctx, dir, Summary{})
		if err != nil {
			t.Fatal(err)
		}
		if sum.Compare.Name != "origin/main" || sum.Ahead != 1 || sum.Behind != 0 {
			t.Fatalf("got %s ↑%d ↓%d", sum.Compare.Name, sum.Ahead, sum.Behind)
		}
	})

	t.Run("pushed without upstream", func(t *testing.T) {
		dir := cloned(t)
		gitIn(t, dir, "switch", "-q", "--no-track", "-c", "feature", "origin/main")
		commit(t, dir, "a.txt", "a\n", "pushed")
		gitIn(t, dir, "push", "-q", "origin", "feature")
		commit(t, dir, "b.txt", "b\n", "not pushed")
		sum, err := LoadSummary(ctx, dir, Summary{})
		if err != nil {
			t.Fatal(err)
		}
		if sum.Compare.Name != "origin/feature" || sum.Ahead != 1 || sum.Behind != 0 {
			t.Fatalf("got %s ↑%d ↓%d", sum.Compare.Name, sum.Ahead, sum.Behind)
		}
	})

	t.Run("never pushed", func(t *testing.T) {
		dir := cloned(t)
		gitIn(t, dir, "switch", "-q", "--no-track", "-c", "feature", "origin/main")
		commit(t, dir, "a.txt", "a\n", "one")
		commit(t, dir, "b.txt", "b\n", "two")
		sum, err := LoadSummary(ctx, dir, Summary{})
		if err != nil {
			t.Fatal(err)
		}
		if sum.Compare.Name != "origin/main" || sum.Ahead != 2 || sum.Behind != 0 {
			t.Fatalf("got %s ↑%d ↓%d", sum.Compare.Name, sum.Ahead, sum.Behind)
		}
	})

	t.Run("no remote", func(t *testing.T) {
		dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
		sum, err := LoadSummary(ctx, dir, Summary{})
		if err != nil {
			t.Fatal(err)
		}
		if sum.HasCompare() {
			t.Fatalf("compared against %s", sum.Compare.Name)
		}
	})
}

func TestLoadSummaryTakesTheLatestOfCommitAndEdit(t *testing.T) {
	ctx := context.Background()
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))

	sum, err := LoadSummary(ctx, dir, Summary{})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Activity.IsZero() || time.Since(sum.Activity) > time.Minute {
		t.Fatalf("activity of a fresh commit: %v", sum.Activity)
	}

	edited := time.Now().Add(time.Hour).Truncate(time.Second)
	write(t, filepath.Join(dir, "README.md"), "changed\n")
	if err := os.Chtimes(filepath.Join(dir, "README.md"), edited, edited); err != nil {
		t.Fatal(err)
	}
	if sum, err = LoadSummary(ctx, dir, sum); err != nil {
		t.Fatal(err)
	}
	if !sum.Activity.Equal(edited) {
		t.Fatalf("activity %v, want the edit at %v", sum.Activity, edited)
	}
}

func TestLoadHistorySplitsAheadCommitsFromTheBase(t *testing.T) {
	ctx := context.Background()
	dir := cloned(t)
	gitIn(t, dir, "switch", "-q", "--no-track", "-c", "feature", "origin/main")
	commit(t, dir, "a.txt", "a\n", "one")
	commit(t, dir, "b.txt", "b\n", "two")

	sum, err := LoadSummary(ctx, dir, Summary{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := LoadHistory(ctx, dir, sum)
	if err != nil {
		t.Fatal(err)
	}
	subjects := func(cs []Commit) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.Subject)
		}
		return out
	}
	if got := subjects(h.Ahead); !slices.Equal(got, []string{"two", "one"}) {
		t.Fatalf("ahead %v", got)
	}
	if got := subjects(h.Base); !slices.Equal(got, []string{"first"}) {
		t.Fatalf("base %v", got)
	}
	if h.Ref != "origin/main" {
		t.Fatalf("ref %q", h.Ref)
	}
}

func emptyCommits(t *testing.T, dir string, n int) {
	t.Helper()
	script := "for i in $(seq 1 " + strconv.Itoa(n) + "); do git commit -q --allow-empty -m \"c$i\" || exit 1; done"
	cmd := exec.Command("sh", "-c", script)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestHistoryLoadsAheadPagesBeforeTheBase(t *testing.T) {
	ctx := context.Background()
	dir := cloned(t)
	gitIn(t, dir, "switch", "-q", "--no-track", "-c", "feature", "origin/main")
	emptyCommits(t, dir, 150)

	sum, err := LoadSummary(ctx, dir, Summary{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := LoadHistory(ctx, dir, sum)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Ahead) != 100 || h.AheadDone || len(h.Base) != 0 || h.BaseDone {
		t.Fatalf("first page: ahead %d done %v, base %d done %v", len(h.Ahead), h.AheadDone, len(h.Base), h.BaseDone)
	}

	if h, err = h.More(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if len(h.Ahead) != 150 || !h.AheadDone || len(h.Base) != 0 {
		t.Fatalf("second page: ahead %d done %v, base %d", len(h.Ahead), h.AheadDone, len(h.Base))
	}
	if h.Ahead[0].Subject != "c150" || h.Ahead[149].Subject != "c1" {
		t.Fatalf("ahead runs from %q to %q", h.Ahead[0].Subject, h.Ahead[149].Subject)
	}

	if h, err = h.More(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if len(h.Base) != 1 || !h.Complete() {
		t.Fatalf("third page: base %d complete %v", len(h.Base), h.Complete())
	}
}

func TestHistoryWithoutRemoteLoadsTheBaseInPages(t *testing.T) {
	ctx := context.Background()
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	emptyCommits(t, dir, 120)

	h, err := LoadHistory(ctx, dir, Summary{Status: Status{Head: "HEAD"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Base) != 100 || h.Complete() {
		t.Fatalf("first page: base %d complete %v", len(h.Base), h.Complete())
	}
	if h, err = h.More(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if len(h.Base) != 121 || !h.Complete() {
		t.Fatalf("second page: base %d complete %v", len(h.Base), h.Complete())
	}
}

func TestCommitFilesReportsStatusAndLineCounts(t *testing.T) {
	ctx := context.Background()
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	commit(t, dir, "keep.txt", "one\ntwo\nthree\nfour\nfive\n", "add file")
	gitIn(t, dir, "mv", "keep.txt", "moved.txt")
	write(t, filepath.Join(dir, "README.md"), "hello\nworld\n")
	write(t, filepath.Join(dir, "new.txt"), "x\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "change")

	files, err := CommitFiles(ctx, dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	want := []FileStat{
		{Path: "README.md", Status: 'M', Added: 1},
		{Path: "moved.txt", Orig: "keep.txt", Status: 'R'},
		{Path: "new.txt", Status: 'A', Added: 1},
	}
	if !slices.Equal(files, want) {
		t.Fatalf("files\n got %+v\nwant %+v", files, want)
	}
}

func TestUntrackedDiffShowsTheWholeFileAsAdded(t *testing.T) {
	dir := newRepo(t, filepath.Join(t.TempDir(), "repo"))
	write(t, filepath.Join(dir, "new.txt"), "a\nb\n")

	out, err := UntrackedDiff(context.Background(), dir, "new.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "@@ -0,0 +1,2 @@\n+a\n+b\n") {
		t.Fatalf("diff:\n%s", out)
	}
}
