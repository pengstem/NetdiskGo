package app

import (
	"context"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// Only the desktop owns the input. An MCP caller waits on the same request
// and cannot provide a code, change the operation or choose a recipient.
type smsPrompt struct {
	check      *baidu.Verification
	ctx        context.Context
	done       chan error
	code       *ui.Signal[string]
	busy, sent bool
	err        string
	remaining  int
}

func (a *App) requestSMS(client *baidu.Client, ctx context.Context, check *baidu.Verification) error {
	v := &smsPrompt{check: check, ctx: ctx, done: make(chan error, 1)}
	a.update(func() {
		if ctx.Err() != nil {
			return
		}
		if a.sess == nil || a.sess.baidu != client {
			v.done <- baidu.ErrVerificationCanceled
			return
		}
		if a.sms != nil {
			v.done <- baidu.ErrVerificationBusy
			return
		}
		v.code = ui.NewSignal("")
		a.sms = v
		a.smsCountdown(v)
		if a.win != nil {
			a.ShowWindow()
		}
	})
	select {
	case err := <-v.done:
		return err
	case <-ctx.Done():
		a.update(func() {
			if a.sms == v {
				a.finishSMS(baidu.ErrVerificationTimeout)
			}
		})
		return baidu.ErrVerificationTimeout
	}
}

func (a *App) finishSMS(err error) {
	if v := a.sms; v != nil {
		a.sms = nil
		v.code.Set("")
		v.done <- err
		a.refresh()
	}
}

func (a *App) submitSMS(v *smsPrompt, send bool) {
	if a.sms != v || v.busy || v.ctx.Err() != nil {
		return
	}
	code := v.code.Peek()
	if send {
		if v.remaining > 0 {
			return
		}
		code = ""
	} else if !v.sent || !baidu.ValidSMS(code) {
		return
	}
	v.busy = true
	v.err = ""
	v.code.Set("")
	a.refresh()
	go func() {
		var err error
		if send {
			err = v.check.Send(v.ctx)
		} else {
			err = v.check.Confirm(v.ctx, code)
		}
		a.update(func() {
			if a.sms != v {
				return
			}
			v.busy = false
			if err == baidu.ErrNotLoggedIn {
				a.finishSMS(err)
				return
			}
			if err != nil {
				v.err = err.Error()
			} else if send {
				v.sent = true
			} else {
				a.finishSMS(nil)
				return
			}
			if send {
				a.smsCountdown(v)
			}
		})
	}()
}

func (a *App) smsCountdown(v *smsPrompt) {
	v.remaining = v.check.ResendSeconds()
	if v.remaining > 0 {
		time.AfterFunc(time.Second, func() {
			a.update(func() {
				if a.sms == v {
					a.smsCountdown(v)
				}
			})
		})
	}
}

func (a *App) smsDialog(t *ui.Theme, p *palette, v *smsPrompt) {
	open := ui.NewSignal(true)
	ui.Watch(open.Get, func(visible, _ bool) {
		if !visible && a.sms == v {
			a.finishSMS(baidu.ErrVerificationCanceled)
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(p.Scrim))
		panel.Style(s.Width(430), s.Padding(20), s.Gap(14), s.Radius(14), s.Background(p.Card), s.BorderWidth(1), s.BorderColor(p.Hairline), popIn)
		source := "NetdiskGo"
		if v.check.MCP {
			source = "MCP 智能体"
		}
		dialogTitle(t, "百度网盘安全验证", source+" 请求「"+v.check.Operation+"」")
		ui.Text("验证通过后将继续此操作。请只在这里输入验证码。").Style(messageText, s.TextColor(t.TextMuted))
		busy := func() bool { a.revision.Get(); return v.busy }
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(v.check.Phone).Style(s.Grow(1))
			ui.DynamicOn(func() int { a.revision.Get(); return v.remaining }, func(n int) {
				label := "发送验证码"
				if n > 0 {
					label = itoa(n) + " 秒后重发"
				} else if v.sent {
					label = "重新发送"
				}
				pill(t, p, "", label, false).Disabled(func() bool { return n > 0 || busy() }).OnClick(func() { a.submitSMS(v, true) })
			})
		})
		submit := func() { a.submitSMS(v, false) }
		disabled := func() bool { return busy() || !v.sent }
		ui.OneTimeCodeInput(v.code).Length(6).Masked(true).Autofill(ui.AutofillNone).OnSubmit(submit).Label("六位短信验证码").Disabled(disabled).Style(s.Width(244), s.Height(38), s.Gap(6), s.FontSize(18))
		ui.DynamicOn(func() string { a.revision.Get(); return v.err }, func(msg string) {
			if msg != "" {
				ui.Text(msg).Style(s.TextColor(t.Danger))
			}
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			ui.Show(busy, func() { ui.Spinner().Label("正在验证") })
			pill(t, p, "", "取消", false).OnClick(func() {
				if a.sms == v {
					a.finishSMS(baidu.ErrVerificationCanceled)
				}
			})
			pill(t, p, "", "验证并继续", true).Disabled(func() bool { return disabled() || !baidu.ValidSMS(v.code.Get()) }).OnClick(submit)
		})
	})
}
