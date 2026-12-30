package app

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/tune"
)

// tunePer is how long each measurement of a probe lasts, a variable for
// tests.
var tunePer = 5 * time.Second

// vip returns the membership of the signed-in account.
func (a *App) vip() int {
	if a.sess != nil && a.sess.user != nil {
		return a.sess.user.VIP
	}
	return 0
}

// transferConfig returns the transfer settings in force: those the
// membership and the last measurement call for, with the user's counts
// of connections and files when they chose them.
func (a *App) transferConfig() tune.Config {
	cfg := a.recommendedConfig()
	if s := &a.settings; s.Manual {
		count := func(n, fallback int) int {
			if n > 0 {
				return n
			}
			return fallback
		}
		cfg.Threads, cfg.Parallel, cfg.Upload = count(s.Threads, 4), count(s.Parallel, 2), count(s.Upload, 4)
	}
	return cfg
}

func (a *App) recommendedConfig() tune.Config {
	if a.isWebDAV() {
		return tune.Config{Threads: 4, Parallel: 2, Block: tune.DefaultBlock, Ahead: 4}
	}
	if a.isQuark() {
		return tune.QuarkConfig(a.measured())
	}
	return tune.Recommend(a.vip(), a.measured())
}

func (a *App) tuneRecord() *tuneRecord {
	if a.isQuark() {
		if a.sess.user == nil {
			return nil
		}
		return a.settings.QuarkTune[a.sess.user.UK]
	}
	return a.settings.Tune
}

// measured returns the last measurement, if it was made with the
// membership the account has now, of all a probe measures now.
func (a *App) measured() *tune.Result {
	if t := a.tuneRecord(); t != nil && t.VIP == a.vip() && t.Result != nil && t.Result.Version == tune.Version {
		return t.Result
	}
	return nil
}

// maybeTune starts at most one automatic probe across all sign-ins.
func (a *App) maybeTune() {
	if a.isQuark() || a.isWebDAV() || a.settings.Manual || a.fake || a.tuning || a.sess == nil || !a.settings.beginAutoTune() {
		return
	}
	if err := a.settings.save(); err != nil {
		a.toast("无法保存设置："+err.Error(), "error")
		return
	}
	a.runTune(false)
}

// Older settings may have only a result or per-membership attempt times.
// Record the start before network work so even interrupted probes count.
func (s *settings) beginAutoTune() bool {
	if s.AutoTuneStarted || s.Tune != nil || len(s.TuneAttempts) != 0 {
		return false
	}
	s.AutoTuneStarted = true
	return true
}

func (a *App) cancelTune() {
	if a.tuneCancel != nil {
		a.tuneCancel()
		a.tuneCancel = nil
		a.tuneStage = "正在取消…"
	}
}

func (a *App) runTune(announce bool) {
	s := a.sess
	if s == nil || s.user == nil || a.tuning || a.isWebDAV() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	a.tuning, a.tuneErr, a.tuneStage, a.tuneCancel = true, "", "", cancel
	vip, quark, per := a.vip(), a.isQuark(), tunePer
	stage := func(name string) {
		a.updateFor(s.client, func() {
			if a.tuneCancel != nil {
				a.tuneStage = name
			}
		})
	}
	go func() {
		defer cancel()
		var res *tune.Result
		var err error
		if quark {
			res, err = tune.ProbeQuark(ctx, s.client, vip, per, stage)
		} else {
			res, err = probeBaidu(ctx, s, vip, per, stage)
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		a.updateFor(s.client, func() {
			a.tuning, a.tuneStage = false, ""
			if a.tuneCancel == nil {
				return
			}
			a.tuneCancel = nil
			if err != nil || a.vip() != vip {
				switch {
				case a.vip() != vip:
					a.tuneErr = "会员等级已变化，请重新测速"
				case err == context.DeadlineExceeded:
					a.tuneErr = "测速超时，请稍后重试"
				default:
					a.tuneErr = err.Error()
				}
				if announce {
					a.toast("测速失败："+a.tuneErr, "error")
				}
				return
			}
			record := &tuneRecord{VIP: vip, Result: res}
			if quark {
				if a.settings.QuarkTune == nil {
					a.settings.QuarkTune = make(map[int64]*tuneRecord)
				}
				a.settings.QuarkTune[s.user.UK] = record
			} else {
				a.settings.Tune = record
			}
			a.applySettings()
			if announce {
				a.tuneOpen = true
			}
			cfg := a.recommendedConfig()
			if a.settings.Manual {
				a.toast("测速完成，已保留手动设置的连接数和文件数", "success")
				return
			}
			speed := strings.ReplaceAll(humanSpeed(res.Total(cfg)), " ", "\u00a0")
			a.toast("已根据测速优化：每个文件 "+itoa(cfg.Threads)+"\u00a0个连接，同时 "+itoa(cfg.Parallel)+"\u00a0个文件，约 "+speed, "success")
		})
	}()
}

func probeBaidu(ctx context.Context, s *session, vip int, per time.Duration, stage func(string)) (*tune.Result, error) {
	files, err := tune.FindFiles(ctx, s.baidu, 128<<20, 2)
	if err != nil {
		files, err = tune.FindFiles(ctx, s.baidu, 24<<20, 2)
	}
	if err != nil {
		return nil, err
	}
	budget := int64(400 << 20)
	if vip == 2 {
		budget = 1200 << 20
	}
	return tune.Probe(ctx, s.baidu, files, tune.Options{
		VIP: vip, Per: per, Budget: budget, Upload: true, Stage: stage,
	})
}

// tuneSection is the settings of transfers, chosen for the user or by
// them.
func (a *App) tuneSection(t *ui.Theme, p *palette) {
	s := &a.settings
	cfg := a.transferConfig()
	section(t, p, "传输", func() {
		settingRow(t, p, "下载位置", "", tildePath(s.downloadDir()), func() {
			pill(t, p, "", "更改…", false).OnClick(a.pickDownloadDir)
		})
		if a.isWebDAV() {
			settingRow(t, p, "下载限速", "MB/s", "", func() {
				numberChoice(t, p, &s.DownLimit, []int{0, 1, 2, 5, 10, 20, 50, 100}, "不限速", "下载限速", a.applySettings)
			})
			return
		}
		if a.isQuark() && a.vip() == 0 {
			settingSwitch(t, p, "自动快传", "单文件下载和无转码的视频可通过「发给自己」加速", s.AutoSelf[a.sess.user.UK], a.setAutoSelf)
		}
		detail := ""
		if s.Manual {
			detail = "测速时保留手动设置的连接数和文件数"
		}
		settingSwitch(t, p, "自动优化传输", detail, !s.Manual, func(auto bool) {
			s.Manual = !auto
			if !s.Manual {
				s.Threads, s.Parallel, s.Upload = 0, 0, 0
			} else {
				s.Threads, s.Parallel, s.Upload = cfg.Threads, cfg.Parallel, cfg.Upload
			}
			a.applySettings()
			if auto {
				a.maybeTune()
			}
		})
		// Shown either way: the host and block size stay measured when
		// the counts are chosen by hand.
		summary := cfg
		if s.Manual {
			summary = a.recommendedConfig()
		}
		a.tuneResult(t, p, summary)
		// Always show the effective counts, even when auto-tuning owns them.
		const tip = "请先关闭「自动优化传输」再手动调整"
		count := func(name, detail string, v *int, presets []int) {
			row := settingRow(t, p, name, "", detail, func() {
				choice := numberChoice(t, p, v, presets, "", name, func() {
					s.Threads, s.Parallel, s.Upload = cfg.Threads, cfg.Parallel, cfg.Upload
					a.applySettings()
				})
				if !s.Manual {
					choice.Disabled(true).Style(style.Cursor(style.CursorNotAllowed)).Tooltip(tip)
				}
			})
			if !s.Manual {
				row.Style(style.Cursor(style.CursorNotAllowed)).Tooltip(tip)
			}
		}
		threadsDetail := ""
		if a.vip() == 0 {
			threadsDetail = "非会员建议 1–4"
		}
		count("每个文件的连接数", threadsDetail, &cfg.Threads, []int{1, 2, 4, 8, 16, 32, 64})
		count("同时传输的文件数", "", &cfg.Parallel, []int{1, 2, 3, 4, 5, 6})
		count("每个上传的连接数", "", &cfg.Upload, []int{1, 2, 4, 8, 16, 32})
		limit := func(name string, mbps *int) {
			settingRow(t, p, name, "MB/s", "", func() {
				numberChoice(t, p, mbps, []int{0, 1, 2, 5, 10, 20, 50, 100}, "不限速", name, a.applySettings)
			})
		}
		limit("下载限速", &s.DownLimit)
		limit("上传限速", &s.UpLimit)
	})
}

// tuneBar is one measured value of a setting.
type tuneBar struct {
	label  string
	tip    string // the whole value, when label is short of it
	speed  float64
	chosen bool
	failed bool // refused at times
}

// tuneCard is one setting in the measurement's details: the value chosen,
// how fast it went and a column for each value tried.
type tuneCard struct {
	title, value, unit string
	note               string // what failed, if anything
	speed, fastest     float64
	bars               []tuneBar
}

// tuneResult shows the last measurement and, unfolded, a card for each
// setting with what was chosen.
func (a *App) tuneResult(t *ui.Theme, p *palette, cfg tune.Config) {
	c := ui.Current()
	r := a.measured()
	detail := "还没有测速"
	if a.isQuark() {
		detail = "只测下载，最多读取 512 MiB"
	}
	switch {
	case a.tuning && a.tuneStage != "":
		detail = "测速中 · " + a.tuneStage
	case a.tuning:
		detail = "测速中…"
	case a.tuneErr != "":
		detail = a.tuneErr
	case r != nil:
		detail = humanTime(r.At.Unix(), c.Now()) + " · 约 " + humanSpeed(r.Total(cfg))
	}
	ui.Column().Children(func() {
		settingRow(t, p, "实测速度", "", detail, func() {
			if r != nil {
				d := ui.ButtonBase().Label("详情").Style(style.Height(28), style.Padding(0, 8, 0, 8), style.Radius(7), style.Gap(3), style.Align(style.Center), style.TextColor(t.TextMuted))
				d.Style(style.Hover(style.Background(p.Hover), style.TextColor(t.Text)))
				turn := map[bool]float32{true: 1}[a.tuneOpen]
				d.Children(func() {
					ui.Text("详情").Style(detailText, style.SingleLine(true))
					ui.Icon(icon("chevron-down")).Style(style.FontSize(12)).Style(style.Rotate(turn * 180))
				})
				d.OnClick(func() {
					a.tuneOpen = !a.tuneOpen
					a.refresh()
				})
			}
			if a.tuning {
				b := pill(t, p, "", "取消", false).Disabled(a.tuneCancel == nil)
				b.OnClick(func() { a.cancelTune(); a.refresh() })
				// A radar sweeps while the hosts and settings are measured.
				b.Children(func() { loading.Radar(loading.Options{Size: 14, Color: t.Accent}).Label("测速中") })
				return
			}
			label := "重测"
			if a.isQuark() && r == nil {
				label = "测速"
			}
			b := pill(t, p, "", label, false)
			if a.isQuark() {
				b.Tooltip("从网盘读取最多 512 MiB，不保存文件，不触发快传")
			}
			b.OnClick(func() {
				a.runTune(true)
				a.refresh()
			})
		})
		if r == nil || !a.tuneOpen {
			return
		}
		cards := tuneCards(r, cfg)
		ui.Column().Style(style.Gap(10)).Style(style.Padding(2, 0, 12, 0), rowEnter).Children(func() {
			for i := 0; i < len(cards); i += 2 {
				ui.Row().Key(i).Style(style.Gap(10), style.Align(style.Stretch)).Children(func() {
					for j := i; j < i+2; j++ {
						if j < len(cards) {
							tuneCardView(t, p, cards[j], j)
						} else {
							ui.Box().Key(j).Style(style.Grow(1), style.Basis(0))
						}
					}
				})
			}
		})
	})
}

// tuneCards turns a measurement into its cards, a note only on those
// where something failed.
func tuneCards(r *tune.Result, cfg tune.Config) []tuneCard {
	cards := make([]tuneCard, 0, 6)
	add := func(card tuneCard, samples []tune.Sample, chosen int64, label func(int64) string) {
		if len(samples) == 0 && card.note == "" {
			return
		}
		card.bars = make([]tuneBar, len(samples))
		for i, s := range samples {
			bar := tuneBar{speed: s.Speed, failed: s.Errors > 0}
			if label == nil {
				bar.label, bar.tip = shortHost(s.Host), s.Host
				bar.chosen = len(cfg.Hosts) > 0 && s.Host == cfg.Hosts[0]
			} else {
				bar.label, bar.chosen = label(s.Value), s.Value == chosen
			}
			if bar.chosen {
				card.speed = bar.speed
			}
			if bar.failed && card.note == "" {
				card.note = "有的被拒绝"
			}
			card.fastest = max(card.fastest, bar.speed)
			card.bars[i] = bar
		}
		cards = append(cards, card)
	}
	count := func(title string, samples []tune.Sample, value int, note string) {
		add(tuneCard{title: title, value: itoa(value), unit: "个", note: note}, samples, int64(value),
			func(n int64) string { return itoa(int(n)) })
	}
	host := ""
	if len(cfg.Hosts) > 0 {
		host = cfg.Hosts[0]
	}
	add(tuneCard{title: "下载线路", value: shortHost(host)}, r.Hosts, 0, nil)
	count("每个文件的连接", r.Threads, cfg.Threads, "")
	size, unit, _ := strings.Cut(humanSize(cfg.Block), " ")
	add(tuneCard{title: "每次请求的块", value: size, unit: unit}, r.Blocks, cfg.Block, humanSize)
	count("同时下载的文件", r.Files, cfg.Parallel, "")
	note := ""
	if r.UploadErr != "" {
		note = "上传没测成：" + r.UploadErr
	}
	count("每个上传的连接", r.Upload, cfg.Upload, note)
	return append(cards, tuneCard{title: "播放与预览", value: itoa(cfg.Ahead), unit: "个连接"})
}

// shortHost names a download host without the netdisk's domain, as
// allall06 for allall06.baidupcs.com.
func shortHost(h string) string {
	if i := strings.Index(h, ".baidupcs.com"); i > 0 {
		return h[:i]
	}
	return h
}

// tuneCardView draws one card: the setting, the value chosen large with
// its speed, and a column for each value tried growing in after those of
// the cards before it, the chosen one in the accent color.
func tuneCardView(t *ui.Theme, p *palette, k tuneCard, i int) {
	ui.Column().Key(k.title).Style(style.Grow(1), style.Basis(0), style.Shrink(1), style.Gap(10), style.Padding(12, 14), style.Radius(10), style.Background(p.Card)).Children(func() {
		ui.Column().Style(style.Gap(2)).Children(func() {
			ui.Text(k.title).Style(captionText, style.FontWeight(500), style.TextColor(t.TextMuted), style.SingleLine(true))
			ui.Row().Style(style.Gap(8), style.Align(style.End)).Children(func() {
				ui.Row().Style(style.Gap(3), style.Align(style.End), style.Shrink(1)).Children(func() {
					reveal := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: motionPanel.Duration, Value: 1, Ease: easeStandard}}, ui.KeyframeOptions{Delay: time.Duration(i) * 35 * time.Millisecond})
					ui.RichText(func() {
						ui.Text(k.value).Style(style.Blur(func() float32 { return 3 * (1 - reveal.Get()) }), style.RotateX(func() float32 { return -45 * (1 - reveal.Get()) }))
					}).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.FontSize(22), style.FontWeight(600), style.Shrink(1))
					if k.unit != "" {
						ui.Text(k.unit).Style(detailText, style.TextColor(t.TextMuted), style.SingleLine(true)).Style(style.Padding(0, 0, 3, 0))
					}
				})
				ui.Box().Style(style.Grow(1))
				if k.speed > 0 {
					figure(humanSpeed(k.speed)).Style(detailText, style.FontWeight(600), style.TextColor(t.Accent)).Style(style.Padding(0, 0, 3, 0))
				}
			})
		})
		if len(k.bars) > 0 {
			tuneColumns(t, p, k.bars, i, k.fastest)
		} else {
			// A card with nothing measured of its own shows what it is for.
			ui.Box().Style(style.Grow(1), style.MinHeight(48), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Box().Style(style.Width(44), style.Height(44), style.Radius(22), style.Align(style.Center), style.Justify(style.Center), style.Background(t.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(icon("play")).Style(style.FontSize(20), style.TextColor(t.Accent))
				})
			})
		}
		if k.note != "" {
			ui.Text(k.note).Style(captionText, style.TextColor(t.Warning), style.SingleLine(true))
		}
	})
}

// tuneColumns draws the speed of each value tried as a column over its
// label, all as tall as the fastest allows.
func tuneColumns(t *ui.Theme, p *palette, bars []tuneBar, card int, fastest float64) {
	const gap = 8
	ui.Column().Style(style.Gap(5)).Children(func() {
		chart := ui.Box().Style(style.Height(48))
		grown := make([]*ui.Animated, len(bars))
		for j, b := range bars {
			frac := float32(0)
			if fastest > 0 {
				frac = float32(b.speed / fastest)
			}
			grown[j] = ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: 420 * time.Millisecond, Value: frac, Ease: easeStandard}},
				ui.KeyframeOptions{Delay: time.Duration(card*60+j*40) * time.Millisecond})
		}
		ui.Effect(func() {
			for _, g := range grown {
				g.Get()
			}
			chart.Repaint()
		})
		rest := p.Faint.Alpha(0.3)
		chart.Draw(func(pt *ui.Painter, r ui.Rect) {
			n := float32(len(bars))
			slot := (r.W - gap*(n-1)) / n
			w := min(slot, 22)
			pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, p.Hairline, 0)
			for j, b := range bars {
				x := r.X + float32(j)*(slot+gap) + (slot-w)/2
				h := (r.H - 2) * grown[j].Peek()
				if h <= 0 {
					continue
				}
				h = max(h, 4)
				fill := rest
				if b.chosen {
					fill = t.Accent
				} else if b.failed {
					fill = t.Warning.Alpha(0.55)
				}
				pt.Fill(ui.Rect{X: x, Y: r.Y + r.H - 2 - h, W: w, H: h}, fill, min(4, w/2))
			}
		})
		ui.Row().Style(style.Gap(gap)).Children(func() {
			for j, b := range bars {
				l := ui.Column().Key(j).Style(style.Grow(1), style.Basis(0), style.Shrink(1), style.Align(style.Center), style.Gap(1))
				if b.tip != "" {
					l.Tooltip(b.tip)
				}
				l.Children(func() {
					label := ui.Text(b.label).Style(captionText, style.FontFeatures("tnum"), style.SingleLine(true), style.Shrink(1))
					figure(humanSpeed(b.speed)).Style(captionText, style.TextColor(t.TextMuted))
					if b.chosen {
						label.Style(style.FontWeight(600), style.TextColor(t.Text))
					} else {
						label.Style(style.TextColor(t.TextMuted))
					}
				})
			}
		})
	})
}
