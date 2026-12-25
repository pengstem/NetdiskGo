package stream

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

type expiringPlaylist struct {
	replacement string
	renewals    atomic.Int32
}

func (*expiringPlaylist) DownloadURL(context.Context, string) (string, error) {
	return "", io.EOF
}

func (s *expiringPlaylist) Video(_ context.Context, p, q string) (remote.Rendition, error) {
	if p != "/movie" || q != "" && q != "2k" {
		return remote.Rendition{}, io.EOF
	}
	link := "https://media.example/index.m3u8?old"
	if q == "2k" {
		s.renewals.Add(1)
		link = "https://media.example/index.m3u8?new"
	}
	return remote.Rendition{Format: "m3u8", Quality: "2k", URL: link}, nil
}

const moviePlaylist = "#EXTM3U\n#EXTINF:5,\n1.ts?old\n#EXTINF:5,\n2.ts?old\n#EXT-X-ENDLIST\n"

func (s *expiringPlaylist) Fetch(_ context.Context, u string, _, _ int64) (*http.Response, error) {
	var body string
	switch u {
	case "https://media.example/index.m3u8?old":
		body = moviePlaylist
	case "https://media.example/index.m3u8?new":
		body = s.replacement
	case "https://media.example/1.ts?new", "https://media.example/2.ts?new":
		body = "fresh"
	default:
		return nil, io.EOF
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}, nil
}

func TestRenewPlaylistTogether(t *testing.T) {
	fresh := strings.ReplaceAll(moviePlaylist, "?old", "?new")
	for _, replacement := range []string{fresh, strings.ReplaceAll(fresh, "5,", "4,"), strings.ReplaceAll(fresh, "2.ts", "other.ts")} {
		src := &expiringPlaylist{replacement: replacement}
		s, err := Start(src, func(err error) bool { return err == io.EOF })
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		base := strings.TrimSuffix(s.VideoURL(t.Context(), "/movie", 32, nil), "video.m3u8")
		for _, part := range []string{"0.ts", "1.ts"} {
			r, err := http.Get(base + part)
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r.Body)
			r.Body.Close()
			if replacement != fresh {
				if r.StatusCode != http.StatusBadGateway {
					t.Fatal("accepted changed playlist", replacement)
				}
				break
			}
			if err != nil || string(data) != "fresh" {
				t.Fatal("failed to renew playlist", err)
			}
		}
		if src.renewals.Load() != 1 {
			t.Fatal("expected one renewal for both segments")
		}
	}
}
