# bwe

bwe (**B**itcero **W**orktrees **E**xplorer) is a terminal UI to browse every
git repo and worktree in a folder: changes, commits and syntax-highlighted diffs
in one screen, without leaving the terminal.

bwe only reads. The one exception is `f`, which runs `git fetch` to update the
remote references.

## Requirements

- git
- Go 1.27 or newer, to build it

## Install

```
go install github.com/bitcero/bwe@latest
```

## Usage

```
bwe [folder]
```

Without a folder, bwe uses the folder where it runs. It finds repos up to three
levels deep, skipping hidden folders and `node_modules`, and lists each repo with
its worktrees under it, including worktrees that live outside the folder.

Repos and worktrees are sorted by their latest activity: the last commit or the
last edit to a changed file, whichever is newer. A repo counts the activity of
its worktrees. `s` switches to sorting by name.

The screen has four panels:

1. **Repos**: repos and worktrees, with their state.
2. **Files**: the local changes of the selected repo, or the files of a commit.
3. **Commits**: the history of the current branch, loaded in pages of 100 as you
   reach the end of the list.
4. **Diff**: the diff of the selected file.

`enter` on a commit shows it: the commits move to the top of the middle column
and the files of that commit appear under them. `esc` goes back to the local
changes.

In the repos panel, each repo shows:

| Mark | Meaning |
| --- | --- |
| `●` | changed files |
| `↑` | commits not pushed |
| `↓` | commits to pull |
| `✓` | no local changes |

`↑` and `↓` compare the branch with its upstream. When the branch has no
upstream, they compare it with `origin/<branch>`, and when the branch was never
pushed, with `origin/main`.

The selected repo and the open diff refresh every 2 seconds, and the rest every
30 seconds. Refreshing stops while the terminal is not focused.

## Keys

| Key | Action |
| --- | --- |
| `/` | filter repos and worktrees by name or branch; in the diff panel, search the diff |
| `n` `N` | next and previous match of the search |
| `esc` | clear the search, leave the commit or clear the filter |
| `c` | show only the repos with changes, or all of them |
| `s` | sort the repos by activity or by name |
| `j` `k` `↑` `↓` | move or scroll |
| `g` `G` | first and last |
| `tab` `shift+tab` `→` `←` | next and previous panel |
| `1`–`4` | go to a panel |
| `enter` | open: files, diff or the files of a commit |
| `]` `[` | next and previous hunk of the diff |
| `ctrl+d` `ctrl+u` | half a page of the diff |
| `e` | open the repo or the file in an editor |
| `E` | choose another editor |
| `L` | change the language |
| `T` | choose the theme |
| `y` | copy the branch, the file path or the commit hash, depending on the panel |
| `p` | open the pull request of the branch in the browser (needs [gh](https://cli.github.com)) |
| `f` | fetch the selected repo |
| `r` | refresh everything |
| `?` | command palette: find any of these commands by name or key and run it |
| `q` | quit |

The mouse also works: a click selects a panel, a repo, a file or a commit, and
the wheel scrolls the panel under the pointer. To select text in the terminal,
drag while holding `shift`.

## Editors

`e` opens the selected repo, or the selected file at its first changed line, with
one of these, when installed:

- **Neovim** and **Zed**: files and folders.
- **nano**: files only.
- **File manager**: the system's default file manager, through `xdg-open`. It
  opens a folder, and shows a file selected in its folder when the file manager
  offers the standard `org.freedesktop.FileManager1` service.
- **Default app**: the application the system assigns to the file's type, such
  as an image viewer for an image, through `xdg-open`. Files only, and never for
  a file that could run when opened: one with the execute permission, a
  `.desktop` launcher, or one whose content starts as a launcher, a script or a
  compiled program, also behind a link.

bwe offers only the ones that can open what is selected, asks the first time,
and remembers one choice for files and another for folders. `E` asks again.

## Language

The interface is in English or Spanish. bwe follows the system language
(`LC_ALL`, `LC_MESSAGES`, then `LANG`), and `L` changes it.

## Theme

On [Omarchy](https://omarchy.org), bwe takes its colors from the active theme
and follows it when the theme changes. Elsewhere it uses its own dark colors.

`T` chooses the theme:

- **Omarchy**: the active Omarchy theme, offered only on Omarchy.
- **bwe**: bwe's own dark colors.
- **Cenote** and **Caliza**: bwe's own themes, dark and light, deep water and
  limestone, with every text color readable on its background.
- **Dracula**, **One Dark**, **One Light**, **Solarized Dark**,
  **Solarized Light** and **Ayu Light**, from the published palettes of those
  projects.

## Preferences

bwe remembers between sessions the language, the editor, the theme, the order of
the repos and the view of repos with changes. They live in `~/.config/bwe/config.json` (or
under `$XDG_CONFIG_HOME`). A saved language wins over the system language.

## License

[MIT](LICENSE)
