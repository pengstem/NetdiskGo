package app

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) relayTasks(t *ui.Theme, p *palette, r *relayState) {
	type state struct {
		running, last    *relayTask
		queued, finished int
	}
	ui.DynamicOn(func() state {
		a.revision.Get()
		v := state{queued: len(r.queue), finished: len(r.history)}
		if v.queued > 0 {
			v.running = r.queue[0]
		}
		if v.finished > 0 {
			v.last = r.history[0]
		}
		return v
	}, func(v state) {
		if v.running != nil {
			a.speedSummary(t, p, "平均上传速度", func() float64 { a.revision.Get(); return r.progress.up }, &r.speeds, &r.sampled, func(stat func(string, func() string)) {
				stat("平均下载速度", func() string { a.revision.Get(); return humanSpeed(r.progress.down) })
				stat("已传文件", func() string { a.revision.Get(); return itoa(r.progress.completed) })
				stat("排队", func() string { return itoa(v.queued - 1) })
			})
		}
		if v.queued+v.finished == 0 {
			emptyState(t, p, "arrow-up-down", "暂无传输任务", "在下方选择来源和目标文件夹", nil)
			return
		}
		ui.ScrollView().Style(s.Grow(1), s.Padding(4, 10, 12, 10)).Children(func() {
			for i, task := range r.queue {
				if i == 0 {
					a.relayRow(t, p, r, task, true, r.cancel)
					continue
				}
				a.relayRow(t, p, r, task, false, func() {
					if i < len(r.queue) && r.queue[i] == task {
						r.queue = slices.Delete(r.queue, i, i+1)
						a.refresh()
					}
				})
			}
			if v.finished > 0 {
				ui.Row().Style(s.Align(s.Center), s.Padding(4, 10)).Children(func() {
					ui.Text("最近记录").Style(s.FontWeight(600), s.TextColor(t.TextMuted))
					ui.Spacer()
					iconButton(t, p, "trash-2", "清空记录").OnClick(func() { r.history = nil; a.refresh() })
				})
				for _, task := range r.history {
					a.relayRow(t, p, r, task, false, nil)
				}
			}
		})
	})
}

func (a *App) relayRow(t *ui.Theme, p *palette, r *relayState, task *relayTask, running bool, cancel func()) {
	f := task.files[0]
	name := f.Name
	if len(task.files) > 1 {
		name += " 等 " + itoa(len(task.files)) + " 项"
	}
	ui.Column().Style(s.Padding(6, 10), s.Gap(4), s.Radius(8), s.Hover(s.Background(p.Hover))).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			look := kindOf(&f).look(p)
			ui.Icon(icon(look.icon)).Style(s.FontSize(18), s.TextColor(look.color))
			ui.Text(func() string {
				if running {
					a.revision.Get()
					return r.progress.name
				}
				return name
			}).Style(s.Grow(1), s.Shrink(1), s.SingleLine(true), s.FontWeight(500)).TruncateMiddle().TooltipTruncated().TooltipAtPointer(s.Horizontal)
			color := t.TextMuted
			if task.failed {
				color = t.Danger
			}
			ui.Text(func() string {
				if !running {
					if task.status == "" {
						return "排队中"
					}
					return task.status
				}
				a.revision.Get()
				v := r.progress
				if v.size <= 0 {
					return "准备中"
				}
				text := humanSize(v.sent) + " / " + humanSize(v.size)
				if v.sent == v.size {
					return text + " · 正在保存"
				}
				if v.up > 0 {
					text += " · 剩余 " + humanDuration(max(time.Second, time.Duration(float64(v.size-v.sent)/v.up)*time.Second))
				}
				return text
			}).Style(detailText, s.FontFeatures("tnum"), s.TextColor(color), s.SingleLine(true), s.MaxWidth(s.Percent(55))).TooltipTruncated().TooltipAtPointer(s.Horizontal)
			if cancel != nil {
				label := "移出队列"
				if running {
					label = "取消分享"
				}
				iconButton(t, p, "x", label).OnClick(cancel)
			}
		})
		route := providerName(task.src.provider) + " · " + task.src.name + "  " + relayPath(task.from) + "   →   " + providerName(task.dst.provider) + " · " + task.dst.name + "  " + relayPath(task.to)
		wholeOnHover(ui.Text(route).TruncateMiddle().Style(s.PaddingStart(26), s.SingleLine(true), detailText, s.TextColor(t.TextMuted)), route)
		if running {
			transferBar(p, t, t.Accent, func() float32 { a.revision.Get(); return float32(r.progress.sent) / float32(max(1, r.progress.size)) })
		}
	})
}
