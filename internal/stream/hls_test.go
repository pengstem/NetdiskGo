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

type testPlaylist string

func (testPlaylist) Video(context.Context, string, string) (remote.Rendition, error) {
	return remote.Rendition{Format: "m3u8", URL: "https://media.example/test/index.m3u8?private"}, nil
}
func (testPlaylist) DownloadURL(context.Context, string) (string, error) { return "original", nil }
func (p testPlaylist) Fetch(_ context.Context, u string, _, _ int64) (*http.Response, error) {
	body := "invalid"
	switch u {
	case "https://media.example/test/index.m3u8?private":
		body = string(p)
	case "https://media.example/test/movie.ts?secret":
		body = "frame"
	case "original":
		body = "raw"
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}, nil
}

func TestLocalPlaylist(t *testing.T) {
	get := func(address string) string {
		t.Helper()
		resp, err := http.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != 200 {
			t.Fatal(err, resp.StatusCode)
		}
		return string(b)
	}
	for _, line := range []string{"movie.ts?secret", "https://outside.example/movie.ts", "#EXT-X-KEY:URI=\"https://outside.example/key\"\nmovie.ts?secret"} {
		s, err := Start(testPlaylist("#EXTM3U\n#EXTINF:5,\n"+line+"\n#EXT-X-ENDLIST\n"), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		address := s.VideoURL(t.Context(), "/movie.mp4", 3, nil)
		body := get(address)
		if line != "movie.ts?secret" {
			if body != "raw" {
				t.Error("unsupported playlist should fall back to original")
			}
			continue
		}
		if body != "#EXTM3U\n#EXTINF:5,\n0.ts\n#EXT-X-ENDLIST\n" {
			t.Fatalf("unexpected playlist %q", body)
		}
		if got := get(strings.TrimSuffix(address, "video.m3u8") + "0.ts"); got != "frame" {
			t.Fatal(got)
		}
	}
}

type movieSource struct {
	unavailable bool
	expired     atomic.Bool
	renews      atomic.Int32
}

func (s *movieSource) Video(_ context.Context, _ string, quality string) (remote.Rendition, error) {
	if s.unavailable {
		return remote.Rendition{}, io.EOF
	}
	if quality == "normal" {
		s.renews.Add(1)
	}
	return remote.Rendition{Quality: "normal", Format: "mp4", URL: "mp4", Size: 32}, nil
}
func (*movieSource) DownloadURL(context.Context, string) (string, error) { return "original", nil }
func (s *movieSource) Fetch(ctx context.Context, u string, off, n int64) (*http.Response, error) {
	if u == "mp4" && s.expired.Swap(false) {
		return nil, io.EOF
	}
	return &http.Response{StatusCode: 206, Body: io.NopCloser(strings.NewReader(strings.Repeat(u[:1], int(n))))}, nil
}

func TestChooseVideoRoute(t *testing.T) {
	for _, scenario := range []string{"fast", "available", "failed", "ordinary"} {
		t.Run(scenario, func(t *testing.T) {
			src := &movieSource{unavailable: scenario == "fast" || scenario == "failed"}
			src.expired.Store(scenario == "ordinary")
			s, err := Start(src, func(e error) bool { return e == io.EOF })
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			var fast FastLink = func(context.Context) (string, error) {
				if scenario == "available" {
					t.Error("sent message despite available rendition")
				}
				if scenario == "failed" {
					return "", io.EOF
				}
				return "fast", nil
			}
			if scenario == "ordinary" {
				fast = nil
			}
			size := int64(32 << 20)

			u := s.VideoURL(t.Context(), "/movie.mkv", size, fast)
			req, _ := http.NewRequest("GET", u, nil)
			req.Header.Set("Range", "bytes=4-7")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			want := "mmmm"
			if scenario == "failed" {
				want = "oooo"
			}
			if scenario == "fast" {
				want = "ffff"
			}
			if err != nil || string(data) != want || resp.StatusCode != 206 {
				t.Fatal(err, string(data), resp.StatusCode)
			}
			if scenario == "ordinary" && src.renews.Load() != 1 {
				t.Fatal("did not renew MP4")
			}
		})
	}
}

func TestPreviewIsLazy(t *testing.T) {
	s, err := Start(&movieSource{unavailable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var calls atomic.Int32
	u, release := s.PreviewURL("/movie.mp4", 32, func(context.Context) (string, error) { calls.Add(1); return "fast", nil })
	defer release()
	resp, err := http.Head(u)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if calls.Load() != 0 {
		t.Fatal("metadata requested self send")
	}
	for range 2 {
		resp, err = http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(data) != strings.Repeat("f", 32) {
			t.Fatal(err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("preview refreshed a valid link")
	}
}

func TestNativeMKVPreviewUsesMP4(t *testing.T) {
	s, err := Start(&movieSource{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, release := s.PreviewURL("/movie.mkv", 1<<30, func(context.Context) (string, error) { t.Error("unnecessary send"); return "fast", nil })
	defer release()
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.ContentLength != 32 || string(data) != strings.Repeat("m", 32) || !strings.HasPrefix(resp.Header.Get("Content-Type"), "video/mp4") {
		t.Fatal(err, resp.Header)
	}
}
