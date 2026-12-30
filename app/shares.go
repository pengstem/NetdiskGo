package app

import (
	"context"
	"crypto/rand"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// shareForm is the dialog sharing files.
type shareForm struct {
	period  int // 0 one day, 1 seven, 2 thirty, 3 for ever
	pwd     string
	link    string // made
	created bool
}

var sharePeriods = []int{1, 7, 30, 0}

// newPassword makes a share's 4-character password.
func newPassword() string {
	const chars = "abcdefghijkmnpqrstuvwxyz23456789"
	b := make([]byte, 4)
	rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}

// share asks how to share files.
func (a *App) share(files []baidu.File) {
	if len(files) == 0 || a.readOnly() {
		return
	}
	a.shareForm = shareForm{period: 1, pwd: newPassword()}
	a.ask(dlgShare, path.Dir(files[0].Path), files)
}

// Keep the link and code together even in apps that accept only text.
func shareText(link, pwd string) string {
	if pwd == "" {
		return link
	}
	return "链接: " + link + "?pwd=" + pwd + " 提取码: " + pwd
}

// showShareSheet opens the picker. Its return says nothing about whether
// the user sent anything. Leave the dialog and clipboard as they are.
func (a *App) showShareSheet(anchor ui.Rect, opts mygo.ShareOptions) {
	opts.X, opts.Y = float64(anchor.X), float64(anchor.Y)
	opts.Width, opts.Height = float64(anchor.W), float64(anchor.H)
	show, session := a.shareSheet, a.sess
	go func() {
		if err := show(opts); err != nil {
			a.update(func() {
				if a.sess == session {
					msg := "无法打开系统分享，请尝试复制链接"
					if len(opts.Files) != 0 {
						msg = "无法分享，请确认下载的文件仍在原位置"
					}
					a.toast(msg, "error")
				}
			})
		}
	}()
}

func (a *App) shareLink(anchor ui.Rect, text string) {
	a.showShareSheet(anchor, mygo.ShareOptions{Title: "网盘分享链接", Text: text})
}

func (a *App) shareDialog(t *ui.Theme, p *palette) {
	d, f := &a.dlg, &a.shareForm
	ui.DynamicOn(func() bool { a.revision.Get(); return f.created }, func(created bool) {
		if created {
			ui.Column().Key("made").Style(style.Gap(16)).Style(popIn).Children(func() {
				ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
					ui.Icon(icon("circle-check")).Style(style.FontSize(18), style.TextColor(t.Success))
					dialogTitle(t, "分享链接已创建", countLabel("", d.files)+" · "+periodLabel(sharePeriods[f.period]))
				})
				ui.Column().Style(style.Padding(12), style.Gap(8), style.Radius(10), style.Background(p.Group)).Children(func() {
					ui.Text(f.link).Style(detailText).Selectable()
					ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text("提取码").Style(style.TextColor(t.TextMuted))
						ui.Text(f.pwd).Style(style.Font("monospace"), style.FontSize(18), style.FontWeight(600), style.LetterSpacing(4), style.TextColor(t.Accent)).Selectable()
					})
				})
				ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
					pill(t, p, "", "完成", false).OnClick(a.cancelDialog)
					if a.shareSheet != nil {
						b := pill(t, p, "share-2", "系统分享", false)
						b.OnClick(func() { a.shareLink(b.Bounds(), shareText(f.link, f.pwd)) })
					}
					pill(t, p, "copy", "复制链接和提取码", true).AutoFocus().OnClick(func() {
						a.copy(shareText(f.link, f.pwd), "已复制分享链接")
						a.cancelDialog()
					})
				})
			})
			return
		}
		period := ui.NewSignal(f.period)
		password := ui.NewSignal(f.pwd)
		ui.Column().Key("form").Style(style.Gap(16)).Style(popIn).Children(func() {
			dialogTitle(t, countLabel("分享", d.files), "")
			ui.Column().Style(style.Gap(8)).Children(func() {
				ui.Text("有效期").Style(style.TextColor(t.TextMuted), detailText)
				segmented(t, p, period, "1 天", "7 天", "30 天", "永久").Disabled(a.dialogBusy).Style(style.Width(style.Fill))
			})
			ui.Column().Style(style.Gap(8)).Children(func() {
				ui.Text("提取码").Style(style.TextColor(t.TextMuted), detailText)
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					shareCode(password).Disabled(a.dialogBusy)
					iconButton(t, p, "refresh-cw", "换一个").Disabled(a.dialogBusy).OnClick(func() {
						password.Set(newPassword())
					})
					ui.Text("4 位字母或数字").Style(style.TextColor(t.TextMuted), captionText)
				})
			})
			a.dialogButtons(t, p, "创建链接", func() bool {
				return !baidu.ValidShareCode(password.Get())
			}, func() {
				f.period, f.pwd = period.Peek(), password.Peek()
				files, pwd, days := d.files, f.pwd, sharePeriods[f.period]
				s := a.sess
				d.busy, d.err = true, ""
				a.refresh()
				go func() {
					link, err := s.client.CreateShare(context.Background(), paths(files), pwd, days)
					a.updateFor(s.client, func() {
						d.busy = false
						a.sharesDirty = true // a task can finish even when fetching its link fails
						if err != nil {
							d.err = err.Error()
							return
						}
						f.link, f.created = link, true
					})
				}()
			})
		})
	})
}

// shareCode accepts a whole pasted code or individual letters and digits.
// Keep the original case, including for a server-generated password.
func shareCode(code *ui.Signal[string]) ui.Element {
	return ui.OneTimeCodeInput(code).Length(4).Alphanumeric().Autofill(ui.AutofillNone).Label("提取码").Style(style.Width(148), style.Height(36), style.Font("monospace"), style.FontSize(17), style.Gap(5))
}

func periodLabel(days int) string {
	if days == 0 {
		return "永久有效"
	}
	return itoa(days) + " 天有效"
}

// sharesState is the page of the account's shares.
type sharesState = accountList[baidu.Share]

func (a *App) loadShares() {
	if a.sess != nil {
		a.shares.load(a, a.sess.client.Shares, nil)
	}
}

func (a *App) sharesPage(t *ui.Theme, p *palette) {
	c := ui.Current()
	s := &a.shares
	if ((!s.loaded && s.err == "") || a.sharesDirty) && !s.loading {
		a.sharesDirty = false
		a.loadShares()
	}
	labels := listLabels{"无法读取分享", "share-2", "还没有分享", "在文件上右键选择「分享」即可创建链接"}
	s.view(a, t, p, labels, a.loadShares, accountRowHeight, func(it baidu.Share) int64 { return it.ID }, func(it baidu.Share, index ui.ListRow) {
		index.Element().Label(path.Base(it.Path))
		row := stripe(ui.Row().Key(it.ID).Style(style.Height(accountRowHeight), style.Padding(0, 10, 0, 10), style.Gap(10), style.Align(style.Center)), p, index)
		f := baidu.File{Name: path.Base(it.Path), Path: it.Path, IsDir: path.Ext(it.Path) == ""}
		row.Children(func() {
			a.fileIcon(t, p, &f, 28)
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(1)).Children(func() {
				name := f.Name
				if len(it.FsIDs) > 1 {
					name += " 等 " + itoa(len(it.FsIDs)) + " 项"
				}
				wholeOnHover(ui.Text(name).TruncateMiddle().Style(style.SingleLine(true)), name)
				figure(strings.TrimPrefix(it.Link, "https://")+" · "+itoa(it.Views)+" 次浏览").
					Style(captionText, style.TextColor(t.TextMuted))
			})
			// A refresh can keep this row even as the link expires.
			days := ui.NewMemo(func() int {
				a.revision.Get()
				now := c.Now()
				if it.Expired(now) {
					return -1
				}
				if it.Expires <= 0 {
					return 0
				}
				return int(time.Unix(it.Expires, 0).Sub(now)/(24*time.Hour)) + 1
			})
			ui.DynamicOn(days.Get, func(left int) {
				switch left {
				case -1:
					chip("已失效", t.TextMuted)
				case 0:
					chip("永久有效", t.Success)
				default:
					color := t.Success
					if left <= 2 {
						color = t.Warning
					}
					chip(itoa(left)+" 天后过期", color)
				}
			})
			ui.Show(func() bool { a.revision.Get(); return s.busy[it.ID] }, func() { ui.Spinner().Label("处理中") }, func() {
				unavailable := func() bool { return days.Get() < 0 || it.Link == "" }
				if a.shareSheet != nil {
					b := iconButton(t, p, "share-2", "系统分享链接和提取码").Disabled(unavailable)
					b.OnClick(func() {
						// Fetching the password replaces this button with a spinner.
						anchor := b.Bounds()
						a.withShareText(it, func(text string) { a.shareLink(anchor, text) })
					})
				}
				iconButton(t, p, "copy", "复制链接和提取码").Disabled(unavailable).OnClick(func() {
					a.copyShare(it)
				})
				cancel := iconButton(t, p, "x", "取消分享")
				cancel.Style(style.Hover(style.TextColor(t.Danger)))
				cancel.OnClick(func() {
					a.cancelShare(it)
				})
			})
		})
	})
}

func (a *App) copyShare(it baidu.Share) {
	a.withShareText(it, func(text string) { a.copy(text, "已复制分享链接") })
}

func (a *App) withShareText(it baidu.Share, use func(string)) {
	if it.Link == "" {
		a.toast("未获取到有效的分享链接，请刷新后重试", "error")
		return
	}
	c := a.sess.client
	var pwd string
	a.shares.act(a, it.ID, func(ctx context.Context) error {
		var err error
		pwd, err = c.SharePassword(ctx, it.ID)
		return err
	}, func() { use(shareText(it.Link, pwd)) })
}

func (a *App) cancelShare(it baidu.Share) {
	c, s := a.sess.client, &a.shares
	s.act(a, it.ID, func(ctx context.Context) error {
		return c.CancelShares(ctx, []int64{it.ID})
	}, func() {
		s.version++
		s.items = slices.DeleteFunc(s.items, func(x baidu.Share) bool { return x.ID == it.ID })
		a.toast("已取消分享", "success")
	})
}

// sharesToolbar is the title bar's controls on the shares page.
func (a *App) sharesToolbar(t *ui.Theme, p *palette) {
	a.refreshButton(t, p, func() bool { return a.shares.loading }, a.loadShares)
	pill(t, p, "link", "转存链接", true).OnClick(func() {
		a.openLink("", false)
	})
}
