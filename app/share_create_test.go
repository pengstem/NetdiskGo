package app

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

const outgoingLink = "https://pan.quark.cn/s/demo42"

type outgoingDisk struct {
	readDisk
	password string
	wait     <-chan struct{}
	refresh  <-chan struct{}
}

func (d *outgoingDisk) CreateShare(_ context.Context, paths []string, pwd string, days int) (string, error) {
	if !slices.Equal(paths, []string{"/云渡.txt"}) || days != 30 || !baidu.ValidShareCode(pwd) {
		return "", errors.New("创建参数不匹配")
	}
	d.password = pwd
	return outgoingLink, nil
}

func (d *outgoingDisk) Shares(context.Context) ([]baidu.Share, error) {
	if d.refresh != nil {
		<-d.refresh
	}
	return []baidu.Share{{ID: 71, Path: "/云渡.txt", Link: outgoingLink, Views: 19}}, nil
}

func (d *outgoingDisk) SharePassword(_ context.Context, id int64) (string, error) {
	if d.wait != nil {
		<-d.wait
	}
	if id != 71 {
		return "", baidu.ErrShareGone
	}
	return d.password, nil
}

func (*outgoingDisk) CancelShares(_ context.Context, ids []int64) error {
	if !slices.Equal(ids, []int64{71}) {
		return baidu.ErrShareGone
	}
	return nil
}

func TestQuarkOutgoingShare(t *testing.T) {
	a := New()
	a.fake = true
	requests := make(chan mygo.ShareOptions, 2)
	a.shareSheet = func(o mygo.ShareOptions) error { requests <- o; return nil }
	c := &outgoingDisk{readDisk: readDisk{quark.Open(baidu.Credentials{})}}
	a.signedIn(c, &baidu.User{UK: -42, Name: "小明"}, false)
	defer a.onSignedOut()
	tt := ui.NewTester(a.View, 780, 540)
	waitFor(t, tt, "云渡.txt")
	tt.Advance(time.Second)
	click := func(text string) {
		t.Helper()
		mustClick(t, tt, text)
		tt.Advance(400 * time.Millisecond)
	}
	a.share([]baidu.File{fileNamed(t, a, "/", "云渡.txt")})
	tt.Advance(400 * time.Millisecond)
	click("30 天")
	click("创建链接")
	waitFor(t, tt, "分享链接已创建")
	tt.Advance(400 * time.Millisecond)
	save(t, tt, "quark-share-created")
	want := shareText(outgoingLink, a.shareForm.pwd)
	checkPicker := func(label string) {
		t.Helper()
		tt.SetClipboard("原有内容")
		click(label)
		waitUntil(t, tt, label, func() bool { return len(requests) != 0 })
		opts := <-requests
		if opts.Text != want || opts.Width <= 0 || opts.Height <= 0 || len(opts.Files) != 0 || tt.Clipboard() != "原有内容" {
			t.Fatalf("unexpected share request %+v or clipboard change", opts)
		}
	}
	checkPicker("系统分享")
	click("复制链接和提取码")
	if tt.Clipboard() != want {
		t.Fatal("creation did not copy the link and code")
	}
	a.clipCheck = true
	a.refresh()
	tt.Advance(300 * time.Millisecond)
	if a.dlg.open {
		t.Fatal("automatically opened a link copied by this account")
	}
	click("分享")
	waitFor(t, tt, "19 次浏览")
	tt.Advance(400 * time.Millisecond)
	save(t, tt, "quark-share-history")
	checkPicker("系统分享链接和提取码")
	tt.SetClipboard("")
	click("复制链接和提取码")
	settle(tt)
	if tt.Clipboard() != want {
		t.Fatal("history did not copy the same link and code")
	}
	// The server has already prepared the old listing when cancellation finishes.
	refresh := make(chan struct{})
	c.refresh = refresh
	a.loadShares()
	click("取消分享")
	waitFor(t, tt, "还没有分享")
	close(refresh)
	settle(tt)
	if len(a.shares.items) != 0 {
		t.Fatal("cancelled link remained in history")
	}
}

func TestQuarkShareCopyAfterSwitch(t *testing.T) {
	a := New()
	a.fake = true
	wait := make(chan struct{})
	c := &outgoingDisk{readDisk: readDisk{quark.Open(baidu.Credentials{})}, password: "ABcd", wait: wait}
	a.signedIn(c, &baidu.User{UK: -42, Name: "小明"}, false)
	defer a.onSignedOut()
	tt := ui.NewTester(a.View, 780, 540)
	waitFor(t, tt, "云渡.txt")
	a.router.Push("/shares")
	waitFor(t, tt, "19 次浏览")
	tt.Advance(time.Second)
	tt.SetClipboard("原有内容")
	a.copyShare(a.shares.items[0])
	a.leaveAccount(false)
	a.login.tab = 2
	tt.Advance(time.Second)
	a.signedIn(readDisk{quark.Open(baidu.Credentials{})}, &baidu.User{UK: -17, Name: "小华"}, false)
	waitFor(t, tt, "小华")
	close(wait)
	settle(tt)
	if tt.Clipboard() != "原有内容" || len(a.shares.items) != 0 {
		t.Fatal("late password reached the new account")
	}
}
