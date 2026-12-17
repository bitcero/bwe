package editor

import (
	"slices"
	"testing"
)

func TestNanoOpensAFileAtItsLine(t *testing.T) {
	nano := Editor{Name: "nano", Terminal: true, Files: true, bin: "nano", atLine: plusLine}
	cmd := nano.Command("/repo", "/repo/main.go", 12)
	if !slices.Equal(cmd.Args, []string{"nano", "+12", "/repo/main.go"}) || cmd.Dir != "/repo" {
		t.Fatalf("args %v dir %q", cmd.Args, cmd.Dir)
	}
	if !nano.Opens(true) || nano.Opens(false) {
		t.Fatal("nano opens files and not folders")
	}
}

func TestTheDefaultAppOpensTheFileItself(t *testing.T) {
	app := Editor{Name: DefaultApp, Files: true, bin: "xdg-open"}
	cmd := app.Command("/repo", "/repo/logo.png", 3)
	if !slices.Equal(cmd.Args, []string{"xdg-open", "/repo/logo.png"}) || app.Opens(false) {
		t.Fatalf("args %v", cmd.Args)
	}
}

func TestTheFileManagerOpensAFolder(t *testing.T) {
	fm := Editor{Name: FileManager, Files: true, Folders: true, bin: "xdg-open", dirArg: true}
	cmd := fm.Command("/repo", "", 0)
	if !slices.Equal(cmd.Args, []string{"xdg-open", "/repo"}) {
		t.Fatalf("args %v", cmd.Args)
	}
}
