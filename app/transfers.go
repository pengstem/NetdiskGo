package app

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

// transfersState is the transfers page.
type transfersState struct {
	dragContext context.Context
	cancelDrags context.CancelFunc
	dragFiles   int

	tab    int // 0 going, 1 done
	tasks  []transfer.Task
	gen    int // counts changes of tasks
	stats  transferStats
	follow *previewDownload

	speeds  []float64 // the total speed each second, the latest last
	sampled time.Time // when speeds last took a sample
}

// A download from an unavailable preview follows just that task until
// completion or until the user leaves the page or changes tabs.
type previewDownload struct {
	id        int64
	preparing string // file name until the first queue snapshot includes it
}

// Either the task ID or the first snapshot (possibly already done) can arrive first.
func (x *transfersState) syncPreviewDownload() {
	d := x.follow
	if d == nil || d.id == 0 {
		return
	}
	for _, t := range x.tasks {
		if t.ID == d.id {
			d.preparing = ""
			if t.State == transfer.Done {
				x.tab = 1
				x.follow = nil
			}
			return
		}
	}
	if d.preparing == "" {
		x.follow = nil // removed
	}
}

// startTransfers starts the queue of a session.
func (a *App) startTransfers() {
	state := ""
	if !a.fake && a.sess.user.UK != 0 {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			state = transferPath(dir, a.sess.user.UK)
		}
	}
	m := transfer.New(a.sess.client, baidu.Expired, state)
	m.OnChange = func() {
		tasks := m.Tasks()
		a.update(func() {
			if a.xfer == m {
				a.transfers.setTasks(tasks)
				a.transfers.syncPreviewDownload()
				a.showTransfers(tasks)
			}
		})
	}
	m.OnFinish = func(t transfer.Task) {
		a.update(func() {
			if a.xfer == m {
				a.finished(t)
			}
		})
	}
	m.OnSkip = func(dir string, err error) {
		a.update(func() {
			if a.xfer != m {
				return
			}
			a.toast("无法读取「"+path.Base(dir)+"」，其中的文件没有加入下载："+err.Error(), "error")
		})
	}
	a.xfer = m
	a.transfers.setTasks(m.Tasks())
	a.refreshTrayMenu()
	a.holdTransfers()
}

func (a *App) stopTransfers() {
	if a.xfer != nil {
		a.xfer.Close()
		a.xfer = nil
	}
	if a.transfers.cancelDrags != nil {
		a.transfers.cancelDrags()
	}
	a.transfers = transfersState{}
	a.refreshTrayMenu()
	a.showTransfers(nil)
}

// finished tells of a task that ended.
func (a *App) finished(t transfer.Task) {
	if t.Kind == transfer.Upload {
		a.reload(path.Dir(t.Remote))
	}
	if t.State == transfer.Failed {
		a.toast("「"+t.Name+"」传输失败："+t.Err, "error")
		return
	}
	if a.win != nil && !a.win.IsFocused() {
		mygo.NewNotification(transferNotification(a.sess.user.UK, t)).Show()
	}
}

// download queues files to download.
func (a *App) download(files []baidu.File) {
	if a.xfer == nil || len(files) == 0 {
		return
	}
	if len(files) == 1 && !files[0].IsDir {
		a.downloadFile(files[0], false)
		return
	}
	a.queueDownloads(files)
}

func (a *App) downloadFile(f baidu.File, reveal bool) {
	start := func(fast bool) {
		var follow *previewDownload
		if reveal {
			follow = &previewDownload{preparing: f.Name}
			a.transfers.tab, a.transfers.follow = 0, follow
			a.router.Push("/transfers")
		} else if !fast {
			a.queueDownloads([]baidu.File{f})
			return
		}
		a.queueFile(f, fast, follow)
	}
	if f.Size > 0 && a.isQuark() {
		a.chooseFast(start)
	} else {
		start(false)
	}
}

func (a *App) queueDownloads(files []baidu.File) {
	a.xfer.AddDownloads(files, a.settings.downloadDir())
	defer a.refresh()
	a.pendingToasts = append(a.pendingToasts, ui.Toast{
		Title: "已加入下载：" + countLabel("", files), Type: "success", Action: "查看", Timeout: briefToast,
		OnAction: func() { a.closePreview(); a.router.Push("/transfers") },
	})
}

// upload queues local files and folders to go into dir, asking first what
// to do with names it has already.
func (a *App) upload(locals []string, dir string) {
	if a.xfer == nil || len(locals) == 0 || a.readOnly() {
		return
	}
	names := make([]string, len(locals))
	for i, l := range locals {
		names[i] = filepath.Base(l)
	}
	a.place("上传", dir, names, nil, func(pl placement) {
		renamed := map[string]string{}
		var going []string
		for i, l := range locals {
			if pl.names[i] != "" {
				going = append(going, l)
				renamed[l] = pl.names[i]
			}
		}
		if len(pl.replaced) == 0 {
			if a.dlg.kind == dlgConflict {
				a.dlg.open = false
			}
			if len(going) > 0 {
				a.queueUploads(going, dir, renamed)
			}
			return
		}
		// What they replace goes to the recycle bin first.
		a.run(func(ctx context.Context, c diskClient) error { return c.Delete(ctx, paths(pl.replaced)) }, []string{dir}, "", func() {
			a.recycleDirty = true
			a.queueUploads(going, dir, renamed)
		})
	})
}

func (a *App) queueUploads(locals []string, dir string, names map[string]string) {
	if a.xfer == nil {
		return
	}
	a.xfer.AddUploads(locals, dir, names)
	n := " " + itoa(len(locals)) + "\u00a0项"
	if len(locals) == 1 {
		n = "「" + names[locals[0]] + "」"
	}
	defer a.refresh()
	a.pendingToasts = append(a.pendingToasts, ui.Toast{
		Title: "正在上传" + n + "到「" + dirLabel(dir) + "」", Type: "success", Action: "查看", Timeout: briefToast,
		OnAction: func() { a.router.Push("/transfers") },
	})
}

// pickUpload asks for files to upload into dir, which come into it from
// the box in the window that asked.
func (a *App) pickUpload(dir string, from ui.Rect) {
	if a.sess == nil || a.readOnly() {
		return
	}
	client := a.sess.client
	win := a.win
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "选择要上传的文件", ButtonLabel: "上传", Multiple: true})
		if err != nil || len(files) == 0 {
			return
		}
		a.updateFor(client, func() {
			a.upload(files, dir)
			a.land(dir, files, from)
		})
	}()
}

type taskCounts struct{ stopped, going, done int }

type transferStats struct {
	taskCounts
	down, up, queued int
	speed            float64
}

// Derive the shared counts once per queue snapshot. The sidebar, toolbar,
// tray and speed chart all read them, even during unrelated UI updates.
func (x *transfersState) setTasks(tasks []transfer.Task) {
	var s transferStats
	for i := range tasks {
		t := &tasks[i]
		switch t.State {
		case transfer.Done:
			s.done++
		case transfer.Paused, transfer.Failed:
			s.stopped++
		case transfer.Queued:
			s.queued++
		case transfer.Running:
			if t.Kind == transfer.Download {
				s.down++
			} else {
				s.up++
			}
			s.speed += t.Speed
		}
	}
	s.going = len(tasks) - s.done
	x.tasks, x.stats = tasks, s
	x.gen++
}

func (a *App) activeTransfers() int {
	s := a.transfers.stats
	return s.down + s.up + s.queued
}

func (a *App) transferPulse() (int, float64) {
	s := a.transfers.stats
	return s.down + s.up, s.speed
}

// speedHistory is how many seconds of speed the transfers page draws.
const speedHistory = 120

// sampleSpeed notes the transfers' speed once a second while any runs,
// for the chart of the transfers page.
func (a *App) sampleSpeed(now time.Time) {
	n, speed := a.transferPulse()
	x := &a.transfers
	if n == 0 && len(x.speeds) == 0 {
		return
	}
	if now.Sub(x.sampled) >= time.Second {
		x.sampled = now
		x.speeds = append(x.speeds, speed)
		if len(x.speeds) > speedHistory {
			x.speeds = x.speeds[len(x.speeds)-speedHistory:]
		}
		if n == 0 && slices.Max(x.speeds) == 0 {
			x.speeds = nil // idle for the whole chart: start afresh next time
		}
	}

}

// Each task keeps its signal across progress updates so its row stays
// mounted and list move animations can finish.
type transferItem struct {
	id   int64
	task *ui.Signal[transfer.Task]
}

func (x *transfersState) tabCount() int {
	if x.tab == 1 {
		return x.stats.done
	}
	return x.stats.going
}

// Compare before Set. Passing every unchanged task through the signal's
// equality callback copies the full snapshot several times per row.
func updateTransferTask(sig *ui.Signal[transfer.Task], y *transfer.Task) {
	x := sig.Peek()
	if x.State == y.State && x.Done == y.Done && x.Speed == y.Speed && x.Size == y.Size &&
		x.Err == y.Err && x.Verifying == y.Verifying && x.RetryAt == y.RetryAt && x.Retries == y.Retries &&
		x.Name == y.Name && x.Local == y.Local && x.Remote == y.Remote {
		return
	}
	sig.Set(*y)
}

// Most snapshots change only progress. Keep the row slice untouched
// unless a task appears, disappears, changes tabs or moves.
func (x *transfersState) updateRows(rows []transferItem) bool {
	if x.tabCount() != len(rows) {
		return false
	}
	j := 0
	for i := range x.tasks {
		t := &x.tasks[i]
		if (t.State == transfer.Done) != (x.tab == 1) {
			continue
		}
		if rows[j].id != t.ID {
			return false
		}
		updateTransferTask(rows[j].task, t)
		j++
	}
	return true
}

func (x *transfersState) syncRows(rows *ui.Signal[[]transferItem], chosen *ui.Set[int64]) {
	old := rows.Peek()
	if x.updateRows(old) {
		return
	}
	prev := make(map[int64]*ui.Signal[transfer.Task], len(old))
	for _, r := range old {
		prev[r.id] = r.task
	}
	next := make([]transferItem, 0, x.tabCount())
	for _, v := range x.tasks {
		if (v.State == transfer.Done) != (x.tab == 1) {
			continue
		}
		sig := prev[v.ID]
		if sig == nil {
			sig = ui.NewSignalFunc(v, nil)
		} else {
			updateTransferTask(sig, &v)
		}
		delete(prev, v.ID)
		next = append(next, transferItem{v.ID, sig})
	}
	// A task can finish or disappear while selected.
	for id := range prev {
		chosen.Delete(id)
	}
	rows.Set(next)
}

func (a *App) transfersPage(t *ui.Theme, p *palette) {
	x := &a.transfers
	chosen := ui.NewSet[int64]()
	rows := ui.NewSignalFunc([]transferItem(nil), slices.Equal[[]transferItem])
	// Keep tray totals and the speed history live, but bring the list
	// up to date only once when the window returns.
	a.whileVisible(func() {
		ui.Watch(func() [2]int { a.revision.Get(); return [2]int{x.gen, x.tab} }, func(_, _ [2]int) {
			x.syncRows(rows, chosen)
		})
	})
	type page struct {
		empty, reading bool
		preparing      string
		tab            int
	}
	ui.DynamicOn(func() page {
		a.revision.Get()
		var preparing string
		if x.follow != nil {
			preparing = x.follow.preparing
		}
		return page{
			empty:     len(rows.Get()) == 0,
			reading:   a.xfer != nil && a.xfer.Reading() > 0 && x.tab == 0,
			preparing: preparing,
			tab:       x.tab,
		}
	}, func(v page) {
		if v.preparing != "" {
			ui.Row().Style(style.Gap(8), style.Padding(12, 20), style.Align(style.Center)).Children(func() {
				ui.Spinner()
				ui.Text("正在准备下载「"+v.preparing+"」").Style(style.SingleLine(true), style.Shrink(1), style.TextColor(t.TextMuted))
			})
			if v.empty {
				return
			}
		}
		reading := v.reading
		if v.empty && reading {
			ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() { ui.Spinner().Label("正在读取文件夹") })
			return
		}
		if v.empty {
			if x.tab == 0 {
				detail := "下载或上传的文件会出现在这里"
				if a.readOnly() {
					detail = "下载的文件会出现在这里"
				}
				emptyState(t, p, "arrow-up-down", "没有正在进行的传输", detail, nil)
			} else {
				emptyState(t, p, "circle-check", "还没有完成的传输", "", nil)
			}
			return
		}
		pane := ui.Column().Style(style.Grow(1))
		pane.Children(func() {
			if x.tab == 0 {
				a.speedCard(t, p)
			}
			if reading {
				ui.Row().Style(style.Gap(8), style.Padding(0, 20, 0, 20), style.Align(style.Center)).Children(func() {
					ui.Spinner()
					ui.Text("正在读取文件夹，其中的文件会陆续加入").Style(detailText, style.TextColor(t.TextMuted))
				})
			}
			columns := ui.NewMemo(func() transferColumns {
				if v.tab == 1 {
					return transferColumns{gap: 6}
				}
				return transferLayout(pane.Size().Get().Width)
			})
			var menu func(ui.Element, transferItem)
			if v.tab == 0 {
				menu = a.transferSelection(t, p, rows, chosen)
				ui.DynamicOn(columns.Get, func(c transferColumns) { c.header(t, p) })
			}
			list := ui.List(rows, func(r transferItem) int64 { return r.id }, func(r transferItem, row ui.ListRow) {
				item := ui.Row().Key(r.id).Style(style.PaddingX(10), style.Gap(func() float32 { return columns.Get().gap }), style.Align(style.Center), style.Radius(6), style.Hover(style.Background(p.Hover)))
				if v.tab == 0 {
					item.Style(style.Height(rowHeight), style.Dynamic(func() style.Attr {
						if row.Index()%2 == 1 && !row.Selected() {
							return style.Background(p.Stripe)
						}
						return style.Attr{}
					}))
					menu(row.Element(), r)
				} else {
					item.Style(style.Padding(8, 10))
				}
				item.Children(func() {
					ui.DynamicOn(columns.Get, func(c transferColumns) { a.transferRow(t, p, r.task, c) })
				})
			}).MoveAnimation(motionPanel).RowLabel(func(r transferItem) string {
				task := r.task.Peek()
				if task.Kind == transfer.Upload {
					return "上传「" + task.Name + "」"
				}
				return "下载「" + task.Name + "」"
			})
			if v.tab == 0 {
				list.RowHeight(rowHeight).SelectMany(chosen).DragSelect().SelectionColor(t.Accent.Alpha(.15))
			}
			list.OnActivate(func(r transferItem) {
				task := r.task.Peek()
				if task.State == transfer.Done && task.Kind == transfer.Download {
					mygo.Shell.OpenPath(task.Local)
				}
			}).Style(style.Grow(1), style.Padding(4, 10, 20, 10))
		})
	})
}

// Keep the toolbar and the context menu in sync for mixed selections.
type transferOptions struct{ pause, resume bool }

func (o *transferOptions) include(state transfer.State) {
	switch state {
	case transfer.Running, transfer.Queued:
		o.pause = true
	case transfer.Paused, transfer.Failed:
		o.resume = true
	}
}

func (a *App) transferSelection(t *ui.Theme, p *palette, rows *ui.Signal[[]transferItem], chosen *ui.Set[int64]) func(ui.Element, transferItem) {
	m := a.xfer
	confirm := ui.NewSignal(false)
	var ids []int64
	cancel := func(keys []int64) {
		if len(keys) > 0 {
			ids = keys
			confirm.Set(true)
		}
	}
	options := ui.NewMemo(func() transferOptions {
		var opt transferOptions
		if chosen.Len() > 0 {
			for _, r := range rows.Get() {
				if chosen.PeekHas(r.id) {
					opt.include(r.task.Get().State)
					if opt.pause && opt.resume {
						break
					}
				}
			}
		}
		return opt
	})
	ui.Row().Style(style.Padding(0, 20), style.Align(style.Center), style.Gap(10)).Children(func() {
		ui.DynamicOn(func() bool { return chosen.Len() == len(rows.Get()) }, func(all bool) {
			label := "全选"
			if all {
				label = "取消全选"
			}
			pill(t, p, "", label, false).OnClick(func() {
				if all {
					chosen.Clear()
					return
				}
				items := rows.Peek()
				keys := make([]int64, len(items))
				for i, r := range items {
					keys[i] = r.id
				}
				chosen.Replace(keys...)
			})
		})
		ui.Show(func() bool { return chosen.Len() > 0 }, func() {
			ui.Text(func() string { return "已选 " + itoa(chosen.Len()) + " 项" }).Style(detailText, style.TextColor(t.TextMuted), style.FontFeatures("tnum"))
		})
		ui.Spacer()
		ui.DynamicOn(options.Get, func(opt transferOptions) {
			if opt.pause {
				pill(t, p, "pause", "暂停所选", false).OnClick(func() { m.Pause(chosen.PeekKeys()...) })
			}
			if opt.resume {
				pill(t, p, "play", "继续所选", false).OnClick(func() { m.Resume(chosen.PeekKeys()...) })
			}
		})
		pill(t, p, "trash-2", "取消所选", false).Disabled(func() bool { return chosen.Len() == 0 }).OnClick(func() {
			cancel(chosen.PeekKeys())
		})
	})
	ui.Dialog(confirm, func(_ ui.Element) {
		dialogTitle(t, "取消所选的 "+itoa(len(ids))+" 项传输？", "")
		ui.Text("未完成的下载分片将被删除。已完成的文件和上传源文件会保留。").Style(messageText, style.TextColor(t.TextMuted))
		ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
			pill(t, p, "", "返回", false).OnClick(func() { confirm.Set(false) })
			pill(t, p, "", "确认取消", true).Style(style.Background(t.Danger)).OnClick(func() {
				confirm.Set(false)
				if m != nil && a.xfer == m {
					m.Cancel(ids...)
				}
			})
		})
	})
	return func(e ui.Element, r transferItem) {
		contextMenu(e, func(menu *ui.Menu) {
			keys := []int64{r.id}
			var opt transferOptions
			if chosen.PeekHas(r.id) {
				keys, opt = chosen.PeekKeys(), options.Peek()
			} else {
				opt.include(r.task.Peek().State)
			}
			if opt.pause {
				menu.Item("暂停").OnClick(func() { m.Pause(keys...) })
			}
			if opt.resume {
				menu.Item("继续").OnClick(func() { m.Resume(keys...) })
			}
			menu.Separator()
			menu.Item("取消传输…").OnClick(func() { cancel(keys) })
		})
	}
}

// Run the sampler for the lifetime of the shell, including while the
// transfer page is hidden. The clock stops once all samples are idle.
func (a *App) sampleTransfers() {
	c := ui.Current()
	ui.Watch(func() bool { a.revision.Get(); n, _ := a.transferPulse(); return n > 0 || len(a.transfers.speeds) > 0 }, func(active, _ bool) {
		if !active {
			return
		}
		var cancel func()
		var tick func()
		tick = func() {
			a.sampleSpeed(c.Now())
			if len(a.transfers.speeds) > 0 {
				cancel = c.After(time.Second, tick)
			}
			a.refresh()
		}
		tick()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

// speedCard is what the transfers do together, as Pulse's power card: the
// speed in large figures, the tasks and connections beside it, and the
// last two minutes of speed in dots.
func (a *App) speedCard(t *ui.Theme, p *palette) {
	totals := ui.NewMemo(func() transferStats { a.revision.Get(); return a.transfers.stats })
	cfg := a.transferConfig()
	a.speedSummary(t, p, "当前速度", func() float64 { return totals.Get().speed }, &a.transfers.speeds, &a.transfers.sampled, func(stat func(string, func() string)) {
		stat("下载", func() string { return itoa(totals.Get().down) })
		stat("上传", func() string { return itoa(totals.Get().up) })
		stat("排队", func() string { return itoa(totals.Get().queued) })
		stat("连接", func() string { return itoa(cfg.Threads) + " × " + itoa(cfg.Parallel) })
	})
}

func (a *App) speedSummary(t *ui.Theme, p *palette, title string, speedValue func() float64, speeds *[]float64, sampled *time.Time, stats func(func(string, func() string))) {
	green := navItems[1].tile
	group(p).Style(style.Margin(4, 20, 8, 20), style.Padding(16, 18), style.Gap(12), popIn).Children(func() {
		ui.Row().Style(style.Gap(24), style.Align(style.End)).Children(func() {
			ui.Column().Style(style.Gap(2), style.MinWidth(146), style.NoShrink(true)).Children(func() {
				ui.Text(title).Style(detailText, style.TextColor(t.TextMuted))
				ui.Row().Style(style.Gap(5), style.Align(style.Baseline)).Children(func() {
					parts := ui.NewMemo(func() [2]string {
						if speed := speedValue(); speed > 0 {
							n, unit, _ := strings.Cut(humanSpeed(speed), " ")
							return [2]string{n, unit}
						}
						return [2]string{"0", "B/s"}
					})
					ui.Text(func() string { return parts.Get()[0] }).Style(speedText).ContentTransition(ui.ContentTransition{Numeric: true})
					ui.Text(func() string { return parts.Get()[1] }).Style(style.FontSize(16), style.FontWeight(600), style.TextColor(t.TextMuted))
				})
			})
			stat := func(label string, value func() string) {
				ui.Column().Style(style.Gap(2), style.PaddingBottom(6)).Children(func() {
					ui.Text(label).Style(detailText, style.TextColor(t.TextMuted))
					ui.Text(value).Style(style.FontWeight(600), style.FontFeatures("tnum")).ContentTransition(ui.ContentTransition{Numeric: true})
				})
			}
			stats(stat)
		})
		chart := ui.Box().Style(style.Height(64), style.Width(style.Fill), style.Radius(8), style.Background(green.Alpha(0.07))).Draw(func(pt *ui.Painter, r ui.Rect) {
			dotChart(pt, ui.Rect{X: r.X + 10, Y: r.Y + 8, W: r.W - 20, H: r.H - 16}, *speeds, green)
		})
		sample := ui.NewMemo(func() time.Time { a.revision.Get(); return *sampled })
		ui.Effect(func() { sample.Get(); chart.Repaint() })
		pointerTip(chart, func(f float32) string {
			sample.Get()
			values := *speeds
			width := chart.Size().Get().Width
			f = clamp((f*width-10)/max(1, width-20), 0, 1)
			ago := int((1-f)*(speedHistory-1) + 0.5)
			if ago >= len(values) {
				return ""
			}
			label := "现在"
			if ago > 0 {
				label = itoa(ago) + " 秒前"
			}
			return label + " · " + humanSpeed(values[len(values)-1-ago])
		})
		ui.Row().Style(style.Margin(-6, 10, 0, 10)).Style(captionText, style.TextColor(t.TextMuted), style.FontFeatures("tnum")).Children(func() {
			ui.Text("2 分钟前")
			ui.Spacer()
			ui.Text("1 分钟前")
			ui.Spacer()
			ui.Text("现在")
		})
	})
}

// dotChart draws values as columns of dots, the latest at the right, each
// as tall as its share of the largest, on a grid of faint dots.
func dotChart(pt *ui.Painter, r ui.Rect, values []float64, color style.Color) {
	const d, step = 3.5, 6
	cols, rows := int((r.W+step-d)/step), int((r.H+step-d)/step)
	if cols <= 0 || rows <= 0 {
		return
	}
	x0 := r.X + r.W - float32(cols-1)*step - d
	top := 0.0
	for _, v := range values {
		top = max(top, v)
	}
	faint := color.Alpha(0.18)
	for col := range cols {
		i := len(values) - 1 - int(float64(cols-1-col)*(speedHistory-1)/float64(max(1, cols-1))+0.5)
		lit := 0
		if i >= 0 && top > 0 && values[i] > 0 {
			lit = max(1, int(values[i]/top*float64(rows)+0.5))
		}
		for row := range rows {
			c := faint
			if rows-row <= lit {
				c = color
			}
			pt.Fill(ui.Rect{X: x0 + float32(col)*step, Y: r.Y + float32(row)*step, W: d, H: d}, c, d/2)
		}
	}
}

// The header and all visible rows use the same column widths. Only the
// filename stretches, so progress updates never move the other columns.
type transferColumns struct {
	gap, progress, size, speed, status float32
	compact                            bool
}

func transferLayout(width float32) transferColumns {
	switch {
	case width < 660:
		return transferColumns{4, 82, 90, 60, 68, true}
	case width < 820:
		return transferColumns{5, 118, 120, 72, 104, false}
	case width < 1160:
		return transferColumns{6, 164, 132, 80, 122, false}
	default:
		return transferColumns{8, 220, 148, 96, 136, false}
	}
}

const (
	transferIconWidth    = 18
	transferArrowWidth   = 14
	transferActionsWidth = 2 * 28
)

func (c transferColumns) header(t *ui.Theme, p *palette) {
	// Match both the list's inset and the padding inside each row.
	ui.Row().Style(style.Height(rowHeight), style.PaddingX(20), style.Gap(c.gap), style.Align(style.Center),
		style.BorderWidth(0, 0, 1, 0), style.BorderColor(p.Hairline), detailText, style.TextColor(t.TextMuted)).Children(func() {
		if !c.compact {
			ui.Box().Style(style.Width(transferIconWidth))
		}
		ui.Box().Style(style.Width(transferArrowWidth))
		ui.Text("文件名").Style(style.Grow(1), style.Basis(0), style.SingleLine(true))
		heading := func(label string, width float32) {
			ui.Text(label).Style(transferCell(width))
		}
		heading("进度", c.progress)
		heading("已传 / 总大小", c.size)
		heading("速度", c.speed)
		heading("剩余 / 状态", c.status)
		ui.Box().Style(style.Width(transferActionsWidth))
	})
}

func transferCell(width float32) style.Attr {
	return style.Of(style.Width(width), style.NoShrink(true), style.SingleLine(true), style.TextAlign(style.Center))
}

func (a *App) transferRow(t *ui.Theme, p *palette, current *ui.Signal[transfer.Task], c transferColumns) {
	ui.DynamicOn(func() transfer.State { return current.Get().State }, func(state transfer.State) {
		task := current.Peek()
		if !c.compact {
			f := baidu.File{Name: task.Name, Path: task.Remote}
			a.fileIcon(t, p, &f, transferIconWidth)
		}
		arrow, color := "↓", t.Accent
		if task.Kind == transfer.Upload {
			arrow, color = "↑", t.Success
		}
		if state != transfer.Running {
			color = t.TextMuted
		}
		name := func() ui.Element {
			return ui.Text(func() string { return current.Get().Name }).Style(style.Shrink(1), style.SingleLine(true)).TruncateMiddle().TooltipTruncated().TooltipAtPointer(style.Horizontal)
		}
		if state == transfer.Done {
			name()
			ui.Text(arrow).Style(detailText, style.FontWeight(700), style.TextColor(color))
			ui.Spacer()
			ui.Text(func() string { return finishedDetail(current.Get()) }).Style(detailText, style.FontFeatures("tnum"), style.TextColor(t.TextMuted), style.SingleLine(true), style.MaxWidth(style.Percent(50))).TruncateMiddle().TooltipTruncated().TooltipAtPointer(style.Horizontal)
		} else {
			ui.Text(arrow).Style(transferCell(transferArrowWidth), detailText, style.FontWeight(700), style.TextColor(color))
			name().Style(style.Grow(1), style.Basis(0))
			c.metrics(t, p, current, color)
		}
		ui.Row().Style(style.Gap(0), style.NoShrink(true)).Children(func() { a.transferActions(t, p, task) })
	})
}

func (c transferColumns) metrics(t *ui.Theme, p *palette, current *ui.Signal[transfer.Task], fill style.Color) {
	task := current.Peek()
	metric, percentWidth := detailText, float32(36)
	if c.compact {
		metric, percentWidth = captionText, 30
	}
	statusColor, percentColor := t.TextMuted, t.TextMuted
	switch task.State {
	case transfer.Running:
		percentColor = t.Text
	case transfer.Paused, transfer.Queued:
		fill = p.Faint
		if task.State == transfer.Queued && task.Retries > 0 {
			statusColor = t.Warning
		}
	case transfer.Failed:
		fill, statusColor = t.Danger, t.Danger
	}
	frac := ui.NewMemo(func() float32 {
		v := current.Get()
		if v.Size <= 0 {
			return 0
		}
		return clamp(float32(float64(v.Done)/float64(v.Size)), 0, 1)
	})
	ui.Row().Style(style.Width(c.progress), style.Gap(c.gap), style.Align(style.Center)).Children(func() {
		transferPercent(t, frac.Get).Style(metric, style.Width(percentWidth), style.TextColor(percentColor), style.FontWeight(500))
		progressTrack("传输进度", frac.Get, 5, fill, p.Control).Style(style.Grow(1))
	})
	measure := func(s string) string {
		if c.compact {
			return strings.ReplaceAll(s, " ", "")
		}
		return s
	}
	cell := func(width float32, color style.Color, value func() string) ui.Element {
		return ui.Text(value).Style(metric, transferCell(width), style.TextColor(color), style.FontFeatures("tnum")).TooltipTruncated().TooltipAtPointer(style.Horizontal)
	}
	cell(c.size, t.TextMuted, func() string {
		v := current.Get()
		return measure(humanSize(v.Done) + " / " + humanSize(v.Size))
	})
	cell(c.speed, t.TextMuted, func() string {
		v := current.Get()
		if v.State != transfer.Running || v.Verifying {
			return "—"
		}
		return measure(humanSpeed(v.Speed))
	})
	if c.compact && (task.State == transfer.Failed || task.State == transfer.Queued && task.Retries > 0) {
		cell(c.status, statusColor, func() string {
			if task.State == transfer.Failed {
				return "传输失败"
			}
			return "重试 " + itoa(current.Get().Retries) + "/5"
		}).Tooltip(func() string { return transferStatus(current.Get()) })
	} else {
		cell(c.status, statusColor, func() string {
			v := current.Get()
			if v.State == transfer.Running {
				return measure(transferStatus(v))
			}
			return transferStatus(v)
		})
	}
}

func transferPercent(t *ui.Theme, frac func() float32) ui.Element {
	return ui.Text(func() string { return itoa(int(frac()*100)) + "%" }).Style(style.FontFeatures("tnum"), style.Width(34), captionText, style.TextAlign(style.End), style.TextColor(t.TextMuted))
}

func transferBar(p *palette, t *ui.Theme, fill style.Color, frac func() float32) {
	ui.Row().Style(style.Gap(10), style.Align(style.Center), style.PaddingStart(26)).Children(func() {
		progressTrack("跨网盘传输进度", frac, 5, fill, p.Control).Style(style.Grow(1))
		transferPercent(t, frac)
	})
}

func finishedDetail(task transfer.Task) string {
	where := task.Local
	if task.Kind == transfer.Upload {
		where = task.Remote
	}
	return humanSize(task.Size) + " · " + where
}

func transferStatus(task transfer.Task) string {
	switch task.State {
	case transfer.Queued:
		if task.Retries > 0 {
			return "稍后重试（" + itoa(task.Retries) + "/5）：" + task.Err
		}
		return "等待中"
	case transfer.Paused:
		return "已暂停"
	case transfer.Failed:
		return "失败：" + task.Err
	}
	if task.Verifying {
		return "正在校验"
	}
	if task.Speed > 0 && task.Size > task.Done {
		return humanDuration(time.Duration(float64(task.Size-task.Done)/task.Speed) * time.Second)
	}
	return "—"
}

func humanDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return itoa(int(d.Seconds())) + " 秒"
	case d < time.Hour:
		return itoa(int(d.Minutes())) + " 分钟"
	}
	return itoa(int(d.Hours())) + " 小时 " + itoa(int(d.Minutes())%60) + " 分"
}

func (a *App) transferActions(t *ui.Theme, p *palette, task transfer.Task) {
	m := a.xfer
	if m == nil {
		return
	}
	switch task.State {
	case transfer.Running, transfer.Queued:
		iconButton(t, p, "pause", "暂停").OnClick(func() {
			m.Pause(task.ID)
		})
	case transfer.Paused, transfer.Failed:
		iconButton(t, p, "play", "继续").OnClick(func() {
			m.Resume(task.ID)
		})
	case transfer.Done:
		if task.Kind == transfer.Download {
			iconButton(t, p, "external-link", "打开").OnClick(func() {
				mygo.Shell.OpenPath(task.Local)
			})
			iconButton(t, p, "folder-open", "在文件夹中显示").OnClick(func() {
				mygo.Shell.ShowItemInFolder(task.Local)
			})
			if a.shareSheet != nil && task.Local != "" {
				b := iconButton(t, p, "share-2", "系统分享本地文件")
				b.OnClick(func() {
					a.showShareSheet(b.Bounds(), mygo.ShareOptions{Title: task.Name, Files: []string{task.Local}})
				})
			}
		} else {
			iconButton(t, p, "folder-open", "在网盘中显示").OnClick(func() { a.router.Push(filesRoute(path.Dir(task.Remote))) })
		}
	}
	label := "取消"
	if task.State == transfer.Done {
		label = "移除记录"
	}
	iconButton(t, p, "x", label).OnClick(func() {
		if task.State == transfer.Done {
			m.Remove(task.ID)
		} else {
			m.Cancel(task.ID)
		}
	})
}

func (a *App) openTransfers(tab int) {
	a.closePreview()
	a.transfers.tab, a.transfers.follow = tab, nil
	a.router.Push("/transfers")
}

// transfersToolbar is the title bar's controls on the transfers page.
func (a *App) transfersToolbar(t *ui.Theme, p *palette) {
	m := a.xfer
	if m == nil {
		return
	}
	tab := ui.NewSignal(a.transfers.tab)
	ui.Watch(func() int { a.revision.Get(); return a.transfers.tab }, func(i, _ int) { tab.Set(i) })
	ui.Watch(tab.Get, func(i, _ int) {
		if a.transfers.tab != i {
			a.transfers.follow = nil
			a.transfers.tab = i
			a.refresh()
		}
	})
	ui.DynamicOn(func() taskCounts {
		a.revision.Get()
		return a.transfers.stats.taskCounts
	}, func(n taskCounts) {
		stopped, going, done := n.stopped, n.going, n.done
		tabs := choice(t, p, tab, a.compact, "进行中 "+itoa(going), "已完成 "+itoa(done)).Label("传输")
		if !a.compact {
			tabs.Style(style.Width(190))
		}
		if going > stopped {
			pill(t, p, "", "全部暂停", false).OnClick(func() {
				m.PauseAll()
			})
		} else if stopped > 0 {
			pill(t, p, "", "全部开始", false).OnClick(m.ResumeAll)
		}
		ui.Show(func() bool { return tab.Get() == 1 && done > 0 }, func() { toolButton(t, p, "trash-2", "清除已完成").OnClick(m.ClearFinished) })
	})
	toolButton(t, p, "folder-open", "打开下载文件夹").OnClick(func() {
		dir := a.settings.downloadDir()
		os.MkdirAll(dir, 0o755)
		mygo.Shell.OpenPath(dir)
	})
}
