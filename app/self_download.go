package app

import (
	"context"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
	"github.com/pengstem/NetdiskGo/internal/stream"
)

func (a *App) autoSelfDialog(t *ui.Theme, p *palette) {
	next := a.dlg.fastChoice
	dialogTitle(t, "要为这个账号启用自动快传吗？", "夸克网盘 · "+a.sess.user.Name)
	ui.Text("NetdiskGo 会通过夸克「发给自己」加速单文件下载。预览或播放视频时，只有缺少可用的转码版本才会尝试快传。登录此账号的其他设备也能看到记录。").Style(style.TextColor(t.TextMuted))
	ui.Text("实际速度取决于网络。可随时在设置中更改。").Style(style.TextColor(t.TextMuted))
	choose := func(enable bool) {
		a.cancelDialog()
		a.setAutoSelf(enable)
		next(enable)
	}
	ui.Row().Style(style.Gap(8), style.Justify(style.End)).Children(func() {
		pill(t, p, "", "使用普通通道", false).OnClick(func() { choose(false) })
		pill(t, p, "", "启用自动快传", true).OnClick(func() { choose(true) })
	})
}

// Only a confirmed non-member is eligible. Keep a declined choice distinct
// from one we have never asked about, independently for each account.
func (a *App) autoSelf() (enabled, known bool) {
	if !a.isQuark() || a.sess.user == nil || a.vip() != 0 {
		return false, true
	}
	enabled, known = a.settings.AutoSelf[a.sess.user.UK]
	return
}

func (a *App) setAutoSelf(enabled bool) {
	if a.settings.AutoSelf == nil {
		a.settings.AutoSelf = map[int64]bool{}
	}
	a.settings.AutoSelf[a.sess.user.UK] = enabled
	if !a.fake {
		if err := a.settings.save(); err != nil {
			a.toast("无法保存快传设置："+err.Error(), "error")
		}
	}
}

func (a *App) chooseFast(next func(bool)) {
	if enabled, known := a.autoSelf(); known {
		next(enabled)
		return
	}
	a.dlg = dialog{kind: dlgAutoSelf, open: true, fastChoice: next}
	a.refresh()
}

func (a *App) fastLink(f baidu.File, enabled bool) stream.FastLink {
	if !enabled {
		return nil
	}
	c, ok := a.sess.client.(*quark.Client)
	if !ok {
		return nil
	}
	return func(ctx context.Context) (string, error) {
		r, err := c.SendSelf(ctx, f)
		if err != nil {
			return "", err
		}
		return c.SelfURL(ctx, r)
	}
}

func (a *App) autoDownload(f baidu.File) {
	c, ok := a.sess.client.(*quark.Client)
	if !ok {
		a.queueDownloads([]baidu.File{f})
		return
	}
	dir := a.settings.downloadDir()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		receipt, err := c.SendSelf(ctx, f)
		a.updateFor(c, func() {
			if err != nil {
				a.xfer.AddDownloads([]baidu.File{f}, dir)
				a.toast("快传不可用，已改用普通下载", "")
				return
			}
			a.xfer.AddSelfDownload(f, dir, receipt)
			a.toast("已加入快传下载："+f.Name, "success")
		})
	}()
}
