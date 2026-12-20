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
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

type playlist struct {
	body     string
	segments []string
}

// VideoURL always uses an available Quark rendition. Only fall back to
// bounded file reads when no playable version is available.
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
			address, _ := s.register(&file{path: p, name: "video.mp4", size: v.Size, link: v.URL, quality: v.Quality})
			return address
		}
	case "m3u8":
		if list := s.readPlaylist(ctx, v.URL); list != nil {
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

func (s *Server) servePlaylist(w http.ResponseWriter, r *http.Request, list *playlist) {
	name := path.Base(r.URL.Path)
	if name == "video.m3u8" {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		http.ServeContent(w, r, name, time.Time{}, strings.NewReader(list.body))
		return
	}
	index, err := strconv.Atoi(strings.TrimSuffix(name, ".ts"))
	if err != nil || index < 0 || index >= len(list.segments) {
		http.NotFound(w, r)
		return
	}
	resp, err := s.src.Fetch(r.Context(), list.segments[index], 0, 0)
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
