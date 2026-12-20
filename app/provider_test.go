package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

func TestProviderPicker(t *testing.T) {
	a := New()
	a.phase, a.fake = phaseLogin, true
	a.login = loginState{tab: 1, cookie: "BDUSS=test"}
	a.accounts = []savedAccount{{UK: 42, Name: "小明"}, {Credentials: baidu.Credentials{Provider: quark.Provider}, UK: -42, Name: "小明"}}
	tt := ui.NewTester(a.View, 780, 540)
	tt.Advance(time.Second)
	if err := tt.Click("夸克网盘"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.login.provider != quark.Provider || a.login.cookie != "" || !tt.HasText("粘贴 pan.quark.cn 的完整 Cookie") {
		t.Fatal(tt.Texts())
	}
	save(t, tt, "quark-login")
	if err := tt.Click("使用已保存的账号"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("百度网盘") || !tt.HasText("夸克网盘") {
		t.Fatal(tt.Texts())
	}
	save(t, tt, "switch-accounts")
}

func TestProviderSessionFormat(t *testing.T) {
	var file accountFile
	if err := json.Unmarshal([]byte(`{"UK":42,"bduss":"test"}`), &file); err != nil {
		t.Fatal(err)
	}
	if _, ok := openDisk(file.Credentials).(*baidu.Client); !ok {
		t.Fatal("legacy session lost")
	}
	file.Others = []savedAccount{file.savedAccount}
	file.savedAccount = savedAccount{Credentials: baidu.Credentials{Provider: quark.Provider, Cookies: "__puus=q"}, UK: -42}
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	var restored accountFile
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if _, ok := openDisk(restored.Credentials).(*quark.Client); !ok || restored.Others[0].BDUSS != "test" || transferPath("", restored.UK) == transferPath("", restored.Others[0].UK) {
		t.Fatal("mixed account data")
	}
}

type readDisk struct{ *quark.Client }

func (d readDisk) List(context.Context, string, baidu.Order) ([]baidu.File, error) {
	return []baidu.File{{Name: "云渡.txt", Path: "/云渡.txt", FsID: 7}}, nil
}
func (d readDisk) Quota(context.Context) (baidu.Quota, error) {
	return baidu.Quota{Total: 1024, Used: 200}, nil
}

func TestQuarkFileActions(t *testing.T) {
	a := New()
	a.fake = true
	c := readDisk{quark.Open(baidu.Credentials{})}
	a.signedIn(c, &baidu.User{Name: "小明", UK: -42}, true)
	tt := ui.NewTester(a.View, 900, 600)
	waitFor(t, tt, "云渡.txt")
	tt.Advance(time.Second)
	if !tt.HasText("上传") || !tt.HasText("分享") || !tt.HasText("回收站") || tt.HasText("转存链接") {
		t.Fatal(tt.Texts())
	}
	save(t, tt, "quark-files")
	if err := tt.Click("账户"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "夸克")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	rightClickRow(t, tt, "云渡.txt")
	tt.Advance(time.Second)
	if !tt.HasText("删除") || !tt.HasText("重命名") || !tt.HasText("移动到…") || !tt.HasText("复制到…") || !tt.HasText("下载") {
		t.Fatal(tt.Texts())
	}
	save(t, tt, "quark-browser")
	a.onSignedOut()
}

func TestSwitchBetweenProviders(t *testing.T) {
	a, tt, srv := signedIn(t)
	defer a.onSignedOut()
	old := a.sess.client
	a.query = "上一个账号"
	a.leaveAccount(false)
	a.login.tab = 2
	tt.Advance(time.Second)
	q := readDisk{quark.Open(baidu.Credentials{})}
	a.signedIn(q, &baidu.User{UK: -42, Name: "小明"}, false)
	waitFor(t, tt, "云渡.txt")
	a.updateFor(old, func() { t.Error("late Baidu callback reached Quark") })
	tt.Advance(time.Second)
	if !a.isQuark() || a.query != "" || tt.HasText("照片") || !tt.HasText("回收站") {
		t.Fatal(tt.Texts())
	}
	a.leaveAccount(false)
	a.login.tab = 2
	tt.Advance(time.Second)
	go a.signInWith(baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 1}, srv.URL), false)
	waitFor(t, tt, "照片")
	a.updateFor(q, func() { t.Error("late Quark callback reached Baidu") })
	tt.Advance(time.Second)
	if a.isQuark() || tt.HasText("云渡.txt") || !tt.HasText("回收站") {
		t.Fatal(tt.Texts())
	}
}

func TestAutoSelfChoice(t *testing.T) {
	a := New()
	a.fake = true
	c := readDisk{quark.Open(baidu.Credentials{Provider: quark.Provider})}
	a.signedIn(c, &baidu.User{Name: "小明", UK: -42}, false)
	tt := ui.NewTester(a.View, 900, 600)
	defer a.onSignedOut()
	waitFor(t, tt, "云渡.txt")
	var choices []bool
	next := func(v bool) { choices = append(choices, v) }
	a.chooseFast(next)
	tt.Advance(time.Second)
	if !tt.HasText("启用自动快传") || len(choices) != 0 {
		t.Fatal(tt.Texts())
	}
	save(t, tt, "auto-self")
	if err := tt.Click("启用自动快传"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	a.chooseFast(next)
	if len(choices) != 2 || !choices[0] || !choices[1] || a.dlg.open {
		t.Fatal(choices)
	}
	for _, vip := range []int{1, 2, -1} {
		a.sess.user.VIP = vip
		if enabled, known := a.autoSelf(); enabled || !known {
			t.Fatal("sent for member or unknown")
		}
	}
	a.sess.user.VIP = 0
	a.sess.user.UK = -41
	a.chooseFast(next)
	tt.Advance(time.Second)
	if err := tt.Click("使用普通通道"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	a.chooseFast(next)
	if len(choices) != 4 || choices[2] || choices[3] || a.dlg.open {
		t.Fatal(choices)
	}
	a.sess.user.UK = -42
	if enabled, _ := a.autoSelf(); !enabled {
		t.Fatal("lost first account choice")
	}
}

type fullQuark struct{ readDisk }

func (*fullQuark) Quota(context.Context) (baidu.Quota, error) {
	return baidu.Quota{Total: 10 << 30, Used: 19 << 30}, nil
}

func TestQuarkOverQuota(t *testing.T) {
	a := New()
	a.fake = true
	c := &fullQuark{readDisk{quark.Open(baidu.Credentials{})}}
	a.signedIn(c, &baidu.User{Name: "小明", UK: -42}, true)
	defer a.onSignedOut()
	tt := ui.NewTester(a.View, 800, 580)
	waitFor(t, tt, "云渡.txt")
	tt.Advance(time.Second)
	src := []baidu.File{{Path: "/原目录/云渡.txt", Name: "云渡.txt", FsID: 202}}
	a.ask(dlgCopy, "/原目录", src)
	a.moveOrCopy(dlgCopy, src, "/原目录", "/")
	waitFor(t, tt, "夸克网盘空间不足")
	if a.dlg.kind != dlgCopy || a.dlg.busy || tt.HasText("替换") {
		t.Fatal("replace offered with no space", tt.Texts())
	}
	a.cancelDialog()
	a.upload([]string{"/tmp/云渡.txt"}, "/")
	waitFor(t, tt, "无法上传")
	if a.dlg.open || len(a.xfer.Tasks()) != 0 {
		t.Fatal("queued over-quota replacement")
	}
}
