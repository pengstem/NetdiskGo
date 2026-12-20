// Package remote reads files of the netdisk over HTTP range requests, into
// memory and never to disk: whole, for previews of small files, or as a
// seekable stream, for media played as it arrives.
package remote

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
)

// Source gives links to a file and reads ranges of them; baidu.Client is
// one.
type Source interface {
	DownloadURL(ctx context.Context, path string) (string, error)
	Fetch(ctx context.Context, url string, off, n int64) (*http.Response, error)
}

// Expired reports whether an error means a link must be asked for again.
type Expired func(error) bool

// ErrTooLarge is what ReadAll returns for a file over its limit.
var ErrTooLarge = errors.New("文件太大，无法预览")

// Parallel controls the number of concurrent ranges for previews and playback.
var Parallel atomic.Int32

func init() { Parallel.Store(4) }

// ReadAll reads a whole file into memory, calling progress with the bytes
// read so far, and fails with ErrTooLarge past limit bytes. The netdisk
// answers only bounded ranges, so it reads the file in chunks, a few at
// a time.
func ReadAll(ctx context.Context, src Source, expired Expired, path string, size, limit int64, progress func(done int64)) ([]byte, error) {
	if size > limit {
		return nil, ErrTooLarge
	}
	if size == 0 {
		return []byte{}, nil
	}
	buf := make([]byte, size)
	f := Open(ctx, src, expired, path, size)
	var mu sync.Mutex
	var done int64
	parts := 1 + (len(buf)-1)/chunkSize
	err := ForEach(ctx, parts, int(Parallel.Load()), func(ctx context.Context, i int) error {
		off := i * chunkSize
		part := buf[off:min(off+chunkSize, len(buf))]
		if err := f.fetch(ctx, int64(off), part); err != nil {
			return err
		}
		if progress != nil {
			mu.Lock()
			done += int64(len(part))
			progress(done)
			mu.Unlock()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return buf, nil
}

const chunkSize = 512 << 10

// File is a netdisk file read as it is needed, in chunks kept in memory.
// It is an io.ReadSeeker and an io.ReaderAt, safe from any goroutine.
type File struct {
	ctx     context.Context
	src     Source
	expired Expired
	path    string
	size    int64

	linkMu sync.Mutex
	url    string

	mu     sync.Mutex
	pos    int64
	chunks map[int64][]byte
	order  []int64
}

// Open returns a File of the netdisk file of that path and size.
func Open(ctx context.Context, src Source, expired Expired, path string, size int64) *File {
	return &File{ctx: ctx, src: src, expired: expired, path: path, size: size, chunks: map[int64][]byte{}}
}

// Size returns the file's size.
func (f *File) Size() int64 { return f.size }

// Read reads from the current position.
func (f *File) Read(p []byte) (int, error) {
	f.mu.Lock()
	pos := f.pos
	f.mu.Unlock()
	n, err := f.ReadAt(p, pos)
	f.mu.Lock()
	f.pos += int64(n)
	f.mu.Unlock()
	if err == io.EOF && n > 0 {
		err = nil
	}
	return n, err
}

// Seek moves the position, as io.Seeker does.
func (f *File) Seek(off int64, whence int) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch whence {
	case io.SeekCurrent:
		off += f.pos
	case io.SeekEnd:
		off += f.size
	}
	if off < 0 {
		return 0, errors.New("remote: negative position")
	}
	f.pos = off
	return off, nil
}

// ReadAt reads len(p) bytes from off.
func (f *File) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		if off+int64(n) >= f.size {
			return n, io.EOF
		}
		idx := (off + int64(n)) / chunkSize
		c, err := f.chunk(idx)
		if err != nil {
			return n, err
		}
		within := off + int64(n) - idx*chunkSize
		n += copy(p[n:], c[within:])
	}
	return n, nil
}

// chunk returns chunk idx, fetching it when it is not kept.
func (f *File) chunk(idx int64) ([]byte, error) {
	f.mu.Lock()
	if c, ok := f.chunks[idx]; ok {
		f.mu.Unlock()
		return c, nil
	}
	f.mu.Unlock()
	off := idx * chunkSize
	data := make([]byte, min(chunkSize, f.size-off))
	if err := f.fetch(f.ctx, off, data); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks[idx] = data
	f.order = append(f.order, idx)
	if len(f.order) > 32 { // keep 16 MB
		delete(f.chunks, f.order[0])
		f.order = f.order[1:]
	}
	return data, nil
}

// ReadRange fills dst from one bounded request. Short responses must be retried.
func ReadRange(ctx context.Context, src Source, url string, off int64, dst []byte) error {
	resp, err := src.Fetch(ctx, url, off, int64(len(dst)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.ReadFull(resp.Body, dst)
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

// Resolve once for concurrent readers. A late failure cannot evict a newer URL.
func (f *File) fetch(ctx context.Context, off int64, dst []byte) error {
	var stale string
	for attempt := 0; ; attempt++ {
		f.linkMu.Lock()
		var err error
		if f.url == "" || f.url == stale {
			f.url, err = f.src.DownloadURL(ctx, f.path)
		}
		u := f.url
		f.linkMu.Unlock()
		if err != nil {
			return err
		}
		err = ReadRange(ctx, f.src, u, off, dst)
		if err == nil || attempt >= 2 || ctx.Err() != nil {
			return err
		}
		if f.expired != nil && f.expired(err) {
			stale = u
		}
	}
}

// Close forgets what was read.
func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks = map[int64][]byte{}
	f.order = nil
	return nil
}
