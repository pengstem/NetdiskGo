//go:build live

package quark

import (
	"os"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// TestLiveShare is strictly read-only and uses no saved credentials.
func TestLiveShare(t *testing.T) {
	link := os.Getenv("NETDISKGO_QUARK_SHARE")
	if link == "" {
		t.Skip("set NETDISKGO_QUARK_SHARE to a public Quark share URL")
	}
	c := Open(baidu.Credentials{})
	s, err := c.OpenShare(t.Context(), link, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ShareAccess.(*sharedLink).selection(baidu.FileIDs(s.Files)); err != nil {
		t.Fatal(err)
	}
	t.Logf("root entries %d, author %t, avatar %t", len(s.Files), s.Owner != "", s.Avatar != "")
	for _, f := range s.Files {
		if f.IsDir {
			fs, err := s.ReadDir(t.Context(), f.Path)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("child entries %d", len(fs))
			break
		}
	}
}
