package app

import (
	"context"
	"path"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// dialogKind is what the open dialog asks.
type dialogKind int

const (
	dlgNone dialogKind = iota
	dlgMove
	dlgCopy
	dlgShare
	dlgSaveLink
	dlgOffline
	dlgInfo
	dlgConflict
	dlgAutoSelf
	dlgRelay
	dlgRelayDest
	dlgAgentClients
	dlgAgentHistory
)

// dialog is the dialog over the window, if any.
type dialog struct {
	fastChoice func(bool)
	kind       dialogKind
	open       bool
	files      []baidu.File
	dir        string // the folder it acts in
	busy       bool
	err        string

	picker picker // the destination of a move or copy
	clash  *clash // the names a destination already has
}

// chosen returns the files chosen in a listing, the row under the pointer
// when it was right-clicked outside the choice included.
func (l *listing) chosen() []baidu.File {
	var out []baidu.File
	for _, f := range l.files {
		if f.FsID >= 0 && l.sel.Has(f.FsID) {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) ask(kind dialogKind, dir string, files []baidu.File) {
	defer a.refresh()
	a.dlg = dialog{kind: kind, open: true, dir: dir, files: files}
	switch kind {
	case dlgMove, dlgCopy:
		a.dlg.picker = picker{dir: dir}
	}
}

// run does an operation on the netdisk, then reloads the folders it
// changed and says how it went.
func (a *App) run(op func(ctx context.Context, c diskClient) error, dirs []string, done string, after func()) {
	s := a.sess
	if s == nil {
		return
	}
	a.dlg.busy, a.dlg.err = true, ""
	a.refresh()
	go func() {
		err := op(context.Background(), s.client)
		a.updateFor(s.client, func() {
			a.dlg.busy = false
			if err != nil {
				a.dlg.err = err.Error()
				if !a.dlg.open {
					a.toast(err.Error(), "error")
				}
				return
			}
			a.dlg.open = false
			for _, d := range dirs {
				a.reload(d)
			}
			if after != nil {
				after()
			}
			if done != "" {
				a.toast(done, "success")
			}
		})
	}()
}

func paths(files []baidu.File) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

func countLabel(prefix string, files []baidu.File) string {
	if len(files) == 1 {
		return prefix + "「" + files[0].Name + "」"
	}
	if prefix != "" {
		prefix += " "
	}
	return prefix + itoa(len(files)) + "\u00a0项"
}

// remove moves files to the recycle bin and offers undo in a toast.
// Keep it separate from a.run so it cannot close a newer dialog.
func (a *App) remove(dir string, files []baidu.File) {
	s := a.sess
	if s == nil || len(files) == 0 || a.readOnly() {
		return
	}
	ids := baidu.FileIDs(files)
	if l := a.listings[dir]; l != nil {
		l.sel.Clear()
	}
	go func() {
		err := s.client.Delete(context.Background(), paths(files))
		a.updateFor(s.client, func() {
			a.reload(dir)
			if err != nil {
				a.toast(err.Error(), "error")
				return
			}
			a.pendingToasts = append(a.pendingToasts, ui.Toast{
				Title: countLabel("已将", files) + "移到回收站", Type: "success", Action: "撤销", Timeout: undoToast,
				OnAction: func() {
					if a.sess != s {
						return
					}
					a.run(func(ctx context.Context, c diskClient) error { return c.Restore(ctx, ids) }, []string{dir}, "已还原", nil)
				},
			})
			a.recycleDirty = true
		})
	}()
}

// dialogs builds the dialog open, if any.
func (a *App) dialogs(t *ui.Theme, p *palette) {
	d := &a.dlg
	if !d.open || d.kind == dlgNone {
		return
	}
	open := ui.NewSignal(true)
	ui.Watch(open.Get, func(shown, _ bool) {
		if shown {
			return
		}
		if d.busy {
			open.Set(true)
			return
		}
		d.open = false
		a.refresh()
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(p.Scrim))
		width := float32(420)
		if d.kind == dlgSaveLink {
			width = 480
		}
		panel.Style(style.Width(width), style.Padding(20), style.Gap(14), style.Radius(14), style.Background(p.Card), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{Y: 16, Blur: 40, Spread: -12, Color: p.Shadow}), popIn)
		switch d.kind {
		case dlgMove, dlgCopy:
			a.pickerDialog(t, p)
		case dlgShare:
			a.shareDialog(t, p)
		case dlgSaveLink:
			a.saveLinkDialog(t, p)
		case dlgOffline:
			a.offlineDialog(t, p)
		case dlgInfo:
			a.infoDialog(t, p)
		case dlgAutoSelf:
			a.autoSelfDialog(t, p)
		case dlgRelay, dlgRelayDest:
			a.relayDialog(t, p)
		case dlgAgentClients, dlgAgentHistory:
			a.agentDialog(t, p)
		case dlgConflict:
			a.conflictDialog(t, p)
		}
	})
}

func dirLabel(dir string) string {
	if dir == "/" {
		return "我的文件"
	}
	return path.Base(dir)
}

func dialogTitle(t *ui.Theme, title, detail string) {
	ui.Column().Style(style.Gap(4)).Children(func() {
		ui.Text(title).Style(dialogHeading, style.MaxLines(2), style.FontFeatures("tnum")).TruncateMiddle().TooltipTruncated()
		if detail != "" {
			ui.Text(detail).Style(messageText, style.TextColor(t.TextMuted), style.FontFeatures("tnum"), style.MaxLines(2)).TruncateMiddle().TooltipTruncated()
		}
	})
}

func (a *App) dialogError(t *ui.Theme) {
	ui.DynamicOn(func() string { a.revision.Get(); return a.dlg.err }, func(err string) {
		if err != "" {
			ui.Text(err).Style(messageText, style.TextColor(t.Danger), rowEnter)
		}
	})
}

func (a *App) dialogBusy() bool { a.revision.Get(); return a.dlg.busy }

func (a *App) cancelDialog() {
	a.dlg.open = false
	a.refresh()
}

// dialogButtons keeps the field and the main button mounted as validation
// changes, so typing never loses focus.
func (a *App) dialogButtons(t *ui.Theme, p *palette, label string, disabled func() bool, submit func()) {
	a.dialogError(t)
	ui.Row().Style(style.Gap(8), style.Justify(style.End), style.MarginTop(4)).Children(func() {
		pill(t, p, "", "取消", false).Disabled(a.dialogBusy).OnClick(a.cancelDialog)
		b := pill(t, p, "", label, true).Disabled(func() bool { return a.dialogBusy() || disabled() })
		if a.dlg.kind == dlgMove || a.dlg.kind == dlgCopy || a.dlg.kind == dlgShare {
			b.AutoFocus()
		}
		b.Children(func() {
			ui.Show(a.dialogBusy, func() {
				ui.Spinner().Style(style.TextColor(t.AccentText))
			})
		})
		b.OnClick(submit)
	})
}

// fileActions registers the page's keys once. Look up the selection at
// the time of the shortcut, even when a row was just chosen.
func (a *App) fileActions(l *listing) {
	c := ui.Current()
	ui.Show(func() bool {
		a.revision.Get()
		return a.sms == nil && !a.dlg.open && a.pv == nil && a.renaming == nil && a.creating == nil && a.currentDir() == l.dir
	}, func() {
		if l.dir != "/" {
			up := func() { a.router.Push(filesRoute(path.Dir(l.dir))) }
			ui.Shortcut(ui.Alt, ui.KeyUp, up)
			ui.Shortcut(ui.Cmd, ui.KeyUp, up)
		}
		if !a.readOnly() {
			ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyN, func() { a.newFolder(l, ui.Rect{}) })
			ui.Shortcut(ui.Cmd, ui.KeyV, func() {
				if text := c.Clipboard().Text(); len(text) < 4096 {
					if link, pwd, ok := a.parseLink(text); ok {
						a.seenShare(link, pwd)
						a.openLink(text, false)
					} else if hint := a.otherShareHint(text); hint != "" {
						a.toast(hint, "info")
					}
				}
			})
		}
		ui.Shortcut(ui.Cmd, ui.KeyR, func() { a.reload(l.dir) })
		ui.Shortcut(ui.Cmd, ui.Key1, func() { a.gridView = false; a.refresh() })
		ui.Shortcut(ui.Cmd, ui.Key2, func() { a.gridView = true; a.refresh() })
		ui.Show(func() bool { return l.sel.Len() > 0 }, func() {
			ui.Shortcut(0, ui.KeySpace, func() {
				if files := l.chosen(); len(files) == 1 && !files[0].IsDir {
					a.open(files[0])
					a.refresh()
				}
			})
			ui.Shortcut(ui.Cmd, ui.KeyDown, func() {
				if files := l.chosen(); len(files) == 1 {
					a.open(files[0])
					a.refresh()
				}
			})
			if !a.readOnly() {
				ui.Shortcut(0, ui.KeyF2, func() {
					if files := l.chosen(); len(files) == 1 {
						a.rename(l, files[0])
						a.refresh()
					}
				})
				remove := func() { a.remove(l.dir, l.chosen()); a.refresh() }
				ui.Shortcut(0, ui.KeyDelete, remove)
				ui.Shortcut(ui.Cmd, ui.KeyBackspace, remove)
			}
			ui.Shortcut(ui.Cmd, ui.KeyI, func() { a.showInfo(l.dir, l.chosen()) })
			ui.Shortcut(0, ui.KeyEscape, func() { l.sel.Clear() })
		})
	})
}

// On narrow pages the selection bar keeps only the icons. Animate the
// space for each label explicitly, including during a window resize.
const selBarLabels = 660

func (a *App) selectionBar(t *ui.Theme, p *palette, l *listing, page ui.Element) {
	size := page.Size()
	ui.Show(func() bool { return l.sel.Len() > 0 }, func() {
		labels := func() bool { w := size.Get().Width; return w == 0 || w >= selBarLabels }
		shown := ui.AnimateTo(func() float32 {
			if labels() {
				return 1
			}
			return 0
		}, ui.Animation{Duration: motionPanel.Duration, Ease: ui.EaseInOut})
		bar := ui.Row().Key("selbar").Style(style.Position(style.Absolute), style.Bottom(40), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Padding(4, 4, 4, 14), style.Gap(2), style.Radius(12), style.Align(style.Center), style.Background(p.Card), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Spread: -10, Color: p.Shadow}), style.Enter(style.Y(8), style.Opacity(0)), style.Exit(style.Opacity(0)), ui.Animate(&ui.Transition{Animation: motionFade}))
		bar.Children(func() {
			ui.Text(func() string { return "已选 " + itoa(l.sel.Len()) + " 项" }).Style(style.FontWeight(500), style.MarginRight(10), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			action := func(ic, label string, run func([]baidu.File)) ui.Element {
				b := ui.ButtonBase().Label(label).Style(style.Height(28), style.PaddingX(func() float32 { return 7 + 3*shown.Get() }), style.Radius(7), style.Gap(func() float32 { return 6 * shown.Get() }), style.Align(style.Center), style.NoShrink(true), style.Hover(style.Background(p.Hover)))
				b.Tooltip(func() string {
					if labels() {
						return ""
					}
					return label
				})
				b.Children(func() {
					ui.Icon(icon(ic)).Style(style.FontSize(15))
					w := ui.Current().ShapeText(label, style.FontSize(t.FontSize), 0).Width
					ui.Box().Style(style.Width(func() float32 { return w * shown.Get() }), style.NoShrink(true), style.Overflow(style.Clip), ui.LiveOpacity(shown)).Children(func() {
						ui.Text(label).Style(style.SingleLine(true), style.Width(w), style.NoShrink(true))
					})
				})
				return b.OnClick(func() {
					if files := l.chosen(); len(files) > 0 {
						run(files)
						a.refresh()
					}
				})
			}
			a.dragDownload(action("download", "下载", a.download), l.chosen)
			if !a.readOnly() {
				action("share-2", "分享", a.share)
				action("move", "移动", func(files []baidu.File) { a.ask(dlgMove, l.dir, files) })
				action("copy", "复制", func(files []baidu.File) { a.ask(dlgCopy, l.dir, files) })
				ui.Show(func() bool { return l.sel.Len() == 1 }, func() { action("pencil", "重命名", func(files []baidu.File) { a.rename(l, files[0]) }) })
			}
			action("info", "详情", func(files []baidu.File) { a.showInfo(l.dir, files) })
			if !a.readOnly() {
				action("trash-2", "删除", func(files []baidu.File) { a.remove(l.dir, files) }).Style(style.TextColor(t.Danger), style.Hover(style.Background(t.Danger.Alpha(0.1))))
			}
			ui.Divider().Style(style.Height(20), style.MarginX(4))
			iconButton(t, p, "x", "取消选择").OnClick(func() { l.sel.Clear() })
		})
	})
}
