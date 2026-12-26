// Command appicon renders the same Fold-N4 artwork the app shows at sign-in.
// Run it from the repository root with resvg on PATH after changing the SVG.
package main

import (
	"log"
	"os"
	"os/exec"
)

func main() {
	cmd := exec.Command("resvg", "-w", "1024", "app/icons/netdiskgo.svg", "resources/icon.png")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
