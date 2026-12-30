// NetdiskGo is a native desktop client for Baidu and Quark Drive.
package main

import (
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans" // MyGo's own strings in Chinese
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/app"
)

func main() {
	// The interface is written in Chinese: MyGo's own controls and menus
	// speak it too.
	mygo.App.SetLanguages("zh-Hans")
	// One name however it is launched, so that go run, mygo dev and the
	// packaged app share the session and settings.
	mygo.App.SetName("NetdiskGo")
	// Keep existing encrypted sessions, preferences and transfer queues in place.
	if base, err := mygo.App.Path(mygo.PathAppData); err == nil {
		legacy := filepath.Join(base, "BaiduNetGo")
		if info, err := os.Stat(legacy); err == nil && info.IsDir() {
			mygo.App.SetPath(mygo.PathUserData, legacy)
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" {
		if err := app.ServeMCP(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if selfTest() {
		if err := mygo.App.Run(); err != nil {
			log.Fatal(err)
		}
		return
	}
	// One window at a time: two would run the same transfers into the
	// same files. A later launch brings the first forward instead. Runs
	// against the pretend netdisk, or capturing for scripts, may go
	// beside it.
	alone := standaloneDev()
	if !alone && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if !alone {
		// A second instance and command-line tools must not count as
		// failed starts. Cover initialization before App.Run as well.
		mygo.Updater.JudgeStart()
	}
	a := app.New()
	if !alone {
		// MyGo checks shortly after launch. Suppress its daily polling
		// after a successful check, leaving manual checks available.
		mygo.Use(updater.New(updater.Options{Language: "zh-Hans", Interval: math.MaxInt64}))
		a.CheckForUpdates = updater.CheckForUpdates
	}
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.Shutdown() })
	// Before Run, to hear of a click that launched the app.
	mygo.App.OnNotificationClick(a.Notification)
	mygo.App.OnNotificationAction(a.NotificationAction)
	mygo.App.WhenReady(func() {
		if !alone && runtime.GOOS == "darwin" {
			// Keep Check for Updates available before sign-in, too.
			mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
				{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleAbout}, updater.MenuItem(), mygo.Separator(),
					{Role: mygo.RoleServices}, mygo.Separator(),
					{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
					mygo.Separator(), {Role: mygo.RoleQuit},
				}},
				{Role: mygo.RoleFileMenu}, {Role: mygo.RoleEditMenu},
				{Role: mygo.RoleViewMenu}, {Role: mygo.RoleWindowMenu},
			}))
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "NetdiskGo",
			Width:     1180,
			Height:    760,
			MinWidth:  780,
			MinHeight: 540,
			StateKey:  "main",
			// A native window: the traffic lights inset over the sidebar,
			// which shows the window's translucent material (macOS,
			// Windows 11) where it draws no background.
			// macOS takes the traffic lights' place rather than the
			// height: 16 + 2×18 makes them a 52 DIP bar, centered in it.
			TitleBarStyle:        mygo.TitleBarHiddenInset,
			TrafficLightPosition: &mygo.Point{X: 20, Y: 18},
			TitleBarHeight:       52,
			Vibrancy:             mygo.VibrancySidebar,
			Content:              ui.View(a.View),
		})
		a.Attach(win)
		mygo.App.OnSecondInstance(func([]string, string) {
			a.ShowWindow()
		})
		captureOnStart(win)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
