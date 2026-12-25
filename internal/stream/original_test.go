package stream

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type originalSource struct {
	movieSource
	links  atomic.Int32
	ranges sync.Map
}

func (s *originalSource) DownloadURL(context.Context, string) (string, error) {
	s.links.Add(1)
	return "original", nil
}

func (s *originalSource) Fetch(ctx context.Context, u string, off, n int64) (*http.Response, error) {
	s.ranges.Store(off, n)
	return s.movieSource.Fetch(ctx, u, off, n)
}

func TestOriginalVideoRanges(t *testing.T) {
	src := &originalSource{}
	s, err := Start(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const size = 5*chunk + smallChunk + 39
	address := s.OriginalVideoURL(t.Context(), "/movie.mkv", size)
	if !strings.HasSuffix(address, "/movie.mkv") {
		t.Fatal("lost original extension")
	}
	for _, slow := range []bool{false, true} {
		s.SetSlow(slow)
		src.ranges.Clear()
		req, _ := http.NewRequest("GET", address, nil)
		req.Header.Set("Range", "bytes=19-")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if err != nil || n != size-19 || src.links.Load() != 1 {
			t.Fatal("original link not reused", n, err, src.links.Load())
		}
		for off := int64(19); off < size; {
			block := int64(chunk)
			if off == 19 || slow {
				block = smallChunk
			}
			got, _ := src.ranges.Load(off)
			if want := min(size-off, block); got != want {
				t.Fatalf("offset %d read %v bytes, want %d", off, got, want)
			}
			off += block
		}
	}
}

func TestOriginalVideoRangeUnsupported(t *testing.T) {
	s, err := Start(testPlaylist(""), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if address := s.OriginalVideoURL(t.Context(), "/movie.mkv", 3); address != "" {
		t.Fatal("registered a link that ignored the range")
	}
}
