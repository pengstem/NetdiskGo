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
	if size < 0 {
		return readWhole(ctx, src, path, nil, limit)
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
	if errors.Is(err, ErrRangeIgnored) {
		return readWhole(ctx, src, path, buf, limit)
	}
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// WholeSource explicitly allows an unbounded GET. Other providers must
// continue using bounded ranges for every read.
type WholeSource interface {
	OpenWhole(ctx context.Context, path string) (io.ReadCloser, error)
}

func readWhole(ctx context.Context, src Source, path string, buf []byte, limit int64) ([]byte, error) {
	whole, ok := src.(WholeSource)
	if !ok {
		return nil, errors.New("无法顺序读取文件")
	}
	body, err := whole.OpenWhole(ctx, path)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	if buf != nil {
		// Reuse the range buffer, but replace every byte before exposing it.
		if _, err := io.ReadFull(body, buf); err != nil {
			return nil, err
		}
		var extra [1]byte
		if _, err := io.ReadFull(body, extra[:]); err == nil {
			return nil, ErrFileChanged
		} else if err != io.EOF {
			return nil, err
		}
		return buf, nil
	}
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return data, nil
}

const chunkSize = 512 << 10

// File is a netdisk file read as it is needed, in chunks kept in memory.
// It is an io.ReadSeeker and an io.ReaderAt, safe from any goroutine.
type File struct {
	ctx  context.Context
	link Link
	size int64

	mu     sync.Mutex
	pos    int64
	chunks map[int64][]byte
	order  []int64
}

// Open returns a File of the netdisk file of that path and size.
func Open(ctx context.Context, src Source, expired Expired, path string, size int64) *File {
	return &File{ctx: ctx, link: Link{Source: src, Expired: expired, Path: path}, size: size, chunks: map[int64][]byte{}}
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

func (f *File) fetch(ctx context.Context, off int64, dst []byte) error {
	return f.link.Read(ctx, off, dst, 3, 0)
}

// Close forgets what was read.
func (f *File) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chunks = map[int64][]byte{}
	f.order = nil
	return nil
}
