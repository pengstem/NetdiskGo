package app

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

type shareDisk struct {
	readDisk
	saved chan string
}

func (d *shareDisk) List(_ context.Context, dir string, _ baidu.Order) ([]baidu.File, error) {
	if dir == "/" {
		return []baidu.File{{Name: "收到", Path: "/收到", IsDir: true, FsID: 7}}, nil
	}
	return nil, nil
}

func (d *shareDisk) OpenShare(_ context.Context, link, pwd string) (*quark.Shared, error) {
	if pwd != "aB12" {
		return nil, baidu.ErrSharePassword
	}
	return &quark.Shared{Shared: baidu.Shared{Link: link, Owner: "云朵", Files: []baidu.File{{Name: "相册", Path: "/相册", IsDir: true, FsID: 9}}}}, nil
}

func (d *shareDisk) SharedDir(_ context.Context, _ *quark.Shared, dir string) ([]baidu.File, error) {
	if dir != "/相册" {
		return nil, baidu.ErrShareGone
	}
	return []baidu.File{{Name: "落日.png", Path: "/相册/落日.png", FsID: 12}, {Name: "朝霞.png", Path: "/相册/朝霞.png", FsID: 13}}, nil
}

func (d *shareDisk) SaveShared(_ context.Context, _ *quark.Shared, ids []int64, dir string) error {
	if !slices.Equal(ids, []int64{13}) {
		return baidu.ErrShareGone
	}
	d.saved <- dir
	return nil
}

func (*shareDisk) Shares(context.Context) ([]baidu.Share, error) { return nil, nil }

func TestQuarkShareFlow(t *testing.T) {
	a := New()
	a.fake = true
	a.settings.ShareDest = "/百度目录"
	c := &shareDisk{readDisk{quark.Open(baidu.Credentials{})}, make(chan string, 1)}
	a.signedIn(c, &baidu.User{Name: "小明", UK: -42}, true)
	defer a.onSignedOut()
	tt := ui.NewTester(a.View, 780, 540)
	waitFor(t, tt, "收到")
	tt.Advance(time.Second)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v %v", label, err, tt.Texts())
		}
		tt.Advance(400 * time.Millisecond)
	}
	tt.SetClipboard("https://pan.baidu.com/s/1demo")
	a.clipCheck = true
	a.refresh()
	settle(tt)
	if a.dlg.open {
		t.Fatal("opened a Baidu share in Quark")
	}
	click("分享")
	click("转存链接")
	tt.Type("https://pan.baidu.com/s/1demo")
	waitFor(t, tt, "请切换到百度网盘账号")
	click("取消")
	click("我的文件")
	const link = "https://pan.quark.cn/s/abc123Dde345"
	tt.SetClipboard(link)
	a.clipCheck = true
	a.refresh()
	waitFor(t, tt, "这个分享需要提取码")
	tt.Advance(400 * time.Millisecond)
	tt.Type("aB12")
	waitFor(t, tt, "云朵 的分享")
	if !tt.HasText("来自剪贴板") || a.link.dest.dir != "/" {
		t.Fatal(tt.Texts())
	}
	click("相册")
	waitFor(t, tt, "朝霞.png")
	click("朝霞.png")
	save(t, tt, "quark-share-files")
	click("更改")
	click("打开 收到")
	save(t, tt, "quark-share")
	click("保存所选 1 项")
	settle(tt)
	select {
	case dir := <-c.saved:
		if dir != "/收到" || a.settings.ShareDest != "/百度目录" {
			t.Fatal("wrong account destination")
		}
	default:
		t.Fatalf("missing transfer: %q", a.dlg.err)
	}
	if a.dlg.open {
		t.Fatal("share dialog still open")
	}
	a.clipCheck = true
	a.refresh()
	settle(tt)
	if a.dlg.open {
		t.Fatal("auto-opened same share twice")
	}
	tt.SetClipboard(link + "?pwd=aB12")
	tt.Key(ui.Cmd, ui.KeyV)
	waitFor(t, tt, "云朵 的分享")
	if tt.HasText("来自剪贴板") {
		t.Fatal("paste should be manual")
	}
	click("取消")
	if strings.Contains(a.settings.SeenShare, link) || strings.Contains(a.settings.SeenShare, "aB12") {
		t.Fatal("share credentials persisted as plaintext")
	}
	a.clipCheck = true
	a.refresh()
	settle(tt)
	if a.dlg.open {
		t.Fatal("manual paste was reopened automatically")
	}
}
