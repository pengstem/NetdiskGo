package remote

import (
	"bytes"
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

type monitoredSource struct {
	*source
	reads  atomic.Int32
	second chan struct{}
}

func (s *monitoredSource) Fetch(ctx context.Context, link string, off, n int64) (*http.Response, error) {
	if s.reads.Add(1) == 2 {
		close(s.second)
	}
	return s.source.Fetch(ctx, link, off, n)
}

func TestRelayPipeline(t *testing.T) {
	const block = 256 << 10
	data := sample(5*block + 73)
	src := &monitoredSource{source: newSource(data, false), second: make(chan struct{})}
	defer src.srv.Close()
	var progress int64
	relay := Relay{Source: src, Size: int64(len(data)), MD5: fmt.Sprintf("%x", md5.Sum(data)), Progress: func(n int64) { progress = n }}
	tags, err := relay.Parts(t.Context(), block, func(ctx context.Context, i int, off int64, buf []byte) (string, error) {
		if i == 0 {
			select {
			case <-src.second:
			case <-time.After(2 * time.Second):
				return "", errors.New("no download during upload")
			}
		}
		if src.reads.Load() > int32(i+2) || off != progress || !bytes.Equal(buf, data[off:min(off+block, relay.Size)]) {
			return "", errors.New("unbounded read-ahead or incorrect data")
		}
		return fmt.Sprintf("%x", md5.Sum(buf)), nil
	})
	if err != nil || len(tags) != 6 || progress != relay.Size || src.reads.Load() != 6 {
		t.Fatal(tags, progress, src.reads.Load(), err)
	}
}

func TestRelayFailures(t *testing.T) {
	src := newSource(sample(17), true)
	defer src.srv.Close()
	for _, scenario := range []string{"expired", "changed", "short", "tag", "cancel", "rejected", "oversize"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			r := Relay{Source: src, Size: 17, Expired: isExpired}
			block := int64(4)
			switch scenario {
			case "changed":
				r.MD5 = "wrong"
			case "short":
				r.Size++
			case "oversize":
				block = 65 << 20
			}
			refused := errors.New("refused")
			tags, err := r.Parts(ctx, block, func(_ context.Context, i int, off int64, b []byte) (string, error) {
				switch scenario {
				case "tag":
					return "wrong", nil
				case "cancel":
					cancel()
				case "rejected":
					return "", refused
				}
				return fmt.Sprintf("%x", md5.Sum(b)), nil
			})
			if scenario == "expired" {
				if err != nil || len(tags) != 5 || src.links.Load() != 2 {
					t.Fatal(err, tags)
				}
			} else if err == nil || tags != nil || scenario == "cancel" && !errors.Is(err, context.Canceled) || scenario == "rejected" && !errors.Is(err, refused) {
				t.Fatal(err, tags)
			}
		})
	}
}
