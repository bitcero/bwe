package git

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Repo struct {
	Path      string
	Name      string
	Worktrees []Worktree
}

type Worktree struct {
	Path string
	Name string
}

const maxDepth = 3

func Discover(root string) []Repo {
	var found []string
	walk(root, 0, &found)

	byCommon := map[string]*Repo{}
	var order []string
	for _, dir := range found {
		common, main := locate(dir)
		if _, ok := byCommon[common]; ok {
			continue
		}
		byCommon[common] = &Repo{Path: main, Name: displayPath(root, main)}
		order = append(order, common)
	}

	repos := make([]Repo, 0, len(order))
	for _, common := range order {
		repo := byCommon[common]
		repo.Worktrees = worktrees(common, filepath.Base(repo.Path))
		repos = append(repos, *repo)
	}
	slices.SortFunc(repos, func(a, b Repo) int { return strings.Compare(a.Name, b.Name) })
	return repos
}

func walk(dir string, depth int, found *[]string) {
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		*found = append(*found, dir)
		return
	}
	if depth == maxDepth {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name[0] == '.' || name == "node_modules" {
			continue
		}
		walk(filepath.Join(dir, name), depth+1, found)
	}
}

func locate(dir string) (common, main string) {
	dotgit := filepath.Join(dir, ".git")
	info, err := os.Stat(dotgit)
	if err != nil || info.IsDir() {
		return dotgit, dir
	}
	gitdir := readPointer(dotgit, "gitdir: ")
	if gitdir == "" {
		return dotgit, dir
	}
	link := readPointer(filepath.Join(gitdir, "commondir"), "")
	if link == "" {
		return gitdir, dir
	}
	common = resolve(gitdir, link)
	if filepath.Base(common) != ".git" {
		return gitdir, dir
	}
	return common, filepath.Dir(common)
}

func worktrees(common, mainName string) []Worktree {
	entries, err := os.ReadDir(filepath.Join(common, "worktrees"))
	if err != nil {
		return nil
	}
	var list []Worktree
	for _, e := range entries {
		admin := filepath.Join(common, "worktrees", e.Name())
		pointer := readPointer(filepath.Join(admin, "gitdir"), "")
		if pointer == "" {
			continue
		}
		path := filepath.Dir(resolve(admin, pointer))
		if _, err := os.Stat(path); err != nil {
			continue
		}
		list = append(list, Worktree{Path: path, Name: worktreeName(filepath.Base(path), mainName)})
	}
	slices.SortFunc(list, func(a, b Worktree) int { return strings.Compare(a.Name, b.Name) })
	return list
}

func worktreeName(base, mainName string) string {
	if short, ok := strings.CutPrefix(base, mainName+"-"); ok && short != "" {
		return short
	}
	return base
}

func readPointer(path, prefix string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	value, ok := bytes.CutPrefix(bytes.TrimSpace(data), []byte(prefix))
	if !ok {
		return ""
	}
	return string(value)
}

func resolve(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

func displayPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return HomeRelative(path)
}

func HomeRelative(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home); ok && (rest == "" || rest[0] == filepath.Separator) {
		return "~" + rest
	}
	return path
}
