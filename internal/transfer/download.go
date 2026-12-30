package transfer

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

const (
	partExt      = ".bngdl"
	metaExt      = ".json"
	defaultBlock = 4 << 20
)

// partMeta is what a download has done, beside its part file, to resume.
type partMeta struct {
	Remote string `json:"remote"`
	ETag   string `json:"etag,omitempty"`
	Size   int64  `json:"size"`
	Block  int64  `json:"block,omitempty"` // bytes a block, 4 MB when 0
	Blocks []bool `json:"blocks"`
}

// DownloadTo streams a file into a sequential destination such as Finder.
// Validate each range before handing bytes to a writer that cannot seek.
func (m *Manager) DownloadTo(ctx context.Context, w io.Writer, path string, size int64, etag string) error {
	if size < 0 {
		return errors.New("未知文件大小")
	}
	src := remote.FileSource(m.nd, size, etag)
	link := remote.FileLink(src, m.expired, path, size)
	buf := make([]byte, min(size, 1<<20))
	for off := int64(0); off < size; {
		if err := ctx.Err(); err != nil {
			return err
		}
		part := buf[:min(int64(len(buf)), size-off)]
		if err := link.Read(ctx, off, part, 3, 0); err != nil {
			if whole, ok := src.(remote.WholeSource); ok && off == 0 && errors.Is(err, remote.ErrRangeIgnored) {
				_, err = m.copyWhole(ctx, w, whole, path, size, nil)
			}
			return err
		}
		if err := m.down.wait(ctx, int64(len(part))); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := w.Write(part)
		if err != nil {
			return err
		}
		if n != len(part) {
			return io.ErrShortWrite
		}
		off += int64(n)
	}
	return ctx.Err()
}

// download fetches a file in blocks over several connections into a part
// file, which becomes the file once whole.
func (m *Manager) download(ctx context.Context, t *Task) error {
	if err := os.MkdirAll(filepath.Dir(t.Local), 0o755); err != nil {
		return err
	}
	src := remote.FileSource(m.nd, t.Size, t.ETag)
	whole, canStream := src.(remote.WholeSource)
	if t.Size > 0 || !canStream {
		if t.Size < 0 {
			return errors.New("未知文件大小")
		}
		err := m.downloadBlocks(ctx, t, src)
		if !canStream || !errors.Is(err, remote.ErrRangeIgnored) {
			return err
		}
	}
	// All range workers have stopped. A sequential read always restarts
	// from byte zero, so never resume using the previous block map.
	part := t.Local + partExt
	if err := os.Remove(part + metaExt); err != nil && !os.IsNotExist(err) {
		return err
	}
	t.done.Store(0)
	out, err := os.Create(part)
	if err != nil {
		return err
	}
	n, err := m.copyWhole(ctx, out, whole, t.Remote, t.Size, t.done.Store)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(part, t.Local); err != nil {
		return err
	}
	m.mu.Lock()
	t.Size = n
	m.mu.Unlock()
	return nil
}

func (m *Manager) copyWhole(ctx context.Context, out io.Writer, src remote.WholeSource, path string, size int64, progress func(int64)) (int64, error) {
	body, err := src.OpenWhole(ctx, path)
	if err != nil {
		return 0, err
	}
	defer body.Close()
	buf := make([]byte, 64<<10)
	var total int64
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			if size >= 0 && int64(n) > size-total {
				return total, remote.ErrFileChanged
			}
			if err := m.down.wait(ctx, int64(n)); err != nil {
				return total, err
			}
			if err := ctx.Err(); err != nil {
				return total, err
			}
			written, err := out.Write(buf[:n])
			if err != nil {
				return total, err
			}
			if written != n {
				return total, io.ErrShortWrite
			}
			total += int64(n)
			if progress != nil {
				progress(total)
			}
		}
		if readErr == io.EOF {
			if size >= 0 && total != size {
				return total, remote.ErrFileChanged
			}
			return total, ctx.Err()
		}
		if readErr != nil {
			return total, readErr
		}
	}
}

func (m *Manager) downloadBlocks(ctx context.Context, t *Task, src remote.Source) error {
	part, metaPath := t.Local+partExt, t.Local+partExt+metaExt
	if t.Size == 0 {
		f, err := os.Create(t.Local)
		if err == nil {
			f.Close()
		}
		return err
	}
	m.mu.Lock()
	threads, blockSize := m.Threads, m.Block
	m.mu.Unlock()
	if blockSize <= 0 {
		blockSize = defaultBlock
	}
	blocks := 1 + (t.Size-1)/blockSize
	if blocks > 1<<26 {
		return errors.New("下载分块数量过多")
	}
	n := int(blocks)
	meta := partMeta{Remote: t.Remote, ETag: t.ETag, Size: t.Size, Block: blockSize, Blocks: make([]bool, n)}
	if data, err := os.ReadFile(metaPath); err == nil {
		var saved partMeta
		if json.Unmarshal(data, &saved) == nil && saved.Size == t.Size && saved.Remote == t.Remote && saved.ETag == t.ETag {
			if saved.Block <= 0 {
				saved.Block = defaultBlock
			}
			if len(saved.Blocks) == int((t.Size+saved.Block-1)/saved.Block) {
				meta, blockSize, n = saved, saved.Block, len(saved.Blocks)
			}
		}
	}
	doneBytes := int64(0)
	remaining := n
	for i, ok := range meta.Blocks {
		if ok {
			remaining--
			doneBytes += blockLen(i, blockSize, t.Size)
		}
	}
	t.done.Store(doneBytes)
	if free, err := diskFree(filepath.Dir(t.Local)); err == nil && free < t.Size-doneBytes {
		return fmt.Errorf("下载位置的磁盘空间不足：还需 %s，只剩 %s：%w", sizeLabel(t.Size-doneBytes), sizeLabel(free), syscall.ENOSPC)
	}
	f, err := os.OpenFile(part, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if st, _ := f.Stat(); st.Size() != t.Size {
		if err := f.Truncate(t.Size); err != nil {
			f.Close()
			return err
		}
	}

	link := remote.Link{Source: src, Expired: m.expired, Path: t.Remote}
	if t.Self != nil {
		source, ok := m.nd.(remote.SelfSource)
		if !ok {
			f.Close()
			return errors.New("当前网盘不支持快传")
		}
		link.Renew = func(ctx context.Context) (string, error) {
			u, err := source.SelfURL(ctx, *t.Self)
			if err != nil && ctx.Err() == nil {
				return m.nd.DownloadURL(ctx, t.Remote)
			}
			return u, err
		}
	}
	var mu sync.Mutex
	var told string // the MD5 the download host gives
	lastSave := time.Now()
	saveMeta := func() {
		data, _ := json.Marshal(meta)
		os.WriteFile(metaPath, data, 0o644)
	}
	// Each worker owns one buffer. Claim each block once, including on resume.
	err = remote.ForEachWorker(ctx, n, min(max(threads, 1), remaining), func() remote.Work {
		buf := make([]byte, min(64<<10, blockSize, t.Size))
		return func(ctx context.Context, i int) error {
			if meta.Blocks[i] {
				return nil
			}
			err := m.fetchBlock(ctx, t, f, i, blockSize, buf, &link, func(sum string) {
				mu.Lock()
				told = sum
				mu.Unlock()
			})
			if err != nil {
				return err
			}
			mu.Lock()
			meta.Blocks[i] = true
			if time.Since(lastSave) > time.Second {
				saveMeta()
				lastSave = time.Now()
			}
			mu.Unlock()
			return nil
		}
	})
	saveMeta()
	f.Close()
	if err != nil {
		return err
	}
	for _, ok := range meta.Blocks {
		if !ok {
			return errors.New("下载未完成")
		}
	}
	// Checked when the listing and the download host agree on the MD5:
	// on some large files they do not, and neither need be the content's.
	if t.MD5 != "" && strings.EqualFold(t.MD5, told) {
		m.mu.Lock()
		t.Verifying = true
		m.mu.Unlock()
		m.changed()
		sum, err := fileMD5(ctx, part)
		m.mu.Lock()
		t.Verifying = false
		m.mu.Unlock()
		if err != nil {
			return err
		}
		if !strings.EqualFold(sum, t.MD5) {
			// Every block again, in the next try.
			os.Remove(part)
			os.Remove(metaPath)
			t.done.Store(0)
			return errCorrupt
		}
	}
	if err := os.Rename(part, t.Local); err != nil {
		return err
	}
	os.Remove(metaPath)
	return nil
}

// diskFree returns the bytes free on the disk holding dir; a variable for
// tests.
var diskFree = freeSpace

// errCorrupt is what a download whose content is not the netdisk's fails
// with; trying again downloads it afresh.
var errCorrupt = errors.New("下载的内容与网盘中的不一致")

// fileMD5 returns the hex MD5 of a file.
func fileMD5(ctx context.Context, name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	buf := make([]byte, 1<<20)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if err == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

// sizeLabel says a size in bytes for people.
func sizeLabel(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d KB", (n+1023)/1024)
}

func blockLen(i int, block, size int64) int64 {
	start := int64(i) * block
	return min(block, size-start)
}

// fetchBlock reads block i into f, trying again with a new link when it
// expired and after a pause when the connection failed.
func (m *Manager) fetchBlock(ctx context.Context, t *Task, f *os.File, i int, block int64, buf []byte, link *remote.Link, told func(md5 string)) error {
	start := int64(i) * block
	length := blockLen(i, block, t.Size)
	var lastErr error
	for attempt := range 5 {
		if attempt > 0 {
			if err := remote.Wait(ctx, time.Duration(attempt)*800*time.Millisecond); err != nil {
				return err
			}
		}
		resp, resolved, err := link.Fetch(ctx, start, length)
		if !resolved {
			return err
		}
		if err != nil {
			if errors.Is(err, remote.ErrRangeIgnored) || errors.Is(err, remote.ErrFileChanged) {
				return err
			}
			lastErr = err
			continue
		}
		if sum := resp.Header.Get("Content-MD5"); sum != "" {
			told(sum)
		}
		got := int64(0)
		for got < length {
			k, rerr := resp.Body.Read(buf[:min(int64(len(buf)), length-got)])
			if k > 0 {
				if _, werr := f.WriteAt(buf[:k], start+got); werr != nil {
					resp.Body.Close()
					return werr
				}
				got += int64(k)
				t.done.Add(int64(k))
				if err := m.down.wait(ctx, int64(k)); err != nil {
					resp.Body.Close()
					return err
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				lastErr = rerr
				break
			}
		}
		resp.Body.Close()
		if got == length {
			return nil
		}
		t.done.Add(-got) // the block starts over
		if lastErr == nil {
			lastErr = io.ErrUnexpectedEOF
		}
	}
	return lastErr
}
