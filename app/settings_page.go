package app

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

// version is the app's version, which mygo build links in from mygo.json.
// Builds run with go run or mygo dev have none.
func version() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "开发版"
}

// applySettings saves the settings and lets what runs follow them.
func (a *App) applySettings() {
	if err := a.settings.save(); err != nil {
		a.toast("无法保存设置："+err.Error(), "error")
	}
	a.useSettings()
	a.refresh()
}

// useSettings lets what runs follow the settings.
func (a *App) useSettings() {
	if a.agents.dir != nil {
		a.agents.dir.Store(a.settings.downloadDir())
	}
	cfg := a.transferConfig()
	if a.xfer != nil {
		a.xfer.Configure(cfg.Threads, cfg.Parallel, cfg.Upload, cfg.Block)
		a.xfer.SetLimits(int64(a.settings.DownLimit)<<20, int64(a.settings.UpLimit)<<20)
	}
	if a.sess != nil && a.sess.baidu != nil {
		a.sess.baidu.SetHosts(cfg.Hosts)
	}
	if a.stream != nil && a.isQuark() {
		a.stream.SetSlow(a.vip() <= 0)
	}
	remote.Parallel.Store(int32(min(max(cfg.Ahead, 2), 8)))
	if mb := a.settings.PreviewMB; mb > 0 {
		imageLimit = int64(mb) << 20
		textLimit = int64(min(mb, 64)) << 20
		pdfLimit = int64(max(mb, 200)) << 20
	}
}

type tuneViewKey struct {
	open, busy bool
	stage, err string
	record     *tuneRecord
	vip        int
	manual     bool
	dir        string
}

func (a *App) settingsPage(t *ui.Theme, p *palette) {
	c := ui.Current()
	s := &a.settings
	ui.ScrollView().Style(style.Grow(1)).Style(style.Padding(12, 24, 40, 24)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(600), style.Margin(0, style.AutoMargin), style.Gap(24)).Children(func() {
			ui.DynamicOn(a.profileSnapshot, func(session) { a.accountSection(t, p) })
			section(t, p, "通用", func() {
				settingSwitch(t, p, "启动时恢复上次打开的文件夹", "", s.RestoreLastDir, func(on bool) {
					s.RestoreLastDir = on
					if !on {
						s.LastDir = nil
					}
					a.applySettings()
				})
				a.traySetting(t, p)
			})
			ui.DynamicOn(func() tuneViewKey {
				a.revision.Get()
				return tuneViewKey{a.tuneOpen, a.tuning, a.tuneStage, a.tuneErr, a.tuneRecord(), a.vip(), s.Manual, s.DownloadDir}
			}, func(_ tuneViewKey) { a.tuneSection(t, p) })
			a.shortcutSettings(t, p)
			ui.DynamicOn(func() playerSettings { a.revision.Get(); return s.playerSettings }, func(playerSettings) {
				section(t, p, "预览", func() {
					if s.PreviewMB == 0 {
						s.PreviewMB = 50
					}
					settingRow(t, p, "内存预览上限", "MB", "更大的图片、文档会先下载再打开", func() {
						numberChoice(t, p, &s.PreviewMB, []int{20, 50, 100, 200, 500, 1000, 2000}, "", "内存预览上限", a.applySettings)
					})
					a.playerRows(t, p)
				})
			})
			if !a.isWebDAV() {
				a.agentSettings(t, p)
			}
			section(t, p, "关于", func() {
				settingRow(t, p, "NetdiskGo", "", version()+" · 百度网盘、夸克网盘与 WebDAV 客户端", func() {
					if a.CheckForUpdates != nil {
						pill(t, p, "", "检查更新…", false).OnClick(a.CheckForUpdates)
					}
					pill(t, p, "external-link", "项目主页", false).OnClick(func() {
						c.OpenURL("https://github.com/pengstem/NetdiskGo")
					})
				})
			})
		})
	})
}

// section is a group of settings under its title: a rounded gray panel,
// its rows parted by lines inset from its edges, as System Settings'.
func section(t *ui.Theme, p *palette, title string, rows func()) {
	ui.Column().Style(style.Gap(8)).Style(rowEnter).Children(func() {
		ui.Text(title).Style(labelText, style.FontWeight(600), style.Padding(0, 6, 0, 6))
		group(p).Style(style.Padding(0, 12, 0, 12)).Dividers(style.Rule{Width: 1, Color: p.Hairline}).Children(rows)
	})
}

// settingRow is one setting: what it is, in what unit when it is a number,
// with a line more under it when needed, and its control at the end.
func settingRow(t *ui.Theme, p *palette, title, unit, detail string, control func()) ui.Element {
	height := float32(48)
	if detail != "" {
		height = 54
	}
	return ui.Row().Style(style.MinHeight(height), style.Padding(8, 0), style.Gap(12), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(4)).Children(func() {
			ui.Row().Style(style.Gap(5), style.Align(style.Baseline)).Children(func() {
				ui.Text(title).Style(labelText, style.SingleLine(true), style.Shrink(1)).TruncateMiddle().TooltipTruncated()
				if unit != "" {
					ui.Text(unit).Style(detailText, style.TextColor(t.TextMuted), style.SingleLine(true))
				}
			})
			if detail != "" {
				figure(detail).TruncateMiddle().Style(detailText, style.TextColor(t.TextMuted)).TooltipTruncated().TooltipAtPointer(style.Horizontal)
			}
		})
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(control)
	})
}

func settingSwitch(t *ui.Theme, p *palette, name, detail string, enabled bool, change func(bool)) {
	settingRow(t, p, name, "", detail, func() {
		on := ui.NewSignal(enabled)
		ui.Switch(on, "").Label(name).OnChange(func() { change(on.Peek()) })
	})
}

func (a *App) pickDownloadDir() {
	win, dir := a.win, a.settings.downloadDir()
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: "选择下载位置", Directory: true, CreateDirectories: true, DefaultPath: dir})
		if err != nil || len(dirs) == 0 {
			return
		}
		a.update(func() {
			a.settings.DownloadDir = dirs[0]
			a.applySettings()
		})
	}()
}

// accountSection is who is signed in, their membership and how full
// their netdisk is.
func (a *App) accountSection(t *ui.Theme, p *palette) {
	sess := a.sess
	if sess == nil || sess.user == nil {
		return
	}
	u := sess.user
	section(t, p, "账户", func() {
		ui.Row().Style(style.MinHeight(64), style.Padding(12, 0), style.Gap(12), style.Align(style.Center)).Children(func() {
			avatar(t, sess, 40)
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(3)).Children(func() {
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Text(u.Name).Style(dialogHeading, style.SingleLine(true), style.Shrink(1))
					if l := u.VIPLabel(); l != "" {
						chip(l, p.VIP)
					}
				})
				detail := ""
				switch {
				case a.isWebDAV():
					detail = "WebDAV · 只读连接"
					if d, ok := sess.client.(*webdavDrive); ok {
						detail = "WebDAV · 只读 · " + d.address()
					}
				case a.isQuark():
					detail = "夸克网盘"
					switch {
					case u.VIP == 0:
						detail += " · 普通用户"
					case u.VIP < 0:
						detail += " · 会员状态未知"
					case !u.VIPUntil.IsZero():
						detail += " · 会员至 " + u.VIPUntil.Format("2006 年 1 月 2 日 15:04")
					}
				case u.VIP > 0 && !u.VIPUntil.IsZero():
					detail = "会员至 " + u.VIPUntil.Format("2006 年 1 月 2 日")
				case u.VIP == 0:
					detail = "普通用户，下载限速"
				}
				if detail != "" {
					figure(detail).Style(detailText, style.TextColor(t.TextMuted))
				}
			})
			label := "退出登录"
			if a.isWebDAV() {
				label = "断开连接"
			}
			b := pill(t, p, "log-out", label, false).Style(style.TextColor(t.Danger))
			b.OnClick(a.signOut)
		})
		if q := sess.quota; q.Total > 0 {
			frac := float32(q.Used) / float32(q.Total)
			detail := "已用 " + humanSize(q.Used) + "，共 " + humanSize(q.Total)
			if q.Used > q.Total {
				detail += "，超出 " + humanSize(q.Used-q.Total)
			}
			settingRow(t, p, "网盘空间", "", detail, func() {
				fill := t.Accent
				if frac > 0.9 {
					fill = t.Danger
				}
				bar := ui.Box().Style(style.Width(140), style.Height(6), style.Radius(3), style.Background(p.Hairline))
				bar.Draw(func(pt *ui.Painter, r ui.Rect) {
					if w := r.W * min(frac, 1); w > 0 {
						pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(w, r.H), H: r.H}, fill, r.H/2)
					}
				})
				figure(itoa(int(math.Round(float64(frac)*100)))+"%").Style(detailText, style.TextColor(t.TextMuted), style.Width(34), style.TextAlign(style.End))
			})
		}
	})
}
