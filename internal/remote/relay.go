package remote

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Relay describes one file. The destination chooses the multipart size
// and supplies the part writer. Progress counts acknowledged bytes.
type Relay struct {
	Source   Source
	Expired  Expired
	Path     string
	Size     int64
	MD5      string
	Read     func(int64) // downloaded bytes, called on the reader goroutine
	Progress func(int64)
}

// Reject a server that ignores a range or serves a different file size.
// This matters in particular for files listed without a checksum.
type relaySource struct {
	Source
	size int64
}

func (s relaySource) Fetch(ctx context.Context, link string, off, n int64) (*http.Response, error) {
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

// Parts overlaps a single upload with at most one download. A slow
// destination holds the two buffers and stops further reads. The caller
// must only commit the returned part tags on success.
func (r Relay) Parts(ctx context.Context, block int64, send func(context.Context, int, int64, []byte) (string, error)) ([]string, error) {
	if block <= 0 || block > 64<<20 || r.Size < 0 || r.Size > block*10000 {
		return nil, errors.New("文件大小或网盘分片大小超出支持范围")
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	link := Link{Source: relaySource{r.Source, r.Size}, Expired: r.Expired, Path: r.Path}
	n := max(1, int((r.Size+block-1)/block))
	free := make(chan []byte, 2)
	for i := range min(n, 2) {
		free <- make([]byte, min(block, r.Size-int64(i)*block))
	}
	ready := make(chan []byte)
	go func() {
		defer close(ready)
		whole := md5.New()
		for i := range n {
			var buf []byte
			select {
			case <-ctx.Done():
				return
			case buf = <-free:
			}
			off := int64(i) * block
			buf = buf[:min(block, r.Size-off)]
			for pos := 0; pos < len(buf); {
				end := min(pos+1<<20, len(buf))
				if err := link.Read(ctx, off+int64(pos), buf[pos:end], 3, 0); err != nil {
					cancel(fmt.Errorf("读取源文件失败：%w", err))
					return
				}
				pos = end
				if r.Read != nil {
					r.Read(off + int64(end))
				}
			}
			if r.MD5 != "" {
				whole.Write(buf)
				if i == n-1 && !strings.EqualFold(r.MD5, hex.EncodeToString(whole.Sum(nil))) {
					cancel(errors.New("源文件校验失败，请刷新后重试"))
					return
				}
			}
			select {
			case ready <- buf:
			case <-ctx.Done():
				return
			}
		}
	}()
	tags := make([]string, 0, n)
	for data := range ready {
		if ctx.Err() != nil {
			continue
		}
		off := int64(len(tags)) * block
		tag, err := send(ctx, len(tags), off, data)
		if err != nil {
			cancel(err)
			continue
		}
		sum := md5.Sum(data)
		if !strings.EqualFold(strings.Trim(tag, "\""), hex.EncodeToString(sum[:])) {
			cancel(errors.New("目标网盘分片校验失败"))
			continue
		}
		tags = append(tags, tag)
		if r.Progress != nil {
			r.Progress(off + int64(len(data)))
		}
		free <- data
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return tags, nil
}
