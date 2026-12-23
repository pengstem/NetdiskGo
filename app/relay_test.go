package app

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

func TestRelayPage(t *testing.T) {
	a, tt, srv := signedIn(t)
	data := bytes.Repeat([]byte("123456789"), 1<<20)
	srv.Add(fakepan.Node{Path: "/文档/资料.bin", Data: data})
	srv.Add(fakepan.Node{Path: "/文档/嵌套/空目录", IsDir: true})
	srv.Add(fakepan.Node{Path: "/文档/嵌套/空文件", Data: []byte{}})
	tt.Advance(time.Second)
	mustClick(t, tt, "跨网盘分享")
	waitUntil(t, tt, "两个网盘", func() bool { return a.relay != nil && !a.relay.src.loading && !a.relay.dst.loading })
	tt.Advance(time.Second)
	r := a.relay
	save(t, tt, "idle")
	pick := func() {
		mustClick(t, tt, "选择来源")
		waitUntil(t, tt, "source", func() bool { return !r.src.loading })
		tt.Advance(time.Second)
	}
	next := func() {
		mustClick(t, tt, "下一步")
		waitUntil(t, tt, "dest", func() bool { return !r.dst.loading })
		tt.Advance(time.Second)
	}
	pick()
	mustClick(t, tt, "选择「文档」")
	mustClick(t, tt, "分享自 README.md")
	tt.Advance(time.Second)
	save(t, tt, "relay")
	if r.selected.Len() != 2 {
		t.Fatalf("selection: %v", r.selected)
	}
	next()
	tt.Resize(780, 540)
	tt.Advance(time.Second)
	save(t, tt, "relay-small")
	run := func() {
		t.Helper()
		mustClick(t, tt, "保存到这里")
		tt.Advance(time.Second)
		mustClick(t, tt, "添加任务")
		waitUntil(t, tt, "分享完成", func() bool { return r.cancel == nil && !r.dst.loading })
		if len(r.history) == 0 || r.history[0].status != "已完成" {
			t.Fatal(r.history, tt.Texts())
		}
		tt.Advance(time.Second)
	}
	run()
	if !bytes.Equal(r.demo.Data("/文档 (1)/资料.bin"), data) || !bytes.Equal(r.demo.Data("/README (1).md"), srv.Data("/README.md")) || r.demo.Data("/文档/资料.bin") != nil {
		t.Fatal("copy or conflict handling failed")
	}
	mustClick(t, tt, "交换方向")
	pick()
	tt.Advance(time.Second)
	mustClick(t, tt, "分享自 文档 (1)")
	waitFor(t, tt, "嵌套")
	mustClick(t, tt, "分享自 嵌套")
	waitFor(t, tt, "空目录")
	waitFor(t, tt, "空文件")
	mustClick(t, tt, "分享自 空文件")
	next()
	mustClick(t, tt, "保存到 空文件夹")
	waitUntil(t, tt, "target", func() bool { return !r.dst.loading && r.dst.dir == "/空文件夹" })
	run()
	if !srv.Exists("/空文件夹/空文件") {
		t.Fatal(r.dst.items)
	}
}

func TestRelayRequiresOtherProvider(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.fake = false
	a.accounts = []savedAccount{{UK: a.sess.user.UK}, {UK: 71, Name: "同平台账号"}}
	tt.Advance(time.Second)
	mustClick(t, tt, "跨网盘分享")
	waitFor(t, tt, "连接夸克网盘")
	if a.relay.dst != nil || tt.HasText("添加任务") {
		t.Fatal("same-provider relay offered")
	}
	tt.Advance(time.Second)
	mustClick(t, tt, "同平台分享，前往我的文件")
	waitFor(t, tt, "照片")
}

func TestRelayRejectsWrongAccount(t *testing.T) {
	a, tt, _ := signedIn(t)
	r := a.newRelay()
	waitUntil(t, tt, "list", func() bool { return !r.dst.loading })
	r.dst.verified = false // the fake server reports a different UK
	a.readRelay(r, r.dst, "/")
	waitUntil(t, tt, "check", func() bool { return !r.dst.loading })
	if r.dst.problem == "" || r.dst.verified || len(r.dst.items) > 0 {
		t.Fatal("mismatched account accepted")
	}
}

// Hold the first upload open while a second task is composed in reverse.
type waitingDestination struct{ diskClient }

func (d waitingDestination) Receive(ctx context.Context, _ string, _ remote.Relay) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestRelayQueue(t *testing.T) {
	a, tt, srv := signedIn(t)
	tt.Advance(time.Second)
	mustClick(t, tt, "跨网盘分享")
	tt.Advance(time.Second)
	r := a.relay
	r.dst.client = waitingDestination{r.dst.client}
	add := func() {
		t.Helper()
		mustClick(t, tt, "选择来源")
		waitUntil(t, tt, "source", func() bool { return !r.src.loading })
		tt.Advance(time.Second)
		mustClick(t, tt, "分享自 README.md")
		mustClick(t, tt, "下一步")
		waitUntil(t, tt, "destination", func() bool { return !r.dst.loading })
		tt.Advance(time.Second)
		mustClick(t, tt, "保存到这里")
		tt.Advance(time.Second)
		mustClick(t, tt, "添加任务")
		tt.Advance(time.Second)
	}
	add()
	mustClick(t, tt, "交换方向")
	add()
	if len(r.queue) != 2 || r.queue[0].dst != r.queue[1].src || !tt.HasText("排队中") {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "移出队列")
	if len(r.queue) != 1 {
		t.Fatal("queue removal")
	}
	add()
	mustClick(t, tt, "取消分享")
	waitUntil(t, tt, "queue drained", func() bool { return len(r.history) == 2 })
	if !srv.Exists("/README (1).md") || r.history[0].status != "已完成" || r.history[1].status != "已取消分享" {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "清空记录")
	if len(r.history) != 0 || !srv.Exists("/README (1).md") {
		t.Fatal("clear history")
	}
}
