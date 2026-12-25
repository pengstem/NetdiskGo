package tune

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

const quarkMinSize = 24 << 20

// Quark's download API returns a single URL. Never probe uploads or
// self-transfers, and keep file paths and signed links out of settings.
type quarkDisk interface {
	Lister
	remote.Source
}

// QuarkConfig keeps the existing defaults for unmeasured settings.
func QuarkConfig(r *Result) Config {
	cfg := Config{Threads: 4, Parallel: 2, Upload: 4, Block: DefaultBlock, Ahead: 4}
	if r == nil {
		return cfg
	}
	if n := fewest(r.Threads, .9); n > 0 {
		cfg.Threads = int(n)
		cfg.Ahead = pickAhead(r.Threads, cfg.Threads)
	}
	if b := pickBlock(r.Blocks); b > 0 {
		cfg.Block = b
	}
	if p := pickFiles(r.Files); p > 0 {
		cfg.Parallel = p
	}
	return cfg
}

// ProbeQuark uses fixed byte budgets so extra workers never overshoot:
// two passes of up to 4×32 MiB, 2×32 MiB and 1×64 MiB each.
func ProbeQuark(ctx context.Context, c quarkDisk, vip int, per time.Duration, stage func(string)) (*Result, error) {
	if stage == nil {
		stage = func(string) {}
	}
	stage("查找测速文件")
	files, err := findFiles(ctx, c, quarkMinSize, quarkMinSize, 2)
	if err != nil {
		return nil, err
	}
	stage("获取下载链接")
	var links []*remote.Link
	for _, f := range files {
		u, err := c.DownloadURL(ctx, f.Path)
		if err == nil && u != "" {
			links = append(links, &remote.Link{Source: c, Path: f.Path, URL: u, Expired: baidu.Expired})
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, errors.New("无法获取夸克测速文件的下载链接")
	}
	r := &Result{Version: Version, At: time.Now()}
	counts := []int{1, 2, 4, 8}
	if vip <= 0 {
		counts = counts[:3]
	}
	const baseline = 2 << 20
	stage("每个文件的连接数")
	r.Threads = sweep(ctx, len(counts), true, func(i int) Sample {
		return measureQuark(ctx, links[:1], counts[i], baseline, 32<<20, per)
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	threads := QuarkConfig(r).Threads
	var base Sample
	for _, s := range r.Threads {
		if int(s.Value) == threads && s.Errors == 0 && s.Speed > 0 {
			base = s
		}
	}
	if base.Speed == 0 {
		return nil, errors.New("没有稳定的下载连接，请稍后重测")
	}
	stage("请求块大小")
	blocks := []int64{1 << 20, 4 << 20}
	samples := sweep(ctx, len(blocks), false, func(i int) Sample {
		s := measureQuark(ctx, links[:1], threads, blocks[i], 32<<20, per)
		s.Value = blocks[i]
		return s
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	base.Value = baseline
	r.Blocks = []Sample{samples[0], base, samples[1]}
	if len(links) == 2 {
		stage("同时传输的文件数")
		block := pickBlock(r.Blocks)
		one := Sample{Value: 1, Speed: speedOf(r.Blocks, block)}
		two := sweep(ctx, 1, false, func(int) Sample {
			s := measureQuark(ctx, links, threads, block, 32<<20, per)
			s.Value = 2
			return s
		})
		r.Files = append([]Sample{one}, two...)
	}
	return r, ctx.Err()
}

// Each file gets an independent queue and a hard limit. A slow file
// cannot consume another's slots. Count partial reads at the deadline.
func measureQuark(ctx context.Context, links []*remote.Link, threads int, block, budget int64, per time.Duration) Sample {
	ctx, cancel := context.WithTimeout(ctx, per)
	defer cancel()
	var got atomic.Int64
	var failed atomic.Int32
	var wg sync.WaitGroup
	start := time.Now()
	for _, link := range links {
		wg.Go(func() {
			err := remote.ForEach(ctx, int(budget/block), threads, func(ctx context.Context, i int) error {
				// All candidates are at least 24 MiB. Cycle only over whole blocks.
				off := int64(i) * block % quarkMinSize
				resp, _, err := link.Fetch(ctx, off, block)
				if err != nil {
					return err
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusPartialContent {
					return errors.New("下载服务器未返回分块")
				}
				n, err := io.CopyN(io.Discard, resp.Body, block)
				got.Add(n)
				return err
			})
			if err != nil && ctx.Err() == nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	s := Sample{Value: int64(threads), Bytes: got.Load(), Errors: int(failed.Load())}
	if elapsed := time.Since(start).Seconds(); elapsed > 0 {
		s.Speed = float64(s.Bytes) / elapsed
	}
	return s
}
