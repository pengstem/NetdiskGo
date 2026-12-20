// Command legacy forwards pre-0.17 shortcuts and updater restarts to NetdiskGo.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	self, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(self), "NetdiskGo.exe"), os.Args[1:]...)
	if err := cmd.Start(); err != nil {
		os.Exit(1)
	}
	// Let the real app own the session and future updates.
	cmd.Process.Release()
}
