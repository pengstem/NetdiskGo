package app

import (
	"context"
	"path"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// recycleState is the recycle bin page.
type recycleState struct {
	accountList[baidu.Recycled]
	confirm *ui.Signal[bool]
}

func (a *App) loadRecycle() {
	if a.sess != nil {
		a.recycle.load(a, a.sess.client.RecycleList, nil)
	}
}

func (a *App) recyclePage(t *ui.Theme, p *palette) {
	c := ui.Current()
	r := &a.recycle
	if (!r.loaded || a.recycleDirty) && !r.loading {
		a.recycleDirty = false
		a.loadRecycle()
	}
	labels := listLabels{"无法读取回收站", "trash-2", "回收站是空的", "删除的文件会在这里保留一段时间"}
	r.view(a, t, p, labels, a.loadRecycle, func(it baidu.Recycled) int64 { return it.FsID }, func(it baidu.Recycled, index ui.ListRow) {
		now := c.Now()
		i := index.Index()
		row := stripe(ui.Row().Key(it.FsID).Style(s.Height(44), s.Padding(0, 10, 0, 10), s.Gap(10), s.Align(s.Center)), p, i)
		row.Children(func() {
			a.fileIcon(t, p, &it.File, 28)
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(1)).Children(func() {
				wholeOnHover(ui.Text(it.Name).TruncateMiddle().Style(s.SingleLine(true)), it.Name)
				detail := humanTime(it.Mtime, now)
				if it.Path != "" {
					detail = "原位置：" + dirLabel(path.Dir(it.Path)) + " · " + detail
				}
				figure(detail).TruncateMiddle().Style(captionText, s.TextColor(t.TextMuted)).TooltipTruncated()
			})
			if it.LeftDays >= 0 {
				days := itoa(it.LeftDays) + " 天后清除"
				if it.LeftDays <= 3 {
					chip(days, t.Warning)
				} else {
					figure(days).Style(detailText, s.TextColor(t.TextMuted))
				}
			}
			ui.Show(func() bool { a.revision.Get(); return r.busy[it.FsID] }, func() { ui.Spinner().Label("处理中") }, func() {
				iconButton(t, p, "rotate-ccw", "还原").OnClick(func() {
					a.recycleAct(it, false)
				})
				del := iconButton(t, p, "x", "彻底删除")
				del.Style(s.Hover(s.TextColor(t.Danger)))
				del.OnClick(func() {
					a.recycleAct(it, true)
				})
			})
		})
	})
	if r.confirm == nil {
		r.confirm = ui.NewSignal(false)
	}
	ui.Dialog(r.confirm, func(_ ui.Element) {
		dialogTitle(t, "清空回收站？", "")
		ui.Text("其中的 "+itoa(len(r.items))+"\u00a0项会被彻底删除，无法恢复。").Style(messageText, s.TextColor(t.TextMuted))
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			pill(t, p, "", "取消", false).OnClick(func() {
				r.confirm.Set(false)
			})
			b := pill(t, p, "", "清空", true).Style(s.Background(t.Danger))
			b.OnClick(func() {
				r.confirm.Set(false)
				a.emptyRecycle()
			})
		})
	})
}

// recycleAct restores an item, or deletes it for good.
func (a *App) recycleAct(it baidu.Recycled, purge bool) {
	r := &a.recycle
	cmd := a.sess.client.Restore
	if purge {
		cmd = a.sess.client.Purge
	}
	r.act(a, it.FsID, func(ctx context.Context) error {
		return cmd(ctx, []int64{it.FsID})
	}, func() {
		r.version++
		r.items = slices.DeleteFunc(r.items, func(x baidu.Recycled) bool { return x.FsID == it.FsID })
		if purge {
			a.toast("已彻底删除「"+it.Name+"」", "success")
		} else {
			a.toast("已还原「"+it.Name+"」", "success")
			if it.Path != "" {
				a.reload(path.Dir(it.Path))
			} else {
				a.reload(a.lastDir)
			}
		}
	})
}

func (a *App) emptyRecycle() {
	r := &a.recycle
	r.act(a, 0, a.sess.client.EmptyRecycle, func() {
		r.version++
		r.items = nil
		a.toast("回收站已清空", "success")
	})
}

// recycleToolbar is the title bar's controls on the recycle bin.
func (a *App) recycleToolbar(t *ui.Theme, p *palette) {
	a.refreshButton(t, p, func() bool { return a.recycle.loading }, a.loadRecycle)
	ui.Show(func() bool { a.revision.Get(); return len(a.recycle.items) > 0 }, func() {
		pill(t, p, "trash-2", "清空回收站", false).OnClick(func() {
			a.recycle.confirm.Set(true)
		})
	})
}
