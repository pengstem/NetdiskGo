package app

import (
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/transfer"
)

func TestTransferProgress(t *testing.T) {
	n, frac := transferProgress([]transfer.Task{
		{State: transfer.Running, Size: 300, Done: 150},
		{State: transfer.Queued, Size: 100},
		{State: transfer.Done, Size: 1000, Done: 1000}, // over: not counted
		{State: transfer.Paused, Size: 1000, Done: 10},
		{State: transfer.Queued}, // a size not known yet
	})
	if n != 3 || frac != 150.0/400 {
		t.Fatalf("got %d tasks at %v, want 3 at %v", n, frac, 150.0/400)
	}
	if n, frac := transferProgress(nil); n != 0 || frac != 0 {
		t.Fatalf("no tasks: %d at %v", n, frac)
	}
}

func TestTransfersWaitWhileOffline(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.settings.DownloadDir = t.TempDir()
	a.sys.offline = true
	a.holdTransfers()
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "读我.txt")
	a.download(a.listings["/文档"].files)
	time.Sleep(200 * time.Millisecond)
	tt.Advance(100 * time.Millisecond)
	if len(a.transfers.tasks) != 4 {
		t.Fatalf("tasks %+v", a.transfers.tasks)
	}
	for _, task := range a.transfers.tasks {
		if task.State != transfer.Queued {
			t.Fatalf("%s is %v offline, want queued", task.Name, task.State)
		}
	}
	for _, action := range []struct {
		id   string
		want transfer.State
	}{{"pause", transfer.Paused}, {"resume", transfer.Queued}} {
		menu := a.trayMenu()
		item := menu.ItemByID(action.id)
		if item == nil || menu.ItemByID("transfers").Label != "查看传输 · 4 项未完成" {
			t.Fatalf("unexpected tray menu before %s", action.id)
		}
		item.Click(item, nil)
		waitUntil(t, tt, action.id, func() bool {
			for _, task := range a.transfers.tasks {
				if task.State != action.want {
					return false
				}
			}
			return true
		})
	}
	a.sys.offline = false
	a.holdTransfers()
	deadline := time.Now().Add(10 * time.Second)
	for {
		time.Sleep(20 * time.Millisecond)
		tt.Advance(50 * time.Millisecond)
		done := 0
		for _, task := range a.transfers.tasks {
			if task.State == transfer.Done {
				done++
			}
		}
		if done == 4 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("back online, downloads %+v", a.transfers.tasks)
		}
	}
}

func TestTransferNotificationActions(t *testing.T) {
	a, tt, _ := signedIn(t)
	uk := a.sess.user.UK
	upload := transfer.Task{Kind: transfer.Upload, Remote: "/文档/a:b.txt", Name: "a:b.txt"}
	note := transferNotification(uk, upload)
	if len(note.Actions) != 2 || note.Actions[0].Title != "在网盘中显示" {
		t.Fatalf("upload actions: %+v", note.Actions)
	}
	a.NotificationAction(note.ID, note.Actions[0].ID)
	waitFor(t, tt, "读我.txt")
	a.open(fileNamed(t, a, "/文档", "读我.txt"))
	download := transferNotification(uk, transfer.Task{Kind: transfer.Download, Local: "C:/dir/a.txt"})
	if len(download.Actions) != 2 || download.Actions[0].Title != "在文件夹中显示" {
		t.Fatalf("download actions: %+v", download.Actions)
	}
	a.NotificationAction(download.ID, download.Actions[1].ID)
	waitFor(t, tt, "已完成 0")
	if a.transfers.tab != 1 || a.pv != nil {
		t.Fatal("completed transfers hidden after notification action")
	}
	a.Notification(transferNotification(uk+1, upload).ID)
	waitFor(t, tt, "这条通知来自其他网盘账号")
	if a.router.Path() != "/transfers" {
		t.Fatal("another account's notification changed the current folder")
	}
	a.Notification("dir:/照片")
	waitFor(t, tt, "IMG_2310.jpg")
}
