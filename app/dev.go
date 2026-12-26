//go:build !netdiskgo_release

package app

import (
	"os"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

type demoServer = *fakepan.Server

func devEnv(key string) string { return os.Getenv(key) }

func (a *App) bootDemo() bool {
	if os.Getenv("BAIDUNETGO_FAKE") != "" {
		srv := fakepan.New()
		a.fake = true
		go a.signInWith(baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 1}, srv.URL), false)
		return true
	}
	return false
}

func (r *relayState) addDemoDisk() {
	r.demo = fakepan.New()
	provider := quark.Provider
	if r.src.provider == provider {
		provider = ""
	}
	r.disks = append(r.disks, &relayDisk{uk: 43, provider: provider, name: "演示账号二", dir: "/", client: baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 2}, r.demo.URL), verified: true})
}
