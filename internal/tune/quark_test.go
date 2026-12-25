package tune

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

type quarkProbeDisk struct {
	data     []byte
	used     atomic.Int64
	badRange bool
}

func (*quarkProbeDisk) List(context.Context, string, baidu.Order) ([]baidu.File, error) {
	return []baidu.File{{Path: "/private1", Size: 24 << 20}, {Path: "/private2", Size: 24 << 20}}, nil
}

func (*quarkProbeDisk) DownloadURL(_ context.Context, path string) (string, error) {
	return "https://example.invalid" + path + "?signature", nil
}

func (d *quarkProbeDisk) Fetch(_ context.Context, _ string, off, n int64) (*http.Response, error) {
	if off < 0 || off+n > 24<<20 || n > int64(len(d.data)) || n <= 0 {
		return nil, errors.New("bad range")
	}
	d.used.Add(n)
	code := http.StatusPartialContent
	if d.badRange {
		code = http.StatusOK
	}
	return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(d.data[:n]))}, nil
}

func TestProbeQuark(t *testing.T) {
	for _, vip := range []int{0, 2} {
		d := &quarkProbeDisk{data: make([]byte, 4<<20)}
		r, err := ProbeQuark(t.Context(), d, vip, time.Second, func(string) {})
		if err != nil {
			t.Fatal(err)
		}
		want := 3
		if vip > 0 {
			want = 4
		}
		if len(r.Threads) != want || len(r.Blocks) != 3 || len(r.Files) != 2 || len(r.Upload) != 0 || len(r.Hosts) != 0 || d.used.Load() > 512<<20 || r.Total(QuarkConfig(r)) <= 0 {
			t.Fatalf("measurement: %+v, read %d", r, d.used.Load())
		}
		data, err := json.Marshal(r)
		if err != nil || bytes.Contains(data, []byte("private")) || bytes.Contains(data, []byte("signature")) {
			t.Fatal("probe persisted file details", err)
		}
	}
}

func TestQuarkFailedProbe(t *testing.T) {
	d := &quarkProbeDisk{data: make([]byte, 4<<20), badRange: true}
	if _, err := ProbeQuark(t.Context(), d, 2, time.Second, func(string) {}); err == nil {
		t.Fatal("unusable responses counted as speed")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ProbeQuark(ctx, d, 2, time.Second, func(string) {}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost", err)
	}
}

func TestQuarkConfig(t *testing.T) {
	r := &Result{Threads: []Sample{{Value: 2, Speed: 9 << 20}, {Value: 4, Speed: 10 << 20}, {Value: 8, Speed: 20 << 20, Errors: 1}},
		Blocks: []Sample{{Value: 1 << 20, Speed: 10 << 20}, {Value: 4 << 20, Speed: 20 << 20, Errors: 1}},
		Files:  []Sample{{Value: 1, Speed: 10 << 20}, {Value: 2, Speed: 7 << 20}}}
	if cfg := QuarkConfig(r); cfg.Threads != 2 || cfg.Ahead != 2 || cfg.Parallel != 1 || cfg.Upload != 4 || cfg.Block != 1<<20 {
		t.Fatal(cfg)
	}
}
