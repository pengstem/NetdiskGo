package stream

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

type playlist struct {
	body          string
	path, quality string
	mu            sync.Mutex
	segments      []string
}

// OriginalVideoURL checks that the ordinary download link actually serves
// ranges before handing it to a player. An empty address lets the caller
// try a rendition instead. This path never sends a file to the user's chat.
func (s *Server) OriginalVideoURL(ctx context.Context, p string, size int64) string {
	if size <= 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	link, err := s.src.DownloadURL(ctx, p)
	if err != nil {
		return ""
	}
	resp, err := s.src.Fetch(ctx, link, 0, 1)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return ""
	}
	var b [1]byte
	if _, err := io.ReadFull(resp.Body, b[:]); err != nil {
		return ""
	}
	f := &file{path: p, name: path.Base(p), size: size}
	f.link.URL = link
	address, _ := s.register(f)
	return address
}

// VideoURL tries a Quark rendition, then bounded file reads when no
// playable version is available.
func (s *Server) VideoURL(ctx context.Context, p string, size int64, fast FastLink) string {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var v remote.Rendition
	if source, ok := s.src.(remote.VideoSource); ok {
		v, _ = source.Video(ctx, p, "")
	}
	switch v.Format {
	case "mp4":
		if v.Size > 0 && v.URL != "" {
			f := &file{path: p, name: "video.mp4"}
			f.rendition(v)
			address, _ := s.register(f)
			return address
		}
	case "m3u8":
		if list := s.readPlaylist(ctx, v.URL); list != nil {
			list.path, list.quality = p, v.Quality
			address, _ := s.register(&file{name: "video.m3u8", playlist: list})
			return address
		}
	}
	address, _ := s.register(&file{path: p, name: path.Base(p), size: size, fast: fast})
	return address
}

func (s *Server) readPlaylist(ctx context.Context, raw string) *playlist {
	resp, err := s.src.Fetch(ctx, raw, 0, 0)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	const limit = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return nil
	}
	base, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	lines := strings.Split(string(data), "\n")
	if strings.TrimSpace(lines[0]) != "#EXTM3U" {
		return nil
	}
	// Only accept simple VOD playlists. Never forward arbitrary nested
	// resources (keys, initialisation maps, variant playlists) to a player.
	var list playlist
	var out strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			tag, _, _ := strings.Cut(line, ":")
			switch tag {
			case "#EXTM3U", "#EXT-X-VERSION", "#EXT-X-PLAYLIST-TYPE", "#EXT-X-MEDIA-SEQUENCE", "#EXT-X-TARGETDURATION", "#EXTINF", "#EXT-X-ENDLIST", "#EXT-X-DISCONTINUITY", "#EXT-X-INDEPENDENT-SEGMENTS":
				fmt.Fprintln(&out, line)
			default:
				return nil
			}
			continue
		}
		u, err := base.Parse(line)
		if err != nil || u.Scheme != "https" || u.Host != base.Host || u.User != nil || path.Ext(u.Path) != ".ts" {
			return nil
		}
		fmt.Fprintf(&out, "%d.ts\n", len(list.segments))
		list.segments = append(list.segments, u.String())
	}
	if len(list.segments) == 0 {
		return nil
	}
	list.body = out.String()
	return &list
}

// Renew the signed segment URLs together after an expiry. Keep the local
// playlist immutable: a different quality, timeline or segment layout must
// never be spliced into a player that's already reading this one.
func (s *Server) renewSegment(ctx context.Context, list *playlist, index int, stale string) string {
	list.mu.Lock()
	defer list.mu.Unlock()
	if current := list.segments[index]; current != stale {
		return current
	}
	source, ok := s.src.(remote.VideoSource)
	if !ok || list.quality == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	v, err := source.Video(ctx, list.path, list.quality)
	if err != nil || v.Quality != list.quality || v.Format != "m3u8" {
		return ""
	}
	fresh := s.readPlaylist(ctx, v.URL)
	if fresh == nil || fresh.body != list.body || len(fresh.segments) != len(list.segments) {
		return ""
	}
	for i, old := range list.segments {
		before, _, _ := strings.Cut(old, "?")
		after, _, _ := strings.Cut(fresh.segments[i], "?")
		if before != after {
			return ""
		}
	}
	list.segments = fresh.segments
	return list.segments[index]
}

func (s *Server) servePlaylist(w http.ResponseWriter, r *http.Request, list *playlist) {
	name := path.Base(r.URL.Path)
	if name == "video.m3u8" {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		http.ServeContent(w, r, name, time.Time{}, strings.NewReader(list.body))
		return
	}
	index, err := strconv.Atoi(strings.TrimSuffix(name, ".ts"))
	list.mu.Lock()
	if err != nil || index < 0 || index >= len(list.segments) {
		list.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	link := list.segments[index]
	list.mu.Unlock()
	resp, err := s.src.Fetch(r.Context(), link, 0, 0)
	if err != nil && s.expired != nil && s.expired(err) {
		if renewed := s.renewSegment(r.Context(), list, index, link); renewed != "" {
			resp, err = s.src.Fetch(r.Context(), renewed, 0, 0)
		}
	}
	if err != nil {
		http.Error(w, "segment unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", "video/mp2t")
	if resp.ContentLength >= 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(resp.ContentLength, 10))
	}
	if r.Method == http.MethodGet {
		io.Copy(w, resp.Body)
	}
}
