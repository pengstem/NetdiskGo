package app

import (
	"context"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// offlineState is the page of offline downloads, which the netdisk does
// itself.
type offlineState struct {
	accountList[baidu.Offline]
	url    string
	picker picker
}

func (a *App) loadOffline() {
	o := &a.offline
	if a.sess == nil || a.sess.baidu == nil || o.loading {
		return
	}
	o.load(a, a.sess.baidu.Offlines, func(items []baidu.Offline) {
		slices.SortFunc(items, func(x, y baidu.Offline) int { return int(y.Created - x.Created) })
		if !o.loaded {
			return
		}
		finished := make(map[int64]bool, len(o.items))
		for _, it := range o.items {
			finished[it.ID] = it.Status == 0
		}
		for _, it := range items {
			if it.Status == 0 && !finished[it.ID] {
				a.reload(it.SavePath)
			}
		}
	})
}

func (a *App) offlinePage(t *ui.Theme, p *palette) {
	c := ui.Current()
	o := &a.offline
	if !o.loaded && !o.loading {
		a.loadOffline()
	}
	// Each response schedules at most one poll. Leaving this page or
	// getting a newer response cancels it.
	ui.Watch(func() uint64 { a.revision.Get(); return o.version }, func(_, _ uint64) {
		if slices.ContainsFunc(o.items, func(it baidu.Offline) bool { return it.Status == 1 }) {
			ui.OnCleanup(c.After(max(0, 3*time.Second-time.Since(o.polled)), a.loadOffline))
		}
	})
	labels := listLabels{"无法读取离线任务", "cloud-download", "没有离线下载", "把 HTTP 或磁力链接交给网盘，它会替你下载"}
	o.view(a, t, p, labels, a.loadOffline, func(it baidu.Offline) int64 { return it.ID }, func(it baidu.Offline, index ui.ListRow) {
		i := index.Index()
		row := stripe(ui.Row().Key(it.ID).Style(s.MinHeight(48), s.Padding(8, 10), s.Gap(10), s.Align(s.Center)), p, i)
		f := baidu.File{Name: it.Name, Path: it.SavePath + "/" + it.Name}
		row.Children(func() {
			a.fileIcon(t, p, &f, 28)
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
				wholeOnHover(ui.Text(it.Name).Style(s.SingleLine(true)), it.Name)
				if it.Status == 1 {
					frac := float32(0)
					if it.Size > 0 {
						frac = float32(float64(it.Done) / float64(it.Size))
					}
					ui.Box().Style(s.Height(5), s.Radius(3), s.Background(p.Control), s.Overflow(s.Clip)).Children(func() {
						bar := ui.Box().Style(s.Height(5), s.Radius(3), s.Background(t.Accent))
						bar.Style(s.Width(s.Percent(frac*100)), ui.Animate(&ui.Transition{Animation: motionPanel, Width: true}))
					})
				}
				detail := it.StatusText() + " · " + humanSize(it.Size) + " · 保存到 " + dirLabel(it.SavePath)
				figure(detail).Style(s.FontSize(11), s.TextColor(t.TextMuted))
			})
			switch it.Status {
			case 0:
				iconButton(t, p, "folder-open", "在网盘中显示").OnClick(func() {
					a.router.Push(filesRoute(it.SavePath))
				})
			case 1:
				iconButton(t, p, "circle-x", "取消").OnClick(func() {
					a.offlineAct(it, false)
				})
			}
			iconButton(t, p, "x", "删除记录").OnClick(func() {
				a.offlineAct(it, true)
			})
		})
	})
}

func (a *App) offlineAct(it baidu.Offline, del bool) {
	cmd := a.sess.baidu.CancelOffline
	if del {
		cmd = a.sess.baidu.DeleteOffline
	}
	a.offline.act(a, it.ID, func(ctx context.Context) error { return cmd(ctx, it.ID) }, a.loadOffline)
}

// offlineDialog adds an offline download.
func (a *App) offlineDialog(t *ui.Theme, p *palette) {
	o := &a.offline
	dialogTitle(t, "新建离线下载", "网盘会在云端下载，完成后出现在目标文件夹")
	url := ui.NewSignal(o.url)
	ui.TextArea(url).OnChange(func() { o.url = url.Peek() }).Lines(2, 4).Placeholder("https://… 或 magnet:?xt=…").AutoFocus().Style(s.Font("monospace"), s.FontSize(12)).Label("链接")
	ui.Text("保存到").Style(s.TextColor(t.TextMuted), s.FontSize(t.Rem(0.9)))
	a.folderChooser(t, p, &o.picker, 170, nil)
	a.dialogButtons(t, p, "开始下载", func() bool {
		src := strings.TrimSpace(url.Get())
		return !strings.HasPrefix(src, "magnet:") && !strings.Contains(src, "://")
	}, func() {
		src := strings.TrimSpace(url.Peek())
		dir := o.picker.dir
		c := a.sess.baidu
		if c == nil {
			return
		}
		a.run(func(ctx context.Context, _ diskClient) error {
			return c.AddOffline(ctx, src, dir)
		}, nil, "已添加离线任务", func() {
			o.url = ""
			a.loadOffline()
		})
	})
}

// offlineToolbar is the title bar's controls on the offline page.
func (a *App) offlineToolbar(t *ui.Theme, p *palette) {
	a.refreshButton(t, p, func() bool { return a.offline.loading }, a.loadOffline)
	pill(t, p, "plus", "新建任务", true).OnClick(func() {
		a.ask(dlgOffline, "/", nil)
		a.offline.picker = picker{dir: "/"}
	})
}
