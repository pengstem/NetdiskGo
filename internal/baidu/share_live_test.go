//go:build live

package baidu_test

import (
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// BAIDUNETGO_SHARE='https://pan.baidu.com/s/1…?pwd=abcd' go test -tags live ./internal/baidu -run LiveShare -v
// Opens someone's share, reads a folder of it, and saves its first item
// into a folder it deletes afterwards.
func TestLiveShare(t *testing.T) {
	text := os.Getenv("BAIDUNETGO_SHARE")
	if text == "" {
		t.Skip("needs BAIDUNETGO_SHARE and BaiduPCS-Go's login")
	}
	link, pwd, ok := baidu.ParseShareLink(text)
	if !ok {
		t.Fatal("not a share link")
	}
	c := liveClient(t)
	ctx := t.Context()
	if _, err := c.OpenShare(ctx, link, "zz99"); !errors.Is(err, baidu.ErrSharePassword) {
		t.Errorf("wrong password: %v", err)
	}
	if _, err := c.OpenShare(ctx, "https://pan.baidu.com/s/1AAAAAAAAAAAAAAAAAAAAAA", "abcd"); !errors.Is(err, baidu.ErrShareGone) {
		t.Errorf("no such link: %v", err)
	}
	s, err := c.OpenShare(ctx, link, pwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Files) == 0 || s.Owner == "" {
		t.Fatal("nothing shared, or no owner")
	}
	if u, err := c.User(ctx); err == nil && !s.Mine && s.Avatar == u.Avatar {
		t.Errorf("the sharer's photo is the account's own: %s", s.Avatar)
	}
	for _, f := range s.Files {
		if f.IsDir {
			if _, err := c.SharedDir(ctx, s, f.Path); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	box := "/BaiduNetGo自检-share-" + strconv.FormatInt(time.Now().Unix(), 10)
	if err := c.Mkdir(ctx, box); err != nil {
		t.Fatal(err)
	}
	defer c.Delete(ctx, []string{box})
	n, err := c.SaveShared(ctx, s, []int64{s.Files[0].FsID}, box)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.List(ctx, box, baidu.Order{})
	if err != nil || len(got) != 1 || got[0].Name != s.Files[0].Name {
		t.Fatalf("saved %d, found %+v %v", n, got, err)
	}
}
