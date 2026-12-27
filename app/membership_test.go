package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

func TestQuarkMembershipDisplay(t *testing.T) {
	a := New()
	a.fake = true
	c := readDisk{quark.Open(baidu.Credentials{})}
	u := &baidu.User{Name: "小明", UK: -42, VIP: 2, VIPUntil: time.Date(2030, 2, 3, 8, 5, 0, 0, time.Local)}
	a.signedIn(c, u, false)
	defer a.onSignedOut()
	tt := ui.NewTester(a.View, 900, 600)
	waitFor(t, tt, "云渡.txt")
	tt.Advance(time.Second)
	mustClick(t, tt, "账户")
	waitFor(t, tt, "退出登录")
	tt.Advance(time.Second)
	save(t, tt, "quark-profile")
	if tt.HasText("VIP") || tt.HasText("到期") || tt.HasText("2030") {
		t.Fatalf("membership details in account menu: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	a.openSettings()
	waitFor(t, tt, "夸克网盘 · 会员至 2030 年 2 月 3 日 08:05")
	a.updateFor(c, func() { a.applyMembership(quark.Membership{VIP: 0, Quota: baidu.Quota{Total: 200}}) })
	waitFor(t, tt, "夸克网盘 · 普通用户")
	if a.sess.user == u || !a.sess.user.VIPUntil.IsZero() || a.sess.quota.Total != 200 || u.VIP != 2 {
		t.Fatal("stale membership or modified previous snapshot")
	}
}
