package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
)

// TestThumbSizes fetches list icons small and grid tiles larger, showing
// the small one while the larger comes.
func TestThumbSizes(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.router.Push(filesRoute("/照片"))
	waitFor(t, tt, "IMG_2310.jpg")
	settle(tt)
	f := fileNamed(t, a, "/照片", "IMG_2310.jpg")
	if e := a.thumbs.entries[thumbKeyOf(&f, true)]; e == nil || e.bmp == nil {
		t.Fatal("the list fetched no small thumbnail")
	}
	if a.thumbs.entries[thumbKeyOf(&f, false)] != nil {
		t.Error("the list fetched a large thumbnail")
	}
	if a.thumb(&f, 124) == nil {
		t.Error("the small one does not stand in for the large")
	}
}

// TestThumbDiskCache keeps thumbnails on disk, read back without the
// netdisk, and trims the disk to its limit, oldest first.
func TestThumbDiskCache(t *testing.T) {
	a, _, _ := signedIn(t)
	files, err := a.sess.client.List(context.Background(), "/照片", baidu.Order{})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(files, func(f baidu.File) bool { return f.Thumb != "" })
	if i < 0 {
		t.Fatal("no thumbnails listed")
	}
	f := files[i]
	th := &thumbs{dir: t.TempDir()}
	job := thumbJob{key: thumbKeyOf(&f, false), url: f.Thumb, c: a.sess.client, wanted: new(atomic.Uint64)}
	if th.fetch(context.Background(), job) == nil {
		t.Fatal("not fetched")
	}
	job.url = "http://127.0.0.1:1/gone"
	if th.fetch(context.Background(), job) == nil {
		t.Fatal("not read from disk")
	}

	dir := t.TempDir()
	for i, age := range []time.Duration{3 * time.Hour, time.Hour, 2 * time.Hour} {
		p := filepath.Join(dir, string(rune('a'+i)))
		os.WriteFile(p, make([]byte, 100), 0o600)
		then := time.Now().Add(-age)
		os.Chtimes(p, then, then)
	}
	trimThumbs(dir, 250)
	left, _ := os.ReadDir(dir)
	if len(left) != 1 || left[0].Name() != "b" {
		t.Errorf("left %v", left)
	}
}

// TestThumbsNewestFirst fetches the thumbnails asked for last first: the
// rows on screen after a fast scroll, not those scrolled past.
func TestThumbsNewestFirst(t *testing.T) {
	th := &thumbs{}
	th.more = sync.NewCond(&th.mu)
	for i := range 3 {
		th.pending = append(th.pending, thumbJob{key: thumbKey{fsid: int64(i)}})
	}
	for _, want := range []int64{2, 1, 0} {
		if job, _ := th.next(); job.key.fsid != want {
			t.Fatalf("took %d, want %d", job.key.fsid, want)
		}
	}
}

func TestThumbDecodeSizes(t *testing.T) {
	data := fakepan.SamplePNG(1, 600, 900)
	for _, tc := range []struct {
		small bool
		w, h  int
	}{{true, 96, 144}, {false, 320, 480}} {
		bmp, err := (thumbKey{small: tc.small}).decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if w, h := bmp.Size(); w != tc.w || h != tc.h {
			t.Errorf("thumbnail %d×%d, want %d×%d", w, h, tc.w, tc.h)
		}
	}
	bmp, err := decodeSmallBitmap(fakepan.SamplePNG(2, 75, 50), avatarPixels)
	if err != nil {
		t.Fatal(err)
	}
	if w, h := bmp.Size(); w != 75 || h != 50 {
		t.Errorf("enlarged a small avatar to %d×%d", w, h)
	}
}

func TestThumbPixelBudget(t *testing.T) {
	// Share the test bitmap so accounting for a full cache is cheap.
	bmp, err := (thumbKey{}).decode(fakepan.SamplePNG(1, 480, 480))
	if err != nil {
		t.Fatal(err)
	}
	th := &thumbs{entries: make(map[thumbKey]*thumbEntry)}
	for id := int64(1); th.pixels <= thumbCachePixels; id++ {
		th.entries[thumbKey{fsid: id}] = &thumbEntry{bmp: bmp, state: thumbReady, wanted: new(atomic.Uint64), used: uint64(id)}
		th.pixels += 480 * 480
	}
	latest := thumbKey{fsid: int64(len(th.entries))}
	visible := thumbKey{fsid: 1}
	th.entries[visible].wanted.Store(1)
	th.evict()
	if th.entries[visible] == nil || th.entries[latest] == nil || th.entries[thumbKey{fsid: 2}] != nil {
		t.Fatal("eviction did not keep the visible and most recent posters")
	}
	if th.pixels > thumbCachePixels || th.pixels != len(th.entries)*480*480 {
		t.Fatalf("%d pixels left for %d posters", th.pixels, len(th.entries))
	}
}

func TestHiddenThumbCache(t *testing.T) {
	a := New()
	th := &thumbs{entries: make(map[thumbKey]*thumbEntry)}
	a.thumbs = th
	bmp, err := (thumbKey{}).decode(fakepan.SamplePNG(1, 480, 480))
	if err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		e := &thumbEntry{state: thumbReady, bmp: bmp, wanted: new(atomic.Uint64)}
		if i < 8 {
			e.wanted.Store(1)
		}
		th.entries[thumbKey{fsid: int64(i)}] = e
		th.pixels += 480 * 480
	}
	pending := thumbKey{fsid: 100}
	th.entries[pending] = &thumbEntry{state: thumbQueued, wanted: new(atomic.Uint64)}
	tt := ui.NewTester(a.trimHiddenThumbs, 100, 100)
	defer tt.Close()
	a.hidden.Set(true)
	tt.Advance(10 * time.Second)
	a.hidden.Set(false)
	tt.Advance(25 * time.Second)
	if len(th.entries) != 101 {
		t.Fatal("trimmed on a short hide")
	}
	a.hidden.Set(true)
	tt.Advance(31 * time.Second)
	if th.pixels != 8*480*480 || len(th.entries) != 9 || th.entries[pending] == nil {
		t.Fatalf("retained %d entries and %d pixels", len(th.entries), th.pixels)
	}
}
