//go:build live

package baidu_test

import (
	"io"
	"net/http"
	"os/exec"
	"path"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/pcsimport"
	"github.com/pengstem/NetdiskGo/internal/player"
	"github.com/pengstem/NetdiskGo/internal/stream"
	"github.com/pengstem/NetdiskGo/internal/tune"
)

func liveClient(t *testing.T) *baidu.Client {
	t.Helper()
	acc, err := pcsimport.Find()
	if err != nil {
		t.Skip(err)
	}
	return baidu.Open(acc.Creds)
}

func TestLiveVIP(t *testing.T) {
	u, err := liveClient(t).User(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if u.VIP < 0 || u.VIP > 2 {
		t.Fatalf("unknown membership level %d", u.VIP)
	}
	t.Logf("VIP=%d label=%s until=%s avatar=%v", u.VIP, u.VIPLabel(), u.VIPUntil.Format("2006-01-02"), u.Avatar != "")
}

func liveFile(t *testing.T, c *baidu.Client) baidu.File {
	t.Helper()
	f, err := tune.FindFile(t.Context(), c, 10<<20)
	if err != nil {
		t.Skip(err)
	}
	return f
}

func TestLiveRange(t *testing.T) {
	c := liveClient(t)
	u, err := c.DownloadURL(t.Context(), liveFile(t, c).Path)
	if err != nil {
		t.Fatal(err)
	}
	const size = 1 << 20
	resp, err := c.Fetch(t.Context(), u, size, size)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatal(resp.Status)
	}
	if n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, size+1)); err != nil || n != size {
		t.Fatalf("range read %d bytes, %v", n, err)
	}
}

func TestLiveMPVBig(t *testing.T) {
	c := liveClient(t)
	f := liveFile(t, c)
	srv, err := stream.Start(c, baidu.Expired)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	mpv, err := player.MPV.Find("")
	if err != nil {
		t.Skip(err)
	}
	args := append([]string{"--ao=null", "--vo=null", "--no-config", "--length=3", "--msg-level=all=warn"}, player.MPV.Args(srv.URL(f.Path, f.Size), "t")...)
	out, err := exec.Command(mpv, args...).CombinedOutput()
	// mpv's output holds the stream URL: report only whether it played.
	if err != nil {
		t.Errorf("mpv on %s: %v (%d bytes of output)", path.Ext(f.Name), err, len(out))
	}
}

// go test -tags live ./internal/baidu -run LiveProbe -v
func TestLiveProbe(t *testing.T) {
	c := liveClient(t)
	ctx := t.Context()
	files, err := tune.FindFiles(ctx, c, 256<<20, 2)
	if err != nil {
		t.Skip(err)
	}
	r, err := tune.Probe(ctx, c, files, tune.Options{VIP: 2, Per: 8 * time.Second, Budget: 1500 << 20, Upload: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range [][]tune.Sample{r.Hosts, r.Threads, r.Blocks, r.Files, r.Upload} {
		for _, s := range g {
			t.Logf("%s %d %6.2f MB/s 错误 %d %s", s.Host, s.Value, s.Speed/(1<<20), s.Errors, s.Err)
		}
	}
	t.Logf("%+v", tune.Recommend(2, r))
	// The upload probe never finished its upload: nothing is left.
	root, err := c.List(ctx, "/", baidu.Order{})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range root {
		if f.Name == ".baidunetgo-probe" {
			t.Error("upload probe left a file")
		}
	}
}
