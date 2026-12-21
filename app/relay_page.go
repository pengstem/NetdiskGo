package app

import (
	"path"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

func (a *App) relayPage(t *ui.Theme, p *palette) {
	r := a.relay
	if r == nil {
		r = a.newRelay()
	}
	if r.dst == nil {
		other := quark.Provider
		if r.src.provider == other {
			other = ""
		}
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(14), s.Align(s.Center), s.Margin(0, 0, 8, 0)).Children(func() {
				ui.Text(providerName(r.src.provider)).Style(s.FontWeight(600))
				ui.Icon(icon("arrow-right")).Style(s.FontSize(20), s.TextColor(p.Faint))
				ui.Text(providerName(other)).Style(s.FontWeight(600))
			})
			ui.Text("连接"+providerName(other)).Style(s.FontWeight(600), s.FontSize(20))
			ui.Text("登录后，就能在百度网盘和夸克网盘之间双向传输文件。").Style(s.TextColor(t.TextMuted))
			if a.store != nil {
				pill(t, p, "plus", "添加"+providerName(other)+"账号", true).Style(s.Margin(10, 0, 0, 0), s.Height(34)).OnClick(func() { a.leaveAccount(false); a.login.provider = other })
			} else {
				ui.Text("无法保存账号，请检查应用数据目录。").Style(s.TextColor(t.Danger))
			}
			pill(t, p, "share-2", "同平台分享，前往我的文件", false).OnClick(func() { a.router.Push(filesRoute(r.src.dir)) })
		})
		return
	}
	ui.Column().Style(s.Grow(1)).Children(func() {
		a.relayTasks(t, p, r)
		ui.Divider()
		a.relayForm(t, p, r)
	})
}

func (a *App) relayForm(t *ui.Theme, p *palette, r *relayState) {
	ui.Column().Style(s.Padding(14, 20, 16, 20), s.Gap(10), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("新增传输任务").Style(s.FontWeight(600), s.FontSize(14))
			iconButton(t, p, "arrow-up-down", "交换方向").OnClick(func() {
				r.src, r.dst = r.dst, r.src
				r.files, r.from, r.to = nil, "", ""
				a.refresh()
			})
			ui.Spacer()
			pill(t, p, "plus", "添加任务", true).Disabled(func() bool { a.revision.Get(); return r.to == "" || len(r.files) == 0 }).OnClick(func() { a.enqueueRelay(r) })
		})
		group(p).Style(s.Padding(2, 12)).Children(func() {
			for _, source := range []bool{true, false} {
				if !source {
					ui.Divider()
				}
				label := "保存到"
				if source {
					label = "来源"
				}
				ui.Row().Style(s.Height(46), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text(label).Style(s.Width(42), s.TextColor(t.TextMuted))
					ui.DynamicOn(func() *relayDisk {
						a.revision.Get()
						if source {
							return r.src
						}
						return r.dst
					}, func(d *relayDisk) {
						b := ui.ButtonBase().Label(label+"账号").Style(s.Width(190), s.Height(30), s.Padding(0, 4), s.Gap(5), s.Align(s.Center), s.Radius(6), s.Hover(s.Background(p.Hover)))
						b.Children(func() {
							ui.Icon(icon("hard-drive")).Style(s.FontSize(15), s.TextColor(providerColor(d.provider)))
							ui.Text(providerName(d.provider)).Style(s.FontWeight(500), s.SingleLine(true), s.NoShrink(true))
							wholeOnHover(ui.Text(d.name).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.FontSize(12), s.TextColor(t.TextMuted)), d.name)
							ui.Icon(icon("chevrons-up-down")).Style(s.FontSize(11), s.TextColor(t.TextMuted))
						})
						menuButton(b, func(m *ui.Menu) {
							for _, other := range r.disks {
								if other.provider != d.provider {
									continue
								}
								m.Item(other.name).Radio(other == d).OnClick(func() {
									if other == d {
										return
									}
									if source {
										r.src = other
										r.from = ""
										r.files = nil
									} else {
										r.dst = other
									}
									r.to = ""
									a.refresh()
								})
							}
							if !a.fake && r.cancel == nil {
								m.Item("添加" + providerName(d.provider) + "账号").OnClick(func() { a.leaveAccount(false); a.login.provider = d.provider })
							}
						})
					})
					ui.Box().Style(s.Width(1), s.Height(16), s.Background(p.Hairline))
					b := ui.ButtonBase().Label("选择"+label).Style(s.Grow(1), s.Basis(0), s.Height(32), s.Align(s.Center), s.Radius(6), s.Gap(8), s.Padding(0, 8), s.Hover(s.Background(p.Hover))).Disabled(func() bool { a.revision.Get(); return !source && len(r.files) == 0 })
					b.Children(func() {
						ui.Text(func() string {
							a.revision.Get()
							if source {
								if len(r.files) == 0 {
									return "选择文件或文件夹"
								}
								return relaySourceName(r.from, r.files)
							}
							if r.to == "" {
								return "选择目标文件夹"
							}
							return relayPath(r.to)
						}).Style(s.Grow(1), s.Shrink(1), s.SingleLine(true), s.Dynamic(func() s.Attr {
							a.revision.Get()
							if !source && len(r.files) == 0 {
								return s.TextColor(t.TextMuted)
							}
							if source && len(r.files) == 0 || !source && r.to == "" {
								return s.TextColor(t.Accent)
							}
							return s.TextColor(t.Text)
						})).TooltipTruncated()
						ui.Icon(icon("chevron-right")).Style(s.FontSize(13), s.TextColor(p.Faint))
					})
					b.OnClick(func() { a.pickRelay(r, source) })
				})
			}
		})
	})
}

func relayPath(dir string) string {
	if dir == "/" {
		return "我的文件"
	}
	return dir
}

func relaySourceName(dir string, files []baidu.File) string {
	if len(files) == 1 {
		return files[0].Path
	}
	return relayPath(dir) + " 中的 " + itoa(len(files)) + " 项"
}

func (a *App) pickRelay(r *relayState, source bool) {
	d := r.dst
	if source {
		d = r.src
	}
	r.picking = d
	a.readRelay(r, d, d.dir)
	if source && r.from == d.dir {
		for _, f := range r.files {
			r.selected[f.Path] = true
		}
	}
	kind := dlgRelay
	if !source {
		kind = dlgRelayDest
	}
	a.ask(kind, d.dir, nil)
}

func (a *App) relayDialog(t *ui.Theme, p *palette) {
	r := a.relay
	d := r.picking
	source := d == r.src
	title, submit := "选择目标文件夹", "保存到这里"
	if source {
		title, submit = "选择文件或文件夹", "下一步"
	}
	dialogTitle(t, title, providerName(d.provider)+" · "+d.name)
	ui.Column().Style(s.Height(290), s.BorderWidth(1), s.BorderColor(p.Hairline), s.Radius(10), s.Overflow(s.Clip)).Children(func() {
		type loc struct {
			dir     string
			loading bool
		}
		ui.DynamicOn(func() loc { a.revision.Get(); return loc{d.dir, d.loading} }, func(loc) { a.relayPane(t, p, r, d, source) })
	})
	a.dialogButtons(t, p, submit, func() bool { a.revision.Get(); return d.loading || d.problem != "" || source && len(r.selected) == 0 }, func() {
		if source {
			var files []baidu.File
			for _, f := range d.items {
				if r.selected[f.Path] {
					files = append(files, f)
				}
			}
			if len(files) == 0 {
				return
			}
			r.files, r.from, r.to = files, d.dir, ""
			a.pickRelay(r, false)
		} else {
			r.to = d.dir
			a.dlg.open = false
			a.refresh()
		}
	})
}

func (a *App) relayPane(t *ui.Theme, p *palette, r *relayState, d *relayDisk, source bool) {
	label := "保存到"
	if source {
		label = "分享自"
	}
	ui.Row().Style(s.Align(s.Center), s.Height(40), s.Padding(0, 12), s.Gap(6), s.Background(p.Group)).Children(func() {
		iconButton(t, p, "chevron-left", label+"上一级").Disabled(d.dir == "/" || d.loading).OnClick(func() { a.readRelay(r, d, path.Dir(d.dir)) })
		ui.Text(label).Style(s.TextColor(t.TextMuted), s.FontSize(12))
		dir := d.dir
		if dir == "/" {
			dir = "我的文件"
		}
		wholeOnHover(ui.Text(dir).Style(s.SingleLine(true), s.Grow(1), s.Shrink(1), s.FontSize(12), s.FontWeight(600)), dir)
		iconButton(t, p, "refresh-cw", "刷新"+label+"目录").Disabled(d.loading).OnClick(func() { a.readRelay(r, d, d.dir) })
	})
	ui.Divider()
	switch {
	case d.problem != "":
		shareProblem(t, p, d.problem, func() { a.readRelay(r, d, d.dir) })
	case d.loading || len(d.items) == 0 || !source && !slices.ContainsFunc(d.items, func(f baidu.File) bool { return f.IsDir }):
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			if d.loading {
				ui.Spinner().Label("加载中")
			} else {
				ui.Icon(icon("folder-open")).Style(s.TextColor(p.Faint), s.FontSize(28), s.Margin(0, 0, 8, 0))
				ui.Text("没有可选的子项").Style(s.TextColor(t.TextMuted))
			}
		})
	default:
		items := d.items
		if !source {
			items = foldersOnly(items)
		}
		ui.List(items, func(f baidu.File) int64 { return f.FsID }, func(f baidu.File, _ ui.ListRow) {
			toggle := func() {
				if r.selected[f.Path] {
					delete(r.selected, f.Path)
				} else {
					r.selected[f.Path] = true
				}

				a.refresh()
			}
			row := ui.ButtonBase().Key(f.Path).Label(label+" "+f.Name).Style(s.Height(32), s.Align(s.Center), s.Gap(8), s.Padding(0, 8), s.Radius(7), s.Hover(s.Background(p.Hover))).Disabled(func() bool { return !source && !f.IsDir })
			if source {
				row.Style(s.Dynamic(func() s.Attr {
					a.revision.Get()
					if r.selected[f.Path] {
						return s.Of(s.Background(t.Accent.Alpha(.10)), s.Hover(s.Background(t.Accent.Alpha(.14))))
					}
					return s.Of()
				}))
			}
			row.Children(func() {
				if source {
					ui.ButtonBase().Label("选择「"+f.Name+"」").Style(s.Width(20), s.Height(24), s.Justify(s.Center), s.Align(s.Center)).OnClick(toggle).Children(func() {
						ui.DynamicOn(func() bool { a.revision.Get(); return r.selected[f.Path] }, func(checked bool) {
							if checked {
								ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.Background(t.Accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Icon(icon("check")).Style(s.FontSize(12), s.TextColor(t.AccentText)) })
							} else {
								ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.BorderWidth(1.25), s.BorderColor(p.Faint.Alpha(.65)))
							}
						})
					})
				}
				look := kindOf(&f).look(p)
				if f.IsDir {
					folderGlyph(p, 23)
				} else {
					ui.Icon(icon(look.icon)).Style(s.FontSize(18), s.TextColor(look.color), s.Width(23))
				}
				wholeOnHover(ui.Text(f.Name).Style(s.SingleLine(true), s.Shrink(1), s.Grow(1)), f.Name)
				if f.IsDir {
					ui.Icon(icon("chevron-right")).Style(s.FontSize(13), s.TextColor(p.Faint))
				} else {
					figure(humanSize(f.Size)).Style(s.FontSize(11), s.TextColor(t.TextMuted))
				}
			})
			row.OnClick(func() {
				if f.IsDir {

					a.readRelay(r, d, f.Path)
				} else if source {
					toggle()
				}
			})
		}).RowHeight(32).Style(s.Grow(1), s.Padding(6, 10))
	}
}
