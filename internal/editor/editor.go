package editor

import (
	"os/exec"
	"strconv"
	"syscall"
)

type Editor struct {
	Name     string
	Terminal bool
	bin      string
	dirArg   bool
	atLine   func(file string, line int) []string
}

type spec struct {
	name     string
	bins     []string
	terminal bool
	dirArg   bool
	atLine   func(file string, line int) []string
}

var supported = []spec{
	{
		name:     "Neovim",
		bins:     []string{"nvim"},
		terminal: true,
		atLine: func(file string, line int) []string {
			return []string{"+" + strconv.Itoa(line), file}
		},
	},
	{
		name:   "Zed",
		bins:   []string{"zeditor", "zed"},
		dirArg: true,
		atLine: func(file string, line int) []string {
			return []string{file + ":" + strconv.Itoa(line)}
		},
	},
}

func Installed() []Editor {
	var found []Editor
	for _, s := range supported {
		for _, bin := range s.bins {
			if path, err := exec.LookPath(bin); err == nil {
				found = append(found, Editor{Name: s.name, Terminal: s.terminal, bin: path, dirArg: s.dirArg, atLine: s.atLine})
				break
			}
		}
	}
	return found
}

func (e Editor) Command(dir, file string, line int) *exec.Cmd {
	var args []string
	switch {
	case file == "" && e.dirArg:
		args = []string{dir}
	case file == "":
	case line > 0:
		args = e.atLine(file, line)
	default:
		args = []string{file}
	}
	cmd := exec.Command(e.bin, args...)
	cmd.Dir = dir
	if !e.Terminal {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	}
	return cmd
}
