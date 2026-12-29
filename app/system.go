package app

import (
	"math"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/pengstem/NetdiskGo/internal/transfer"
)

// systemState is what the app has told the system, and heard from it.
type systemState struct {
	pendingNotification func() // navigation requested before the first sign-in
	offline             bool   // the computer has no network
	asleep              bool   // the computer sleeps, or just woke

	badge    int              // the count on the Dock icon
	progress mygo.ProgressBar // the bar on it, rounded to hundredths
	awake    func()           // releases keeping the computer awake
}

// watchSystem follows the network and sleep, holding transfers while the
// computer is offline or asleep and going on once it is back.
func (a *App) watchSystem() {
	if a.win == nil {
		return
	}
	a.sys.offline = !mygo.Network.Status().Online
	mygo.Network.OnChanged(func(s mygo.NetworkStatus) {
		a.update(func() {
			if a.sys.offline == !s.Online {
				return
			}
			a.sys.offline = !s.Online
			if a.activeTransfers() > 0 {
				if a.sys.offline {
					a.toast("网络已断开，传输会在恢复后继续", "")
				} else {
					a.toast("网络已恢复，继续传输", "success")
				}
			}
			a.holdTransfers()
		})
	})
	mygo.Power.OnSuspend(func() {
		a.update(func() {
			a.sys.asleep = true
			a.holdTransfers()
		})
	})
	mygo.Power.OnResume(func() {
		// Give Wi-Fi a moment to join again; if it stays down, the
		// network's change holds the transfers on.
		time.AfterFunc(3*time.Second, func() {
			a.update(func() {
				a.sys.asleep = false
				a.holdTransfers()
			})
		})
	})
}

// holdTransfers holds the queue while the computer is offline or asleep.
func (a *App) holdTransfers() {
	if a.xfer == nil {
		return
	}
	if a.sys.offline || a.sys.asleep {
		a.xfer.Hold()
	} else {
		a.xfer.Unhold()
	}
}

// showTransfers puts the transfers on the Dock icon, a count and a bar,
// and keeps the computer from sleeping while they run.
func (a *App) showTransfers(tasks []transfer.Task) {
	if a.win == nil {
		return
	}
	n, frac := transferProgress(tasks)
	if n != a.sys.badge {
		a.sys.badge = n
		mygo.App.SetBadgeCount(n)
	}
	// Cache the displayed value: starting or stopping at zero percent
	// still changes whether the launcher shows a bar.
	bar := mygo.ProgressBar{}
	if n > 0 {
		bar.Value = max(math.Floor(frac*100)/100, 0.01)
	}
	if bar != a.sys.progress {
		a.sys.progress = bar
		a.win.SetProgressBar(bar)
	}
	switch {
	case n > 0 && a.sys.awake == nil:
		a.sys.awake = mygo.Power.KeepAwake("正在传输文件", false)
	case n == 0 && a.sys.awake != nil:
		a.sys.awake()
		a.sys.awake = nil
	}
}

// transferProgress returns how many tasks are running or waiting, and the
// fraction of their bytes done.
func transferProgress(tasks []transfer.Task) (int, float64) {
	n := 0
	var done, size int64
	for _, t := range tasks {
		if t.State != transfer.Running && t.State != transfer.Queued {
			continue
		}
		n++
		if t.Size > 0 {
			done += min(max(t.Done, 0), t.Size)
			size += t.Size
		}
	}
	if size == 0 {
		return n, 0
	}
	return n, float64(done) / float64(size)
}

func transferNotification(uk int64, t transfer.Task) mygo.NotificationOptions {
	title, target, reveal := "下载完成", "file:"+t.Local, "在文件夹中显示"
	if t.Kind == transfer.Upload {
		title, target, reveal = "上传完成", "dir:"+t.Remote, "在网盘中显示"
	}
	return mygo.NotificationOptions{
		ID: strconv.FormatInt(uk, 10) + ":" + target, Title: title, Body: t.Name, Group: "transfers",
		Actions: []mygo.NotificationAction{
			{ID: "reveal", Title: reveal, Foreground: true},
			{ID: "completed", Title: "查看已完成", Foreground: true},
		},
	}
}

// Notification also handles clicks on older notifications, whose dir:
// target was already the parent directory.
func (a *App) Notification(id string) { a.NotificationAction(id, "reveal") }

func (a *App) NotificationAction(id, action string) {
	kind, arg, _ := strings.Cut(id, ":")
	uk, err := strconv.ParseInt(kind, 10, 64)
	if err == nil {
		kind, arg, _ = strings.Cut(arg, ":")
		if kind == "dir" {
			arg = path.Dir(arg)
		}
	}
	if arg == "" || (kind != "file" && kind != "dir") || (action != "reveal" && action != "completed") {
		return
	}
	if action == "reveal" && kind == "file" {
		mygo.Shell.ShowItemInFolder(arg)
		return
	}
	open := func() {
		if err == nil && uk != a.sess.user.UK {
			a.toast("这条通知来自其他网盘账号", "")
			return
		}
		if action == "completed" {
			a.openTransfers(1)
		} else {
			a.closePreview()
			a.router.Push(filesRoute(arg))
		}
	}
	if a.win != nil {
		a.ShowWindow()
	}
	if a.phase == phaseBooting {
		a.sys.pendingNotification = open
	} else if a.phase == phaseReady {
		a.update(func() {
			if a.phase == phaseReady {
				open()
			}
		})
	}
}
