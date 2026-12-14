package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestCloseToTraySetting(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	a, tt, _ := signedIn(t)
	if a.settings.CloseToTray {
		t.Fatal("closing to tray must be opt-in")
	}
	a.router.Push("/settings")
	label := "关闭窗口时隐藏到" + trayName()
	waitFor(t, tt, label)
	for _, want := range []bool{true, false} {
		tt.Advance(time.Second)
		sw, ok := tt.AccessByRole(ui.RoleSwitch, label)
		if !ok || sw.Offscreen {
			t.Fatal("missing tray switch")
		}
		r := sw.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if a.settings.CloseToTray != want || loadSettings().CloseToTray != want {
			t.Fatalf("expected CloseToTray=%t after toggle", want)
		}
	}
}
