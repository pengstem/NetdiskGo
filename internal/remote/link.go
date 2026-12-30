package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

var (
	ErrRangeIgnored = errors.New("服务器只能顺序读取此文件，请下载后播放")
	ErrFileChanged  = errors.New("源文件已变更，请刷新后重新下载")
)

// FileSource gives providers with versioned reads the original listing
// metadata. Providers that renew signed URLs keep their existing path.
func FileSource(src Source, size int64, etag string) Source {
	if v, ok := src.(interface{ ForFile(int64, string) Source }); ok {
		return v.ForFile(size, etag)
	}
	return src
}

// Link shares one renewable URL across parallel ranges of a file.
// Renew overrides normal downloads for video renditions and fast transfers.
type Link struct {
	Source  Source
	Expired Expired
	Path    string
	Renew   func(context.Context) (string, error)

	mu         sync.Mutex
	URL        string // may be seeded before the first request
	generation uint64
}

func (l *Link) resolve(ctx context.Context) (string, uint64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.URL == "" {
		var err error
		if l.Renew != nil {
			l.URL, err = l.Renew(ctx)
		} else {
			l.URL, err = l.Source.DownloadURL(ctx, l.Path)
		}
		if err != nil {
			l.URL = ""
			return "", 0, err
		}
		l.generation++
	}
	return l.URL, l.generation, nil
}

// Fetch distinguishes errors resolving the link from failed range requests.
// A late 403 cannot invalidate a renewed link, even when the URL is unchanged.
func (l *Link) Fetch(ctx context.Context, off, n int64) (resp *http.Response, resolved bool, err error) {
	u, gen, err := l.resolve(ctx)
	if err != nil {
		return nil, false, err
	}
	resp, err = l.Source.Fetch(ctx, u, off, n)
	if err != nil && l.Expired != nil && l.Expired(err) {
		l.mu.Lock()
		if gen == l.generation {
			l.URL = ""
		}
		l.mu.Unlock()
	}
	return resp, true, err
}

// Read fills a memory buffer. Never expose a truncated range to a decoder.
func (l *Link) Read(ctx context.Context, off int64, dst []byte, tries int, delay time.Duration) error {
	var err error
	for i := range tries {
		if i > 0 && delay > 0 {
			if err := Wait(ctx, time.Duration(i)*delay); err != nil {
				return err
			}
		}
		// Playback backs off and retries link lookup too. A preview
		// immediately returns a failed lookup to the user.
		var resp *http.Response
		var resolved bool
		resp, resolved, err = l.Fetch(ctx, off, int64(len(dst)))
		if !resolved && delay == 0 {
			return err
		}
		if err == nil {
			_, err = io.ReadFull(resp.Body, dst)
			resp.Body.Close()
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
		}
		if err == nil || ctx.Err() != nil || errors.Is(err, ErrRangeIgnored) || errors.Is(err, ErrFileChanged) {
			break
		}
	}
	return err
}

// FileLink validates the requested byte range and the listed file size
// before forwarding data to a destination that cannot roll back a write.
func FileLink(src Source, expired Expired, path string, size int64) *Link {
	return &Link{Source: checkedSource{src, size}, Expired: expired, Path: path}
}

// Reject a server that ignores a range or serves a different file size.
// This matters in particular for files listed without a checksum.
type checkedSource struct {
	Source
	size int64
}

func (s checkedSource) Fetch(ctx context.Context, link string, off, n int64) (*http.Response, error) {
	resp, err := s.Source.Fetch(ctx, link, off, n)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusOK && off == 0 && n == s.size && resp.ContentLength == n {
		return resp, nil
	}
	if resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, s.size) {
		resp.Body.Close()
		return nil, errors.New("源文件大小或下载范围已变化，请刷新后重试")
	}
	return resp, nil
}
