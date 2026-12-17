package editor

import (
	"net/url"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

const (
	// FileManager names the system file manager: it opens a folder, or shows a
	// file selected in its folder.
	FileManager = "File manager"
	// DefaultApp names the application the system assigns to a file's type.
	DefaultApp = "Default app"
)

type Editor struct {
	Name     string
	Terminal bool
	Files    bool
	Folders  bool
	bin      string
	dirArg   bool
	atLine   func(file string, line int) []string
}

type spec struct {
	name     string
	bins     []string
	terminal bool
	files    bool
	folders  bool
	dirArg   bool
	atLine   func(file string, line int) []string
}

func plusLine(file string, line int) []string {
	return []string{"+" + strconv.Itoa(line), file}
}

var supported = []spec{
	{name: "Neovim", bins: []string{"nvim"}, terminal: true, files: true, folders: true, atLine: plusLine},
	{
		name: "Zed", bins: []string{"zeditor", "zed"}, files: true, folders: true, dirArg: true,
		atLine: func(file string, line int) []string {
			return []string{file + ":" + strconv.Itoa(line)}
		},
	},
	{name: "nano", bins: []string{"nano"}, terminal: true, files: true, atLine: plusLine},
	{name: FileManager, bins: []string{"xdg-open"}, files: true, folders: true, dirArg: true},
	{name: DefaultApp, bins: []string{"xdg-open"}, files: true},
}

func Installed() []Editor {
	var found []Editor
	for _, s := range supported {
		for _, bin := range s.bins {
			if path, err := exec.LookPath(bin); err == nil {
				found = append(found, Editor{
					Name: s.name, Terminal: s.terminal, Files: s.files, Folders: s.folders,
					bin: path, dirArg: s.dirArg, atLine: s.atLine,
				})
				break
			}
		}
	}
	return found
}

// Opens says whether the editor can open a file, or a folder when file is false.
func (e Editor) Opens(file bool) bool {
	if file {
		return e.Files
	}
	return e.Folders
}

// Command builds the command that opens a folder, or a file at a line, in the
// editor. A terminal editor takes over the terminal; Start runs the others.
func (e Editor) Command(dir, file string, line int) *exec.Cmd {
	var args []string
	switch {
	case file == "" && e.dirArg:
		args = []string{dir}
	case file == "":
	case line > 0 && e.atLine != nil:
		args = e.atLine(file, line)
	default:
		args = []string{file}
	}
	return command(dir, e.bin, args...)
}

// Start opens a folder, or a file at a line, in an editor with its own window.
// The file manager shows a file selected in its folder, through the standard
// FileManager1 service; when no file manager offers it, it opens the folder.
func (e Editor) Start(dir, file string, line int) error {
	if e.Name == FileManager && file != "" {
		if busctl, err := exec.LookPath("busctl"); err == nil {
			uri := (&url.URL{Scheme: "file", Path: file}).String()
			show := command(dir, busctl, "--user", "call", "org.freedesktop.FileManager1", "/org/freedesktop/FileManager1",
				"org.freedesktop.FileManager1", "ShowItems", "ass", "1", uri, "")
			if show.Run() == nil {
				return nil
			}
		}
		return run(command(dir, e.bin, filepath.Dir(file)))
	}
	return run(e.Command(dir, file, line))
}

func command(dir, bin string, args ...string) *exec.Cmd {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	return cmd
}

// run starts a windowed program in its own session, so it stays open after bwe
// quits, and reaps it when it ends.
func run(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
