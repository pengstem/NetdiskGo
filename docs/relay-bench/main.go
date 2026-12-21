// Run from the repository root with go run ./docs/relay-bench.
// Measure the production relay in isolation. Neither endpoint uses a real account.
package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

const mib = 1 << 20

type memory struct{ size int64 }

func (m memory) DownloadURL(context.Context, string) (string, error) { return "memory", nil }
func (m memory) Fetch(_ context.Context, _ string, off, n int64) (*http.Response, error) {
	h := make(http.Header)
	h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, m.size))
	return &http.Response{StatusCode: 206, Header: h, ContentLength: n, Body: io.NopCloser(bytes.NewReader(block[:n]))}, nil
}

var block [mib]byte

func run(size int64) (float64, float64) {
	r := remote.Relay{Source: memory{size}, Size: size}
	runtime.GC()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	before := mem.TotalAlloc
	start := time.Now()
	var received int64
	_, err := r.Parts(context.Background(), 4*mib, func(_ context.Context, _ int, off int64, part []byte) (string, error) {
		if off != received {
			panic("unexpected offset")
		}
		received += int64(len(part))
		return fmt.Sprintf("%x", md5.Sum(part)), nil
	})
	elapsed := time.Since(start).Seconds()
	runtime.ReadMemStats(&mem)
	if err != nil || received != size {
		panic(fmt.Sprint(err, received))
	}
	return float64(size) / mib / elapsed, float64(mem.TotalAlloc-before) / mib
}

func main() {
	for i := range block {
		block[i] = byte(i)
	}
	for _, n := range []int64{64, 512} {
		run(n * mib)
		var rates, allocs []float64
		for range 5 {
			rate, alloc := run(n * mib)
			rates = append(rates, rate)
			allocs = append(allocs, alloc)
		}
		slices.Sort(rates)
		slices.Sort(allocs)
		fmt.Printf("%d MiB: median %.1f MiB/s (%.1f–%.1f), median cumulative allocations %.2f MiB\n", n, rates[2], rates[0], rates[4], allocs[2])
	}
}
