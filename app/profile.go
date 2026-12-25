package app

import (
	"context"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

// Recheck benefits after time away, without polling in the background.
func (a *App) refreshMembership() {
	s := a.sess
	if !a.isQuark() || time.Since(s.lastMemberCheck) < 2*time.Minute {
		return
	}
	s.lastMemberCheck = time.Now()
	go a.loadQuota(s.client)
}

// loadQuota runs off the UI thread. Quark reports membership on the same
// request, including on capacity checks before uploads and copies.
func (a *App) loadQuota(c diskClient) (baidu.Quota, error) {
	ctx := context.Background()
	if q, ok := c.(*quark.Client); ok {
		m, err := q.Membership(ctx)
		if err == nil {
			a.updateFor(c, func() { a.applyMembership(m) })
		}
		return m.Quota, err
	}
	quota, err := c.Quota(ctx)
	if err == nil {
		a.updateFor(c, func() { a.sess.quota = quota })
	}
	return quota, err
}

func (a *App) applyMembership(m quark.Membership) {
	s := a.sess
	s.quota = m.Quota
	if u := s.user; u != nil && (u.VIP != m.VIP || !u.VIPUntil.Equal(m.VIPUntil)) {
		// Profile views compare user pointers. Keep previous snapshots intact.
		next := *u
		next.VIP, next.VIPUntil = m.VIP, m.VIPUntil
		s.user = &next
		if u.VIP != m.VIP {
			a.useSettings()
		}
	}
}

// profile is the foot of the sidebar: who is signed in, their membership
// and how full the netdisk is, opening a menu to sign out, and the gear
// of the settings.
func (a *App) profile(t *ui.Theme, p *palette) {
	s := a.sess
	if s == nil || s.user == nil {
		return
	}
	open := ui.NewSignal(false)
	ui.Row().Style(style.Padding(8, 10, 12, 10)).Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		card := ui.ButtonBase().Label("账户").Style(style.Grow(1), style.Shrink(1), style.Justify(style.Start), style.Align(style.Center), style.Padding(4, 6), style.Radius(6), style.Gap(8))
		card.Style(style.Hover(style.Background(p.Hover)))
		card.Children(func() {
			frame := ui.Box().Style(style.Width(34), style.Height(34), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			if a.vip() == 2 {
				frame.Style(style.Radius(17), style.BorderWidth(2), style.BorderColor(style.Hex("#F6BE26")))
			}
			frame.Children(func() { avatar(t, s, 28) })
			ui.Column().Style(style.Shrink(1), style.Gap(1)).Children(func() {
				ui.Text(s.user.Name).Style(style.FontSize(12), style.FontWeight(600), style.SingleLine(true), style.Shrink(1))
				if q := s.quota; q.Total > 0 {
					figure("已用 "+humanSize(q.Used)+" / "+humanSize(q.Total)).Style(style.FontSize(11), style.TextColor(t.TextMuted))
				}
			})
		})
		card.OnClick(func() {
			open.Set(!open.Peek())
		})
		ui.PopoverBase(card, open, func(panel ui.Element) {
			panel.Style(style.Width(228), style.Padding(5), style.Radius(10), style.Background(p.Card), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{Y: 10, Blur: 30, Spread: -8, Color: p.Shadow}), popIn)

			ui.Row().Style(style.Height(32), style.Padding(0, 8), style.Gap(8), style.Align(style.Center)).Children(func() {
				accountIdentity(t, s.provider, s.user.Name, true)
			})
			if a.isQuark() && s.user.VIP > 0 {
				detail := s.user.VIPLabel()
				if !s.user.VIPUntil.IsZero() {
					detail += " · " + s.user.VIPUntil.Format("2006-01-02 15:04") + " 到期"
				}
				figure(detail).Style(style.Padding(0, 8, 4, 8), style.FontSize(11), style.TextColor(p.VIP))
			}
			if q := s.quota; q.Total > 0 {
				frac := float32(float64(q.Used) / float64(q.Total))
				ui.Column().Style(style.Padding(6, 8, 8, 8)).Style(style.Gap(6)).Children(func() {
					ui.Row().Children(func() {
						ui.Text("网盘空间").Style(style.FontSize(12), style.TextColor(t.TextMuted))
						ui.Spacer()
						figure(itoa(int(frac*100+0.5))+"%").Style(style.FontSize(12), style.FontWeight(600))
					})
					ui.Box().Style(style.Height(4), style.Radius(2), style.Background(p.Control), style.Overflow(style.Clip)).Children(func() {
						ui.Box().Style(style.Height(4), style.Radius(2), style.Background(quotaColor(t, frac)), style.Width(style.Percent(min(frac, 1)*100)))
					})
				})
				ui.Divider().Style(style.Margin(2, 4))
			}
			if !a.fake && a.store != nil && s.user.UK != 0 {
				accounts := a.accountList()
				for _, acc := range accounts[min(1, len(accounts)):min(4, len(accounts))] {
					b := ui.ButtonBase().Label(accountLabel(acc)).Style(style.Height(32), style.Padding(0, 8), style.Gap(8), style.Align(style.Center), style.Justify(style.Start), style.Radius(6), style.Hover(style.Background(p.Hover)))
					b.Children(func() { accountIdentity(t, acc.Provider, acc.Name, false) })
					b.OnClick(func() { open.Set(false); a.leaveAccount(false); a.selectAccount(acc) })
				}
				if len(accounts) > 1 {
					ui.Divider().Style(style.Margin(2, 4))
				}
				for _, label := range []string{"切换账号", "添加账号"} {
					b := ui.ButtonBase().Label(label).Style(style.Height(28), style.Padding(0, 8), style.Radius(6), style.Justify(style.Start), style.Hover(style.Background(p.Hover)))
					b.Children(func() { ui.Text(label) })
					b.OnClick(func() {
						open.Set(false)
						a.leaveAccount(false)
						if label == "切换账号" {
							a.login.tab = 2
						}
					})
				}
			}
			item := ui.ButtonBase().Label("退出登录").Style(style.Height(28), style.Padding(0, 8, 0, 8), style.Radius(6), style.Gap(8), style.Justify(style.Start), style.Align(style.Center), style.TextColor(t.Danger))
			item.Style(style.Hover(style.Background(t.Danger.Alpha(.1))))
			item.Children(func() {
				ui.Icon(icon("log-out")).Style(style.FontSize(14))
				ui.Text("退出登录")
			})
			item.OnClick(func() {
				open.Set(false)
				a.signOut()
			})
		}, ui.Placement{SwallowOutside: true})
		gear := iconButton(t, p, "settings", "设置")
		gear.Style(style.Dynamic(func() style.Attr {
			if a.section() == "/settings" {
				return style.Of(style.Background(p.Selected), style.TextColor(t.Text))
			}
			return style.Of()
		}))
		gear.OnClick(a.openSettings)
	})
}

func accountIdentity(t *ui.Theme, provider, name string, current bool) {
	ui.Text(name).Style(style.SingleLine(true), style.Shrink(1))
	if current {
		ui.Icon(icon("check")).Style(style.FontSize(14), style.TextColor(t.Accent))
	}
	ui.Spacer()
	ui.Text(providerName(provider)).Style(style.FontSize(11), style.TextColor(t.TextMuted), style.NoShrink(true))
}

// avatar is the profile photo of who is signed in, round, a person on the
// accent color until it has arrived or when there is none.
func avatar(t *ui.Theme, s *session, size float32) {
	ui.Box().Style(style.Width(size), style.Height(size), style.Radius(size/2), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Overflow(style.Clip), style.Background(t.Accent)).Children(func() {
		if s.avatar != nil {
			ui.Image(s.avatar).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)).Style(popIn)
			return
		}
		ui.Icon(icon("user")).Style(style.FontSize(size/2), style.TextColor(t.AccentText))
	})
}

func quotaColor(t *ui.Theme, frac float32) style.Color {
	switch {
	case frac > 0.9:
		return t.Danger
	case frac > 0.8:
		return t.Warning
	}
	return t.Accent
}
