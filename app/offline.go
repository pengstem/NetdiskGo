package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

// offlineState is the page of offline downloads, which the netdisk does
// itself.
type offlineState struct {
	accountList[baidu.Offline]
	url     string
	picker  picker
	preview []quark.OfflineFile
}

func (a *App) loadOffline() {
	o := &a.offline
	if a.sess == nil || a.sess.client == nil {
		return
	}
	o.load(a, a.sess.client.Offlines, func(items []baidu.Offline) {
		slices.SortFunc(items, func(x, y baidu.Offline) int { return cmp.Compare(y.Created, x.Created) })
		if !o.loaded && len(o.items) == 0 {
			return
		}
		finished := make(map[int64]bool, len(o.items))
		for _, it := range o.items {
			finished[it.ID] = it.Status == 0
		}
		for _, it := range items {
			if it.SavePath != "" && it.Status == 0 && !finished[it.ID] {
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
			interval := 3 * time.Second
			if a.isQuark() {
				interval = 5 * time.Second
			}
			ui.OnCleanup(c.After(max(0, interval-time.Since(o.polled)), a.loadOffline))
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
				wholeOnHover(ui.Text(it.Name).TruncateMiddle().Style(s.SingleLine(true)), it.Name)
				if it.Status == 1 {
					percent := float32(it.Percent())
					ui.Box().Style(s.Height(5), s.Radius(3), s.Background(p.Control), s.Overflow(s.Clip)).Children(func() {
						bar := ui.Box().Style(s.Height(5), s.Radius(3), s.Background(t.Accent))
						bar.Style(s.Width(s.Percent(percent)), ui.Animate(&ui.Transition{Animation: motionPanel, Width: true}))
					})
				}
				detail := it.StatusText()
				if it.Status == 1 {
					detail += " " + itoa(int(it.Percent())) + "%"
				}
				if it.Size > 0 {
					detail += " · " + humanSize(it.Size)
				}
				if it.SavePath != "" {
					detail += " · 保存到 " + dirLabel(it.SavePath)
				}
				figure(detail).Style(captionText, s.TextColor(t.TextMuted), s.SingleLine(true))
			})
			switch {
			case it.Status == 0 && it.SavePath != "":
				iconButton(t, p, "folder-open", "在网盘中显示").OnClick(func() {
					a.router.Push(filesRoute(it.SavePath))
				})
			case it.Status == 1:
				label := "取消"
				if a.isQuark() {
					label = "取消并删除记录"
				}
				iconButton(t, p, "circle-x", label).OnClick(func() {
					a.offlineAct(it, false)
				})
				if a.isQuark() {
					return
				}
			}
			iconButton(t, p, "x", "删除记录").OnClick(func() {
				a.offlineAct(it, true)
			})
		})
	})
}

func (a *App) offlineAct(it baidu.Offline, del bool) {
	if a.sess == nil || a.offline.busy[it.ID] {
		return
	}
	cmd := a.sess.client.CancelOffline
	if del {
		cmd = a.sess.client.DeleteOffline
	}
	a.offline.act(a, it.ID, func(ctx context.Context) error { return cmd(ctx, it.ID) }, a.loadOffline)
}

// offlineDialog adds an offline download.
func (a *App) offlineDialog(t *ui.Theme, p *palette) {
	o := &a.offline
	q, _ := a.sess.client.(*quark.Client)
	ui.DynamicOn(func() bool { a.revision.Get(); return q != nil && len(o.preview) > 0 }, func(ready bool) {
		if ready {
			a.offlineFiles(t, p, q)
			return
		}
		a.offlineSource(t, p, q)
	})
}

func (a *App) offlineSource(t *ui.Theme, p *palette, q *quark.Client) {
	o := &a.offline
	dialogTitle(t, "新建离线下载", "网盘会在云端下载，完成后出现在目标文件夹")
	url := ui.NewSignal(o.url)
	ui.TextArea(url).OnChange(func() { o.url = url.Peek() }).Lines(2, 4).Placeholder("https://… 或 magnet:?xt=…").AutoFocus().Style(s.Font("monospace"), detailText).Label("链接")
	ui.Text("保存到").Style(s.TextColor(t.TextMuted), detailText)
	a.folderChooser(t, p, &o.picker, 170, nil)
	label := "开始下载"
	if q != nil {
		label = "解析链接"
	}
	a.dialogButtons(t, p, label, func() bool {
		src := strings.TrimSpace(url.Get())
		return !strings.HasPrefix(src, "magnet:") && !strings.Contains(src, "://")
	}, func() {
		src := strings.TrimSpace(url.Peek())
		dir := o.picker.dir
		if q != nil {
			a.dlg.busy, a.dlg.err = true, ""
			a.refresh()
			go func() {
				files, err := q.InspectOffline(context.Background(), src)
				a.updateFor(q, func() {
					if !a.dlg.open || a.dlg.kind != dlgOffline {
						return
					}
					a.dlg.busy = false
					if err != nil {
						a.dlg.err = err.Error()
						return
					}
					if strings.TrimSpace(o.url) != src {
						return
					}
					o.url, o.preview = src, files
				})
			}()
			return
		}
		a.run(func(ctx context.Context, c diskClient) error {
			return c.AddOffline(ctx, src, dir)
		}, []string{dir}, "已添加离线任务", a.offlineAdded)
	})
}

func (a *App) offlineAdded() {
	a.offline.url, a.offline.preview = "", nil
	a.loadOffline()
}

func (a *App) offlineFiles(t *ui.Theme, p *palette, q *quark.Client) {
	o := &a.offline
	files, src, dir := o.preview, o.url, o.picker.dir
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	chosen := ui.NewSet(names...)
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		iconButton(t, p, "chevron-left", "修改链接或保存位置").Disabled(a.dialogBusy).OnClick(func() {
			o.preview = nil
			a.dlg.err = ""
			a.refresh()
		})
		ui.Text("选择要下载的文件").Style(dialogHeading)
		ui.Spacer()
		ui.DynamicOn(func() bool { return chosen.Len() == len(files) }, func(all bool) {
			label := "全选"
			if all {
				label = "取消全选"
			}
			pill(t, p, "", label, false).Disabled(a.dialogBusy).OnClick(func() {
				if all {
					chosen.Clear()
				} else {
					chosen.Replace(names...)
				}
			})
		})
	})
	wholeOnHover(ui.Text("保存到 "+dir).TruncateMiddle().Style(s.TextColor(t.TextMuted), s.SingleLine(true)), dir)
	ui.List(files, func(f quark.OfflineFile) string { return f.Name }, func(f quark.OfflineFile, row ui.ListRow) {
		ui.Row().Style(s.Height(36), s.PaddingX(8), s.Align(s.Center), s.Gap(8)).Children(func() {
			selectionMark(t, p, f.Name, row)
			wholeOnHover(ui.Text(f.Name).TruncateMiddle().Style(s.SingleLine(true), s.Grow(1), s.Shrink(1)), f.Name)
			if f.Count > 1 {
				figure(itoa(f.Count)+" 个同名文件").Style(captionText, s.TextColor(t.TextMuted))
			}
			if f.Size > 0 {
				figure(humanSize(f.Size)).Style(captionText, s.TextColor(t.TextMuted))
			}
		})
	}).RowHeight(36).SelectMany(chosen).Toggles().SelectionColor(t.Accent.Alpha(.10)).RowLabel(func(f quark.OfflineFile) string { return f.Name }).Style(s.Height(min(232, float32(len(files)*36+8))), s.Padding(4), s.Background(p.Group), s.Radius(10))
	ui.DynamicOn(chosen.Len, func(n int) {
		a.dialogButtons(t, p, "下载所选 "+itoa(n)+" 项", func() bool { return n == 0 }, func() {
			selected := chosen.PeekKeys()
			a.run(func(ctx context.Context, _ diskClient) error {
				_, err := q.AddSelectedOffline(ctx, src, dir, selected)
				return err
			}, []string{dir}, "已添加离线任务", a.offlineAdded)
		})
	})
}

// offlineToolbar is the title bar's controls on the offline page.
func (a *App) offlineToolbar(t *ui.Theme, p *palette) {
	a.refreshButton(t, p, func() bool { return a.offline.loading }, a.loadOffline)
	pill(t, p, "plus", "新建任务", true).OnClick(func() {
		a.ask(dlgOffline, "/", nil)
		a.offline.picker = picker{dir: "/"}
		a.offline.preview = nil
	})
}
