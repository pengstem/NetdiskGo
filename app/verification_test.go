package app

import (
	"context"
	"errors"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestSMSPrompt(t *testing.T) {
	a, tt, pan := signedIn(t)
	c := a.sess.baidu
	ctx := t.Context()
	if err := c.Delete(ctx, []string{"/文档/读我.txt"}); err != nil {
		t.Fatal(err)
	}
	list, err := c.RecycleList(ctx)
	if err != nil || len(list) != 1 {
		t.Fatal(err, list)
	}
	pan.RequireSMS()
	done := make(chan error, 1)
	purge := func(ctx context.Context) { done <- c.Purge(ctx, []int64{list[0].FsID}) }
	go purge(ctx)
	waitFor(t, tt, "百度网盘安全验证")
	mustClick(t, tt, "取消")
	if err := <-done; !errors.Is(err, baidu.ErrVerificationCanceled) {
		t.Fatal(err)
	}
	if list, err := c.RecycleList(ctx); err != nil || len(list) != 1 {
		t.Fatal(err, list)
	}
	go purge(baidu.ForMCP(ctx))
	waitFor(t, tt, "MCP 智能体 请求「彻底删除」")
	mustClick(t, tt, "发送验证码")
	waitUntil(t, tt, "SMS sent", func() bool { return a.sms != nil && a.sms.sent })
	a.sms.code.Set("000000")
	tt.Advance(0)
	mustClick(t, tt, "验证并继续")
	waitFor(t, tt, baidu.ErrSMSCode.Error())
	a.sms.code.Set("123456")
	tt.Advance(0)
	mustClick(t, tt, "验证并继续")
	waitUntil(t, tt, "SMS confirmed", func() bool { return a.sms == nil })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if list, err := c.RecycleList(ctx); err != nil || len(list) != 0 {
		t.Fatal(err, list)
	}
}

func TestSMSPromptCancellation(t *testing.T) {
	a, tt, pan := signedIn(t)
	c := a.sess.baidu
	pan.RequireSMS()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	purge := func(ctx context.Context) { done <- c.Purge(ctx, []int64{1}) }
	go purge(baidu.ForMCP(ctx))
	waitFor(t, tt, "发送验证码")
	mustClick(t, tt, "发送验证码")
	waitUntil(t, tt, "SMS sent", func() bool { return a.sms != nil && a.sms.sent })
	if err := c.Purge(t.Context(), []int64{2}); !errors.Is(err, baidu.ErrVerificationBusy) {
		t.Fatal(err)
	}
	cancel()
	waitUntil(t, tt, "prompt closed", func() bool { return a.sms == nil })
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	go purge(t.Context())
	waitUntil(t, tt, "cooldown retained", func() bool {
		return a.sms != nil && !a.sms.sent && a.sms.remaining > 0
	})
	a.signOut()
	if err := <-done; !errors.Is(err, baidu.ErrVerificationCanceled) || a.sms != nil {
		t.Fatal(err)
	}
}
