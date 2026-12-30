//go:build live

package webdav

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

// TestLive checks a real WebDAV server (Nextcloud, OpenList, ...). Set:
//
//	BAIDUNETGO_WEBDAV_URL=https://cloud.example.com/remote.php/dav/files/alice/
//	BAIDUNETGO_WEBDAV_ROOT=/ (optional)
//	BAIDUNETGO_WEBDAV_USER=alice
//	BAIDUNETGO_WEBDAV_PASS=app-password
//	BAIDUNETGO_WEBDAV_ALLOW_HTTP=1 (only for a plaintext test server)
func TestLive(t *testing.T) {
	rawURL := os.Getenv("BAIDUNETGO_WEBDAV_URL")
	if rawURL == "" {
		t.Skip("BAIDUNETGO_WEBDAV_URL not set")
	}
	c, err := Open(Config{
		URL:       rawURL,
		Root:      os.Getenv("BAIDUNETGO_WEBDAV_ROOT"),
		Username:  os.Getenv("BAIDUNETGO_WEBDAV_USER"),
		Password:  os.Getenv("BAIDUNETGO_WEBDAV_PASS"),
		AllowHTTP: os.Getenv("BAIDUNETGO_WEBDAV_ALLOW_HTTP") == "1",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	entries, err := c.ReadDir(ctx, "/")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("root entries: %d", len(entries))

	var files []Entry
	for _, e := range entries {
		if !e.IsDir && e.Size > 4 && e.Size <= 8<<20 {
			files = append(files, e)
		}
	}
	if len(files) == 0 {
		t.Skip("no regular file of 5 bytes to 8 MiB in the root folder")
	}
	file := files[0]
	t.Logf("reading %s (%d bytes)", file.Path, file.Size)

	dl, err := c.Download(ctx, file.Path)
	if err != nil {
		t.Fatalf("Download %s: %v", file.Path, err)
	}
	data, err := io.ReadAll(io.LimitReader(dl.Body, file.Size+1))
	dl.Close()
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(data)) != file.Size {
		t.Errorf("downloaded %d bytes, listed size %d", len(data), file.Size)
	}
	t.Logf("downloaded %d bytes", len(data))

	if len(data) <= 4 {
		t.Skip("file too small for a range check")
	}
	n := int64(min(8, len(data)-4))
	r, err := c.OpenRange(ctx, file.Path, 4, n)
	if errors.Is(err, ErrRangeIgnored) {
		t.Logf("server ignores Range: only sequential reading is possible")
		return
	}
	if err != nil {
		t.Fatalf("OpenRange: %v", err)
	}
	got, err := io.ReadAll(io.LimitReader(r.Body, n+1))
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data[4:4+n]) {
		t.Errorf("range bytes differ: got %q, want %q", got, data[4:4+n])
	}
	t.Logf("range supported: bytes 4-%d match", 4+n-1)
}
