package webdav

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// File is one open read of a remote file. The caller must close Body.
type File struct {
	*http.Response
	Partial     bool  // true only for a valid 206 matching the requested range
	Start, End  int64 // inclusive byte range served, or -1 when unknown
	Size        int64 // total file size, -1 when unknown
	ContentType string
	ETag        string
	ModTime     time.Time
}

// Close closes the response body.
func (f *File) Close() error {
	if f == nil || f.Response == nil || f.Body == nil {
		return nil
	}
	return f.Body.Close()
}

func parseHTTPTime(s string) time.Time {
	t, _ := http.ParseTime(strings.TrimSpace(s))
	return t
}

// WithETag pins all GET requests in one transfer to the listed version.
// Weak validators cannot be used with If-Match.
func (c Client) WithETag(tag string) *Client {
	if len(tag) >= 2 && tag[0] == '"' && tag[len(tag)-1] == '"' {
		c.ifMatch = tag
	}
	return &c
}

// Download starts a plain GET for the whole file (200).
func (c *Client) Download(ctx context.Context, p string) (*File, error) {
	virtual, err := cleanVirtual(p)
	if err != nil {
		return nil, err
	}
	header := make(http.Header)
	header.Set("Accept-Encoding", "identity")
	resp, err := c.do(ctx, http.MethodGet, c.urlFor(virtual, false), header, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, statusError(http.MethodGet, virtual, resp)
	}
	size := resp.ContentLength
	end := int64(-1)
	if size > 0 {
		end = size - 1
	}
	return &File{
		Response:    resp,
		Partial:     false,
		Start:       0,
		End:         end,
		Size:        size,
		ContentType: resp.Header.Get("Content-Type"),
		ETag:        strings.TrimSpace(resp.Header.Get("ETag")),
		ModTime:     parseHTTPTime(resp.Header.Get("Last-Modified")),
	}, nil
}

type contentRange struct {
	start, end, total int64
}

func parseDigits(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// parseContentRange accepts exactly one "bytes start-end/total" range.
func parseContentRange(s string) (contentRange, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "bytes ") {
		return contentRange{}, false
	}
	rest := strings.TrimPrefix(s, "bytes ")
	if strings.ContainsAny(rest, ", ") {
		return contentRange{}, false
	}
	rng, totalStr, ok := strings.Cut(rest, "/")
	if !ok || strings.Contains(totalStr, "/") {
		return contentRange{}, false
	}
	startStr, endStr, ok := strings.Cut(rng, "-")
	if !ok || strings.Contains(endStr, "-") {
		return contentRange{}, false
	}
	start, ok1 := parseDigits(startStr)
	end, ok2 := parseDigits(endStr)
	total, ok3 := parseDigits(totalStr)
	if !ok1 || !ok2 || !ok3 || start > end || total <= end {
		return contentRange{}, false
	}
	return contentRange{start: start, end: end, total: total}, true
}

// OpenRange requests bytes [off, off+length). A valid 206 matching the request
// returns Partial=true. A server that ignores Range (200) returns
// ErrRangeIgnored so the caller knows only sequential reading is possible;
// callers must not pretend seeking works. A 206 whose Content-Range does not
// match the request returns ErrRangeMismatch and never exposes its bytes.
func (c *Client) OpenRange(ctx context.Context, p string, off, length int64) (*File, error) {
	virtual, err := cleanVirtual(p)
	if err != nil {
		return nil, err
	}
	if off < 0 {
		return nil, errors.New("webdav: 起始位置不能为负")
	}
	if length <= 0 {
		return nil, errors.New("webdav: 读取长度必须大于 0")
	}
	if length-1 > math.MaxInt64-off {
		return nil, errors.New("webdav: 请求范围溢出")
	}
	end := off + length - 1
	header := make(http.Header)
	header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, end))
	header.Set("Accept-Encoding", "identity")
	resp, err := c.do(ctx, http.MethodGet, c.urlFor(virtual, false), header, nil)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusPartialContent:
		raw := resp.Header.Get("Content-Range")
		cr, ok := parseContentRange(raw)
		wantEnd := int64(-1)
		if ok {
			wantEnd = min(end, cr.total-1)
		}
		if len(resp.Header.Values("Content-Range")) != 1 || !ok || cr.start != off || cr.end != wantEnd {
			resp.Body.Close()
			return nil, fmt.Errorf("%w: 请求 bytes=%d-%d，服务器返回 %q", ErrRangeMismatch, off, end, raw)
		}
		if resp.ContentLength >= 0 && resp.ContentLength != cr.end-cr.start+1 {
			resp.Body.Close()
			return nil, fmt.Errorf("%w: Content-Length=%d，Content-Range 长度为 %d", ErrRangeMismatch, resp.ContentLength, cr.end-cr.start+1)
		}
		return &File{
			Response:    resp,
			Partial:     true,
			Start:       cr.start,
			End:         cr.end,
			Size:        cr.total,
			ContentType: resp.Header.Get("Content-Type"),
			ETag:        strings.TrimSpace(resp.Header.Get("ETag")),
			ModTime:     parseHTTPTime(resp.Header.Get("Last-Modified")),
		}, nil
	case http.StatusOK:
		resp.Body.Close()
		return nil, fmt.Errorf("%w: %s", ErrRangeIgnored, virtual)
	case http.StatusRequestedRangeNotSatisfiable:
		resp.Body.Close()
		return nil, fmt.Errorf("%w: %s bytes=%d-%d", ErrRangeOutOfRange, virtual, off, end)
	default:
		resp.Body.Close()
		return nil, statusError(http.MethodGet, virtual, resp)
	}
}
