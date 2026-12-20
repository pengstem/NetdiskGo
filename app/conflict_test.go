package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
)

// TestUploadConflict asks before an upload takes a name the folder has:
// keeping both gives it a free name, replacing puts the old one in the
// recycle bin, skipping leaves it out.
func TestUploadConflict(t *testing.T) {
	a, tt, srv := signedIn(t)
	orig := string(srv.Data("/README.md"))
	local := filepath.Join(t.TempDir(), "README.md")
	os.WriteFile(local, []byte("新的说明"), 0o644)

	a.upload([]string{local}, "/")
	waitUntil(t, tt, "the question", func() bool { return a.dlg.open && a.dlg.kind == dlgConflict })
	tt.Advance(300 * time.Millisecond)
	save(t, tt, "dialog-conflict")
	if !tt.HasText("「我的文件」中已有「README.md」") {
		t.Fatalf("texts %q", tt.Texts())
	}
	mustClick(t, tt, "保留两者")
	waitUntil(t, tt, "the upload", func() bool { return string(srv.Data("/README (1).md")) == "新的说明" })
	if string(srv.Data("/README.md")) != orig {
		t.Fatal("keeping both changed the one there")
	}

	a.upload([]string{local}, "/")
	waitUntil(t, tt, "the question", func() bool { return a.dlg.open && a.dlg.kind == dlgConflict })
	mustClick(t, tt, "跳过")
	settle(tt)
	if srv.Exists("/README (2).md") || string(srv.Data("/README.md")) != orig {
		t.Fatal("skipping uploaded")
	}

	a.upload([]string{local}, "/")
	waitUntil(t, tt, "the question", func() bool { return a.dlg.open && a.dlg.kind == dlgConflict })
	mustClick(t, tt, "替换")
	waitUntil(t, tt, "the replacement", func() bool { return string(srv.Data("/README.md")) == "新的说明" })
	if srv.Exists("/README (2).md") {
		t.Error("replacing kept both")
	}
	if a.dlg.open {
		t.Error("the dialog stays open")
	}
}

// TestCopyIntoItsFolder copies a file beside itself under a free name,
// with no question.
func TestCopyIntoItsFolder(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.ask(dlgCopy, "/", []baidu.File{fileNamed(t, a, "/", "README.md")})
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, "复制到这里")
	waitUntil(t, tt, "the copy", func() bool { return srv.Exists("/README (1).md") })
	settle(tt)
	if a.dlg.open {
		t.Errorf("dialog open, %v: %q", a.dlg.kind, a.dlg.err)
	}
}

// TestMoveReplace moves a file onto one of its name, which goes to the
// recycle bin.
func TestMoveReplace(t *testing.T) {
	a, tt, srv := signedIn(t)
	srv.Add(fakepan.Node{Path: "/代码/README.md", Data: []byte("旧的")})
	a.ask(dlgMove, "/", []baidu.File{fileNamed(t, a, "/", "README.md")})
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, "打开 代码")
	tt.Advance(300 * time.Millisecond)
	mustClick(t, tt, "移动到这里")
	waitUntil(t, tt, "the question", func() bool { return a.dlg.kind == dlgConflict })
	mustClick(t, tt, "替换")
	waitUntil(t, tt, "the move", func() bool { return !srv.Exists("/README.md") })
	if string(srv.Data("/代码/README.md")) == "旧的" {
		t.Error("not replaced")
	}
}
