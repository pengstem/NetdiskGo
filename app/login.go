package app

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/migrate"
	"github.com/pengstem/NetdiskGo/internal/quark"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

// loginState is the sign-in screen.
type loginState struct {
	provider string
	page     int
	tab      int // 0 QR code, 1 cookie, 2 saved accounts

	qr       *ui.Bitmap
	qrState  baidu.QRState
	qrErr    string
	qrCancel context.CancelFunc

	cookie string
	busy   bool
	err    string

	davURL       string
	davRoot      string
	davUser      string
	davPass      string
	davAllowHTTP bool

	others  []migrate.Account // accounts other clients are signed in with
	checked bool
}

func (l *loginState) stopQR() {
	if l.qrCancel != nil {
		l.qrCancel()
		l.qrCancel = nil
	}
	l.qr = nil
}

// The QR request owns its callbacks. Cancelling it also invalidates updates
// already queued when the user changes tabs, providers or accounts.
func (a *App) startQR() {
	l := &a.login
	if l.provider == webdavProvider {
		return
	}
	l.stopQR()
	ctx, cancel := context.WithCancel(context.Background())
	l.qrCancel, l.qrErr, l.qrState = cancel, "", baidu.QRWaiting
	update := func(fn func()) {
		a.update(func() {
			if ctx.Err() == nil && a.phase == phaseLogin {
				fn()
			}
		})
	}
	newQR := baidu.NewQRLogin
	if l.provider == quark.Provider {
		newQR = quark.NewQRLogin
	}
	go func() {
		q, err := newQR(ctx)
		if err != nil {
			update(func() { l.qrErr = err.Error() })
			return
		}
		bmp, decodeErr := ui.DecodeBitmap(q.Image)
		update(func() {
			if decodeErr != nil {
				l.qrErr = "二维码无法显示"
			} else {
				l.qr = bmp.Pixelated()
			}
		})
		for ctx.Err() == nil {
			st, err := q.Poll(ctx)
			if err != nil {
				remote.Wait(ctx, 2*time.Second)
				continue
			}
			update(func() { l.qrState = st })
			switch st {
			case baidu.QRExpired:
				return
			case baidu.QRConfirmed:
				cr, err := q.Finish(ctx)
				update(func() {
					if err != nil {
						l.qrErr, l.qrState = err.Error(), baidu.QRExpired
					} else if !l.busy {
						a.signIn(cr, true)
					}
				})
				return
			}
		}
	}()
}

// loginView is the sign-in screen: the QR code, and links to the other
// ways in. It shows only without a saved session or another client's
// account, or after signing out.
func (a *App) loginView(t *ui.Theme, p *palette) {
	l := &a.login
	if !l.busy && l.tab == 0 && l.provider != webdavProvider && l.qrCancel == nil && l.qrErr == "" {
		a.startQR()
	}
	if l.tab != 0 && l.provider != webdavProvider {
		l.stopQR()
	}

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Background), s.Overflow(s.Clip))
	root.Children(func() {
		// The top drags the window.
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(barHeight())).DragWindow()

		ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Column().Key("login").Style(s.Width(324), s.Gap(12), s.Align(s.Center)).Style(popIn).Children(func() {
				ui.Column().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Image(icon("netdiskgo")).Fit(ui.Contain).Style(s.Width(44), s.Height(44))
					title := "NetdiskGo"
					if l.tab == 2 {
						title = "切换账号"
					}
					ui.Text(title).Style(titleText)
					if l.tab != 2 {
						index := 0
						switch l.provider {
						case quark.Provider:
							index = 1
						case webdavProvider:
							index = 2
						}
						choice := ui.NewSignal(index)
						segmented(t, p, choice, "百度网盘", "夸克网盘", "WebDAV").Disabled(l.busy).Style(s.Width(272))
						ui.Watch(choice.Get, func(i, _ int) {
							if i == index || l.busy {
								return
							}
							l.stopQR()
							next := []string{"", quark.Provider, webdavProvider}[i]
							tab := l.tab
							if next == webdavProvider || l.provider == webdavProvider {
								tab = 0
							}
							*l = loginState{provider: next, tab: tab}
							a.refresh()
						})
					}
				})
				if l.tab == 2 {
					a.accountPicker(t, p)
					return
				}
				switch {
				case l.provider == webdavProvider:
					ui.Column().Key("dav").Style(s.Width(324), s.Gap(10)).Style(popIn).Children(func() {
						a.webdavPanel(t, p)
					})
				case l.tab == 0:
					ui.Column().Key("qr").Style(s.Align(s.Center), s.Gap(14)).Style(popIn).Children(func() {
						a.qrPanel(t, p)
					})
				default:
					ui.Column().Key("cookie"+l.provider).Style(s.Width(324), s.Gap(12)).Style(popIn).Children(func() {
						a.cookiePanel(t, p)
					})
				}
				if l.provider != webdavProvider {
					a.loginLinks(t, p)
				}
				if len(a.accountList()) > 0 {
					pill(t, p, "", "使用已保存的账号", false).Disabled(l.busy).OnClick(func() { l.stopQR(); l.tab, l.err = 2, ""; a.refresh() })
				}
			})
		})
	})
}

// loginLinks are the other ways in, as quiet links on one line.
func (a *App) loginLinks(t *ui.Theme, p *palette) {
	l := &a.login
	if l.provider == "" && !l.checked && !a.fake {
		l.checked = true
		l.others = migrate.Find()
	}
	link := func(label string) ui.Element {
		b := ui.ButtonBase().Label(label).Style(s.Height(24), s.Padding(0, 4, 0, 4), s.Radius(3), s.TextColor(t.Accent)).Disabled(l.busy)
		b.Style(s.Hover(s.TextColor(t.AccentHover)))
		b.Children(func() { ui.Text(label).Style(detailText) })
		return b
	}
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		if len(l.others) > 0 {
			link("迁移" + l.others[0].Label() + "的登录").OnClick(func() {
				l.busy, l.err = true, ""
				go a.migrateNow(l.others)
				a.refresh()
			})
			ui.Text("|").Style(s.TextColor(p.Hairline))
		}
		other := []string{"Cookie 登录", "扫码登录"}[l.tab]
		link(other).OnClick(func() {
			l.tab = 1 - l.tab
			l.err = ""
			a.refresh()
		})
	})
}

func (a *App) qrPanel(t *ui.Theme, p *palette) {
	l := &a.login
	var ic, label, hint string
	switch {
	case l.busy:
		ic, label, hint = "loader-circle", "登录中", "正在登录…"
	case l.qrErr != "" || l.qrState == baidu.QRExpired:
		ic, label, hint = "refresh-cw", "刷新二维码", cmp.Or(l.qrErr, "二维码已过期")
	case l.qrState == baidu.QRScanned:
		ic, label, hint = "circle-check", "已扫描", "已扫描，在手机上确认"
	case l.provider == quark.Provider:
		hint = "请用夸克 App 扫码"
	default:
		hint = "请用百度网盘 App 扫码"
	}
	frame := ui.Box().Style(s.Width(196), s.Height(196), s.Radius(16), s.Padding(14), s.Background(s.Hex("#ffffff")), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(p.Hairline), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 28, Spread: -10, Color: p.Shadow}))
	frame.Children(func() {
		switch {
		case l.qr != nil:
			img := ui.Image(l.qr).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
			if ic != "" {
				img.Style(s.Opacity(.12))
			}
			img.Style(popIn)
		case l.qrErr == "":
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Spinner().Style(s.Width(24), s.Height(24), s.TextColor(s.Hex("#5e5e58"))).Label("加载二维码")
			})
		}
		if ic != "" {
			a.qrOverlay(ic, label)
		}
	})

	ui.Text(hint).Style(messageText, s.TextColor(t.TextMuted), s.TextAlign(s.Center)).
		ContentTransition(ui.ContentTransition{})
	if l.err != "" {
		ui.Text(l.err).Style(messageText, s.TextColor(t.Danger), s.TextAlign(s.Center))
	}
}

// qrOverlay shows what happened to the code over it.
func (a *App) qrOverlay(ic, label string) {
	ui.Column().Key(label).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).
		Style(popIn).Children(func() {
		if ic == "refresh-cw" {
			btn := ui.ButtonBase().Label(label).Style(s.Height(28), s.Padding(0, 12, 0, 12), s.Radius(7), s.Gap(6), s.Align(s.Center), s.Background(lightTheme.Accent), s.TextColor(lightTheme.AccentText))
			btn.Style(s.Hover(s.Background(lightTheme.AccentHover)))
			btn.Children(func() {
				ui.Icon(icon(ic)).Style(s.FontSize(14))
				ui.Text(label).Style(s.FontWeight(500))
			})
			btn.OnClick(func() {
				a.startQR()
				a.refresh()
			})
			return
		}
		i := ui.Icon(icon(ic)).Style(s.FontSize(28), s.TextColor(lightTheme.Success))
		if ic == "loader-circle" {
			spin := ui.Loop(900*time.Millisecond, ui.Linear)
			i.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
		}
		ui.Text(label).Style(s.FontWeight(500), s.TextColor(lightTheme.Text))
	})
}

func (a *App) cookiePanel(t *ui.Theme, p *palette) {
	l := &a.login
	hint, placeholder, parse := "粘贴 pan.baidu.com 的 Cookie，或 BDUSS 与 STOKEN", "BDUSS=…; STOKEN=…", baidu.ParseCredentials
	if l.provider == quark.Provider {
		hint, placeholder, parse = "粘贴 pan.quark.cn 的完整 Cookie", "__puus=…; __kps=…", quark.ParseCredentials
	}
	ui.Text(hint).Style(messageText, s.TextColor(t.TextMuted))
	cookie := ui.NewSignal(l.cookie)
	in := ui.TextArea(cookie).InputMethod(false).OnChange(func() { l.cookie = cookie.Peek() }).Placeholder(placeholder).Lines(4, 6).Style(s.Font("monospace"), detailText).Label("Cookie")
	if l.err != "" {
		in.Error(l.err)
		ui.Text(l.err).Style(messageText, s.TextColor(t.Danger)).Style(rowEnter)
	}
	btn := pill(t, p, "", "登录", true).Disabled(func() bool { return l.busy || cookie.Get() == "" })
	if l.busy {
		btn.Children(func() {
			ui.Spinner().Style(s.TextColor(t.AccentText))
		})
	}
	btn.OnClick(func() {
		defer a.refresh()
		cr, err := parse(l.cookie)
		if err != nil {
			l.err = err.Error()
			return
		}
		a.signIn(cr, true)
	})
	ui.Text("登录凭据加密保存在本机").Style(s.TextColor(t.TextMuted), captionText)
}

// migrateNow signs in with the first of the other clients' accounts that
// still signs in, from the sign-in screen.
func (a *App) migrateNow(accs []migrate.Account) {
	if !a.migrate(accs, "") {
		a.signInFailed(errors.New("其他客户端的登录已失效"), true)
	}
}

func accountLabel(acc savedAccount) string { return providerName(acc.Provider) + " · " + acc.Name }
func providerColor(provider string) s.Color {
	switch provider {
	case quark.Provider:
		return s.Hex("#7055dc")
	case webdavProvider:
		return s.Hex("#0f9d8a")
	}
	return s.Hex("#2478df")
}

func (a *App) selectAccount(acc savedAccount) {
	l := &a.login
	l.tab, l.provider = 2, acc.Provider
	c, err := openSaved(acc)
	if err != nil {
		l.err = err.Error()
		a.refresh()
		return
	}
	l.busy, l.err = true, ""
	go a.signInWith(c, false)
	a.refresh()
}

// connectWebDAV signs in with the WebDAV server typed on the sign-in
// screen.
func (a *App) connectWebDAV() {
	l := &a.login
	if l.busy {
		return
	}
	l.busy, l.err = true, ""
	d, err := newWebDAVDrive(webdavConfig{
		URL: l.davURL, Root: l.davRoot, Username: l.davUser, Password: l.davPass, AllowHTTP: l.davAllowHTTP,
	})
	if err != nil {
		l.busy, l.err = false, err.Error()
		return
	}
	go a.signInWith(d, true)
}

func (a *App) webdavPanel(t *ui.Theme, p *palette) {
	l := &a.login
	field := func(label, visible, placeholder string, value *ui.Signal[string], password bool, update func(string)) {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text(visible).Style(captionText, s.TextColor(t.TextMuted))
			in := ui.TextInput(value)
			in.Placeholder(placeholder).Label(label)
			if password {
				in.Password(true).InputMethod(false)
			}
			in.Style(detailText, s.Height(32), s.Padding(0, 10), s.Radius(8), s.Background(p.Control), s.BorderWidth(0))
			in.OnChange(func() { update(value.Peek()) })
		})
	}
	url := ui.NewSignal(l.davURL)
	root := ui.NewSignal(l.davRoot)
	user := ui.NewSignal(l.davUser)
	pass := ui.NewSignal(l.davPass)
	field("地址", "服务器地址", "https://cloud.example.com/remote.php/dav/files/you/", url, false, func(v string) { l.davURL = strings.TrimSpace(v) })
	field("根目录", "根目录（可留空）", "留空表示服务器根目录", root, false, func(v string) { l.davRoot = strings.TrimSpace(v) })
	field("用户名", "用户名（可留空）", "留空表示匿名访问", user, false, func(v string) { l.davUser = v })
	field("应用密码", "应用密码（或登录密码）", "应用密码或登录密码", pass, true, func(v string) { l.davPass = v })
	allow := ui.NewSignal(l.davAllowHTTP)
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Switch(allow, "").Label("允许明文 HTTP").Disabled(l.busy).OnChange(func() { l.davAllowHTTP = allow.Peek() })
		ui.Text("允许明文 HTTP（不推荐）").Style(detailText, s.TextColor(t.TextMuted))
	})
	if l.err != "" {
		ui.Text(l.err).Style(messageText, s.TextColor(t.Danger), s.TextAlign(s.Center), rowEnter)
	}
	btn := pill(t, p, "", "连接", true).Disabled(func() bool { return l.busy || strings.TrimSpace(url.Get()) == "" })
	if l.busy {
		btn.Children(func() {
			ui.Spinner().Style(s.TextColor(t.AccentText))
		})
	}
	btn.OnClick(func() {
		a.connectWebDAV()
		a.refresh()
	})
	ui.Text("只读连接：可浏览、预览、播放和下载，不能修改服务器上的文件").Style(s.TextColor(t.TextMuted), captionText, s.TextAlign(s.Center))
	ui.Text("登录凭据加密保存在本机").Style(s.TextColor(t.TextMuted), captionText, s.TextAlign(s.Center))
}

func (a *App) accountPicker(t *ui.Theme, p *palette) {
	l := &a.login
	accounts := a.accountList()
	const count = 4
	l.page = min(l.page, max(0, (len(accounts)-1)/count))
	start := l.page * count
	for _, acc := range accounts[start:min(start+count, len(accounts))] {
		ui.Row().Style(s.Width(324), s.Gap(8), s.Align(s.Center)).Children(func() {
			label := accountLabel(acc)
			b := ui.ButtonBase().Label(label).Disabled(l.busy).Style(s.Grow(1), s.Shrink(1), s.Height(38), s.Padding(0, 10), s.Gap(8), s.Justify(s.Start), s.Radius(8), s.Background(p.Control), s.Hover(s.Background(p.Hover)))
			b.Children(func() {
				chip(providerName(acc.Provider), providerColor(acc.Provider)).Style(captionText)
				ui.Text(acc.Name).Style(s.SingleLine(true), s.Shrink(1))
			})
			b.OnClick(func() { a.selectAccount(acc) })
			pill(t, p, "", "移除", false).Disabled(l.busy).OnClick(func() {
				a.saveMu.Lock()
				old := a.accounts
				a.accounts = a.withoutAccount(acc.UK)
				if err := a.writeAccounts(); err != nil {
					a.accounts, l.err = old, err.Error()
				} else {
					l.err = ""
					if len(a.accounts) == 0 {
						l.tab = 0
						a.settings.SkipImport = true
						a.settings.save()
					}
				}
				a.saveMu.Unlock()
				a.refresh()
			})
		})
	}
	if len(accounts) > count {
		ui.Row().Style(s.Gap(8)).Children(func() {
			pill(t, p, "", "上一页", false).Disabled(l.busy || start == 0).OnClick(func() { l.page--; a.refresh() })
			pill(t, p, "", "下一页", false).Disabled(l.busy || start+count >= len(accounts)).OnClick(func() { l.page++; a.refresh() })
		})
	}
	if l.busy {
		ui.Text("正在登录…")
	} else if l.err != "" {
		ui.Text(l.err).Style(messageText, s.TextColor(t.Danger))
	}
	pill(t, p, "", "添加账号", false).Disabled(l.busy).OnClick(func() { l.tab, l.err = 0, ""; a.refresh() })
}
