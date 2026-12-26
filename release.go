//go:build netdiskgo_release

package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
)

func standaloneDev() bool {
	// Do not let a development script fall through to the real account.
	if os.Getenv("BAIDUNETGO_FAKE") != "" || os.Getenv("BAIDUNETGO_SELFTEST") != "" || os.Getenv("BAIDUNETGO_CAPTURE") != "" {
		log.Fatal("开发模式需要使用开发版 NetdiskGo")
	}
	return false
}
func selfTest() bool              { return false }
func captureOnStart(*mygo.Window) {}
