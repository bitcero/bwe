package ui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/bitcero/bwe/internal/git"
)

func describeRows(d *detail) []string {
	var out []string
	for _, r := range fileRows(d) {
		switch {
		case r.header() && r.folder != "":
			out = append(out, r.folder)
		case r.header():
			out = append(out, fmt.Sprintf("[group %d]", r.label))
		case r.folder == "":
			out = append(out, d.items()[r.item].path)
		case r.last:
			out = append(out, "└─ "+d.items()[r.item].path)
		default:
			out = append(out, "├─ "+d.items()[r.item].path)
		}
	}
	return out
}

func TestFileRowsGroupFilesByFolder(t *testing.T) {
	st := git.Status{Changes: []git.Change{
		{Path: "a/b/file3", Unstaged: 'M'},
		{Path: "a/file1", Unstaged: 'M'},
		{Path: "a/file2", Unstaged: 'M'},
		{Path: "go.mod", Unstaged: 'M'},
		{Path: "a/new.txt", State: git.Untracked},
	}}
	d := &detail{files: localItems(st, nil, nil)}

	want := []string{
		fmt.Sprintf("[group %d]", groupUnstaged),
		"go.mod",
		"a/",
		"├─ a/file1",
		"└─ a/file2",
		"a/b/",
		"└─ a/b/file3",
		fmt.Sprintf("[group %d]", groupUntracked),
		"a/",
		"└─ a/new.txt",
	}
	if got := describeRows(d); !slices.Equal(got, want) {
		t.Fatalf("rows\n got %q\nwant %q", got, want)
	}
}

func TestCommitFilesGroupByFolderWithoutGroupTitles(t *testing.T) {
	d := &detail{commit: &git.Commit{}, commitFiles: commitItems([]git.FileStat{
		{Path: "src/b.go", Status: 'M'},
		{Path: "README.md", Status: 'M'},
		{Path: "src/a.go", Status: 'A'},
	})}

	want := []string{"README.md", "src/", "├─ src/a.go", "└─ src/b.go"}
	if got := describeRows(d); !slices.Equal(got, want) {
		t.Fatalf("rows\n got %q\nwant %q", got, want)
	}
}
