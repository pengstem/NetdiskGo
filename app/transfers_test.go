package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

func TestDownloadAndUploadPage(t *testing.T) {
	a, tt, srv := signedIn(t)
	dir := t.TempDir()
	a.settings.DownloadDir = dir
	requests := make(chan mygo.ShareOptions, 1)
	a.shareSheet = func(o mygo.ShareOptions) error { requests <- o; return os.ErrNotExist }
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "读我.txt")
	a.download(a.listings["/文档"].files)
	deadline := time.Now().Add(10 * time.Second)
	for {
		time.Sleep(20 * time.Millisecond)
		tt.Advance(50 * time.Millisecond)
		done := 0
		for _, task := range a.transfers.tasks {
			if task.State == transfer.Done {
				done++
			}
		}
		if done == 4 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("downloads %+v", a.transfers.tasks)
		}
	}
	if data, err := os.ReadFile(filepath.Join(dir, "读我.txt")); err != nil || len(data) == 0 {
		t.Fatalf("not downloaded: %v", err)
	}

	local := filepath.Join(dir, "新照片.png")
	os.WriteFile(local, []byte("png"), 0o644)
	a.upload([]string{local}, "/照片")
	a.router.Push("/transfers")
	waitFor(t, tt, "进行中 0")
	for srv.Data("/照片/新照片.png") == nil {
		if time.Now().After(deadline.Add(5 * time.Second)) {
			t.Fatal("upload never arrived")
		}
		time.Sleep(20 * time.Millisecond)
		tt.Advance(50 * time.Millisecond)
	}
	waitFor(t, tt, "已完成 5")
	mustClick(t, tt, "已完成 5")
	tt.Advance(time.Second)
	save(t, tt, "transfers")
	tt.Resize(780, 540)
	tt.Advance(time.Second)
	save(t, tt, "transfers-small")
	mustClick(t, tt, "系统分享本地文件")
	waitFor(t, tt, "无法分享，请确认下载的文件仍在原位置")
	opts := <-requests
	if len(opts.Files) != 1 || opts.Files[0] != filepath.Join(dir, opts.Title) || opts.Text != "" || opts.URL != "" {
		t.Fatalf("expected only a downloaded file: %+v", opts)
	}
}

// TestDropUploads drops a file from Finder on a folder's page, which
// uploads it there, its card staying where it was let go until its row
// comes from it.
func TestDropUploads(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.router.Push(filesRoute("/照片"))
	waitFor(t, tt, "IMG_2310.jpg")
	local := filepath.Join(t.TempDir(), "拖进来.png")
	os.WriteFile(local, []byte("png"), 0o644)
	tt.Advance(time.Second) // the page done sliding in
	if !tt.DropFiles(ui.Point{X: 700, Y: 400}, local) {
		t.Fatal("the page did not take the drop")
	}
	tt.Advance(16 * time.Millisecond)
	save(t, tt, "drop-card")
	arrived := false
	deadline := time.Now().Add(5 * time.Second)
	for srv.Data("/照片/拖进来.png") == nil || !arrived {
		fl := a.flights["/照片/拖进来.png"]
		arrived = arrived || fl != nil && !fl.at.IsZero()
		if time.Now().After(deadline) {
			t.Fatalf("upload never arrived (row came from its card: %v): %+v", arrived, a.transfers.tasks)
		}
		time.Sleep(20 * time.Millisecond)
		tt.Advance(50 * time.Millisecond)
	}
	settle(tt)
	if len(a.flights) != 0 {
		t.Errorf("the card stayed: %d", len(a.flights))
	}
}

func TestSpeedCard(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.transfers.setTasks([]transfer.Task{
		{ID: 1, Kind: transfer.Download, Name: "电影.mkv", State: transfer.Running, Size: 4 << 30, Done: 3 << 30, Speed: 12 << 20},
		{ID: 2, Kind: transfer.Upload, Name: "照片.zip", State: transfer.Running, Size: 600 << 20, Done: 120 << 20, Speed: 3 << 20},
		{ID: 3, Kind: transfer.Download, Name: "文档.pdf", State: transfer.Queued, Size: 8 << 20},
	})
	for i := range speedHistory {
		a.transfers.speeds = append(a.transfers.speeds, float64(8+i%17)*(1<<20))
	}
	a.router.Push("/transfers")
	waitFor(t, tt, "当前速度")
	tt.Advance(time.Second)
	for _, s := range []string{"电影.mkv", "1 个下载 · 1 个上传 · 1 个排队 · 15 MB/s"} {
		if !tt.HasText(s) {
			t.Fatalf("no %q in %q", s, tt.Texts())
		}
	}
	save(t, tt, "transfers-going")
}

func TestHiddenTransfersCatchUp(t *testing.T) {
	a, tt, _ := signedIn(t)
	x := &a.transfers
	first := transfer.Task{ID: 1, Name: "第一项.zip", State: transfer.Running, Size: 1024}
	x.setTasks([]transfer.Task{first})
	a.openTransfers(0)
	waitFor(t, tt, first.Name)
	mustClick(t, tt, "全选")
	waitFor(t, tt, "已选 1 项")
	tt.SetWindowHidden(true)
	first.State = transfer.Done
	second := transfer.Task{ID: 2, Name: "第二项.zip", State: transfer.Running, Size: 2048, Done: 1024, Speed: 512}
	x.setTasks([]transfer.Task{first, second})
	a.refresh()
	tt.Frame()
	if x.stats.done != 1 || x.stats.speed != 512 || tt.HasText(second.Name) {
		t.Fatal("hidden window must keep statistics live and defer row changes")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if !tt.HasText(second.Name) || !tt.HasText("50%") || tt.HasText(first.Name) || tt.HasText("已选 1 项") {
		t.Fatalf("stale rows or selection after restoring: %q", tt.Texts())
	}
}

func TestCancelSelectedTransfers(t *testing.T) {
	a, tt, _ := signedIn(t)
	dir := t.TempDir()
	m := a.xfer
	m.Hold()
	add := func(name string) int64 {
		return m.AddDownload(baidu.File{Name: name, Path: "/" + name}, dir, nil)
	}
	first := add("一.txt")
	second := add("二.txt")
	third := add("三.txt")
	a.openTransfers(0)
	waitFor(t, tt, "进行中 3")
	tt.Advance(time.Second)
	mustClick(t, tt, "一.txt")
	tt.HoldModifiers(ui.Cmd)
	mustClick(t, tt, "三.txt")
	tt.HoldModifiers(0)
	waitFor(t, tt, "已选 2 项")
	mustClick(t, tt, "取消所选")
	waitFor(t, tt, "取消所选的 2 项传输？")
	mustClick(t, tt, "返回")
	tt.Advance(time.Second)
	if len(m.Tasks()) != 3 || !tt.HasText("已选 2 项") {
		t.Fatal("dismissing confirmation changed the queue or selection")
	}
	mustClick(t, tt, "取消所选")
	mustClick(t, tt, "确认取消")
	waitFor(t, tt, "进行中 1")
	if tasks := m.Tasks(); len(tasks) != 1 || tasks[0].ID != second {
		t.Fatalf("wrong tasks after cancelling %d and %d: %+v", first, third, tasks)
	}

	m.Pause(second)
	finishing := add("完成.txt")
	waitFor(t, tt, "进行中 2")
	mustClick(t, tt, "全选")
	waitFor(t, tt, "已选 2 项")
	mustClick(t, tt, "取消所选")
	waitFor(t, tt, "取消所选的 2 项传输？")
	m.Unhold()
	waitFor(t, tt, "已完成 1")
	m.Hold()
	later := add("后来.txt")
	waitFor(t, tt, "进行中 2")
	mustClick(t, tt, "确认取消")
	waitFor(t, tt, "进行中 1")
	if tasks := m.Tasks(); len(tasks) != 2 || tasks[0].ID != later || tasks[1].ID != finishing || tasks[1].State != transfer.Done {
		t.Fatalf("changed a new or completed transfer: %+v", tasks)
	}
	mustClick(t, tt, "已完成 1")
	waitFor(t, tt, "清除已完成")
	if tt.HasText("取消所选") {
		t.Fatal("batch cancellation visible on completed tab")
	}
}

func TestTransferDragAndMenu(t *testing.T) {
	a, tt, _ := signedIn(t)
	m := a.xfer
	m.Hold()
	dir := t.TempDir()
	for _, name := range []string{"一.txt", "二.txt", "三.txt"} {
		m.AddDownload(baidu.File{Name: name, Path: "/" + name}, dir, nil)
	}
	a.openTransfers(0)
	waitFor(t, tt, "进行中 3")
	settle(tt)
	point := func(name string) ui.Point {
		box, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing row %q", name)
		}
		return box.Center()
	}
	tt.Drag(point("三.txt"), point("二.txt"))
	waitFor(t, tt, "已选 2 项")
	menu := func(name, label string) {
		t.Helper()
		tt.RightClickAt(point(name))
		if err := chooseMenu(tt, label); err != nil {
			t.Fatalf("menu on %s: %v (%v)", name, err, menuLabels(tt))
		}
	}
	menu("二.txt", "暂停")
	waitFor(t, tt, "继续所选")
	if tasks := m.Tasks(); tasks[0].State != transfer.Paused || tasks[1].State != transfer.Paused || tasks[2].State != transfer.Queued {
		t.Fatalf("paused outside the selection: %+v", tasks)
	}
	mustClick(t, tt, "继续所选")
	waitFor(t, tt, "暂停所选")
	menu("三.txt", "取消传输…")
	waitFor(t, tt, "取消所选的 2 项传输？")
	mustClick(t, tt, "返回")
	settle(tt)
	menu("一.txt", "暂停")
	waitFor(t, tt, "已选 1 项")
	if tasks := m.Tasks(); tasks[0].State != transfer.Queued || tasks[1].State != transfer.Queued || tasks[2].State != transfer.Paused {
		t.Fatalf("right-click outside the selection: %+v", tasks)
	}
}

func TestCancelTransfersBeyondVisibleRows(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.xfer.Hold()
	files := make([]baidu.File, 512)
	for i := range files {
		name := itoa(i) + ".txt"
		files[i] = baidu.File{Name: name, Path: "/" + name}
	}
	a.xfer.AddDownloads(files, t.TempDir())
	a.openTransfers(0)
	waitFor(t, tt, "进行中 512")
	tt.Advance(time.Second)
	mustClick(t, tt, "511.txt")
	tt.Key(ui.Shift, ui.KeyDown)
	waitFor(t, tt, "已选 2 项")
	tt.Key(ui.Cmd, ui.KeyA)
	waitFor(t, tt, "已选 512 项")
	mustClick(t, tt, "取消全选")
	mustClick(t, tt, "全选")
	mustClick(t, tt, "取消所选")
	waitFor(t, tt, "取消所选的 512 项传输？")
	mustClick(t, tt, "确认取消")
	waitFor(t, tt, "没有正在进行的传输")
}

func TestPreviewDownload(t *testing.T) {
	a, tt, srv := signedIn(t)
	srv.Add(fakepan.Node{Path: "/文档/资料.zip", Size: 84_000})
	a.settings.DownloadDir = t.TempDir()
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "资料.zip")
	tt.Advance(time.Second)
	r, ok := tt.Find("资料.zip")
	if !ok {
		t.Fatal("missing archive")
	}
	pt := ui.Point{X: r.X + 5, Y: r.Y + 5}
	tt.ClickAt(pt)
	tt.ClickCount(pt, 2)
	waitFor(t, tt, "下载到本地")
	tt.Advance(time.Second)
	mustClick(t, tt, "下载到本地")
	waitUntil(t, tt, "download finished", func() bool {
		return len(a.transfers.tasks) == 1 && a.transfers.tasks[0].State == transfer.Done
	})
	tt.Advance(time.Second)
	if a.pv != nil || a.router.Path() != "/transfers" || a.transfers.tab != 1 {
		t.Fatalf("after download: preview=%t route=%s tab=%d texts=%q", a.pv != nil, a.router.Path(), a.transfers.tab, tt.Texts())
	}
	waitFor(t, tt, "资料.zip")
	if _, ok := tt.Find("在文件夹中显示"); !ok {
		t.Fatalf("missing downloaded file actions: %q", tt.Texts())
	}
}

func TestPreviewDownloadWhileQueued(t *testing.T) {
	for _, action := range []string{"wait", "leave", "switch tabs"} {
		t.Run(action, func(t *testing.T) {
			a, tt, srv := signedIn(t)
			srv.Add(fakepan.Node{Path: "/文档/资料.zip", Size: 84_000})
			a.settings.DownloadDir = t.TempDir()
			a.router.Push(filesRoute("/文档"))
			waitFor(t, tt, "资料.zip")
			f := fileNamed(t, a, "/文档", "资料.zip")
			a.download([]baidu.File{f})
			waitUntil(t, tt, "previous download", func() bool {
				return len(a.transfers.tasks) == 1 && a.transfers.tasks[0].State == transfer.Done
			})
			a.xfer.Hold()
			a.transfers.tab = 1
			a.open(f)
			waitFor(t, tt, "下载到本地")
			tt.Advance(time.Second)
			mustClick(t, tt, "下载到本地")
			waitFor(t, tt, "进行中 1")
			tt.Advance(time.Second)
			if a.pv != nil || a.transfers.tab != 0 || !tt.HasText("资料.zip") || tt.HasText("清除已完成") {
				t.Fatalf("queued task not visible: %q", tt.Texts())
			}
			switch action {
			case "leave":
				a.router.Back()
				tt.Advance(time.Second)
			case "switch tabs":
				mustClick(t, tt, "已完成 1")
				tt.Advance(time.Second)
				mustClick(t, tt, "进行中 1")
				tt.Advance(time.Second)
			}
			a.xfer.Unhold()
			waitUntil(t, tt, "second download", func() bool {
				return a.transfers.tasks[0].State == transfer.Done
			})
			tt.Advance(time.Second)
			switch action {
			case "wait":
				waitFor(t, tt, "清除已完成")
				if !tt.HasText(finishedDetail(a.transfers.tasks[0])) {
					t.Fatalf("missing new download: %q", tt.Texts())
				}
			case "leave":
				if a.currentDir() != "/文档" || a.transfers.tab != 0 {
					t.Fatal("download overrode back navigation")
				}
			case "switch tabs":
				if a.transfers.tab != 0 || !tt.HasText("没有正在进行的传输") {
					t.Fatalf("download overrode tab selection: %q", tt.Texts())
				}
			}
		})
	}
}

func TestPreviewDownloadKeepsReadableFileOpen(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.settings.DownloadDir = t.TempDir()
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "读我.txt")
	a.open(fileNamed(t, a, "/文档", "读我.txt"))
	waitFor(t, tt, "复制全文")
	tt.Advance(time.Second)
	mustClick(t, tt, "下载")
	waitUntil(t, tt, "background download", func() bool {
		return len(a.transfers.tasks) == 1 && a.transfers.tasks[0].State == transfer.Done
	})
	if a.pv == nil || a.currentDir() != "/文档" {
		t.Fatal("background save interrupted reading")
	}
}

func TestPreviewDownloadFailedPreview(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.settings.DownloadDir = t.TempDir()
	srv.Add(fakepan.Node{Path: "/文档/损坏.png", Data: []byte("invalid image")})
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "损坏.png")
	a.open(fileNamed(t, a, "/文档", "损坏.png"))
	waitFor(t, tt, "下载到本地")
	tt.Advance(time.Second)
	mustClick(t, tt, "下载")
	waitFor(t, tt, "清除已完成")
	waitFor(t, tt, "在文件夹中显示")
}

func TestFilePromises(t *testing.T) {
	a, tt, srv := signedIn(t)
	data := bytes.Repeat([]byte("netdisk"), 200000)
	srv.Add(fakepan.Node{Path: "/large.txt", Data: data})
	files := []baidu.File{
		{Name: "empty", Path: "/empty"},
		{Name: "large.txt", Path: "/large.txt", Size: int64(len(data))},
	}
	offer := a.filePromises(files)
	var out bytes.Buffer
	for i, p := range offer {
		if p.Name != files[i].Name || p.Size != files[i].Size {
			t.Fatalf("file %d metadata mismatch", i)
		}
		if err := p.Write(t.Context(), &out); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatal("promised bytes differ from source")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := offer[1].Write(ctx, io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled write returned %v", err)
	}
	files[1].Size--
	out.Reset()
	if err := a.filePromises(files)[1].Write(t.Context(), &out); err == nil || out.Len() != 0 {
		t.Fatal("wrote bytes after the source size changed")
	}
	waitFor(t, tt, "无法保存「large.txt」，请点击下载重试")
}

// Measure the UI work per queue snapshot separately from network I/O
// and painting. The queue keeps running when the window is in the tray.
func BenchmarkTransferSnapshot(b *testing.B) {
	for _, hidden := range []bool{false, true} {
		name := "visible"
		if hidden {
			name = "hidden"
		}
		b.Run(name, func(b *testing.B) {
			a := New()
			tasks := make([]transfer.Task, 1000)
			for i := range tasks {
				tasks[i] = transfer.Task{ID: int64(i + 1), Name: itoa(i) + ".zip", State: transfer.Queued, Size: 1 << 30}
			}
			tasks[0].State = transfer.Running
			a.transfers.setTasks(tasks)
			tt := ui.NewTester(func() { a.transfersPage(lightTheme, &lightPalette) }, 960, 760)
			defer tt.Close()
			tt.Advance(time.Second)
			if !tt.HasText("0.zip") {
				b.Fatal("no transfer rows")
			}
			if hidden {
				tt.SetWindowHidden(true)
			}
			b.ReportAllocs()
			for b.Loop() {
				tasks[0].Done++
				a.transfers.setTasks(tasks)
				a.refresh()
				ui.Flush()
			}
		})
	}
}
