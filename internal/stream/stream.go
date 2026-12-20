// Package stream serves netdisk files to players over HTTP on the loopback
// interface. The netdisk's download hosts answer only bounded range
// requests (bytes=a-b), with its user agent and cookies; players ask for
// open-ended ranges. The server turns each request into bounded ones,
// fetched a few at a time ahead of the player, and asks for a new link
// when one expires. Nothing is written to disk.
package stream

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

const chunk = 2 << 20

// Server serves registered files.
type Server struct {
	src     remote.Source
	expired remote.Expired
	ln      net.Listener
	srv     *http.Server

	mu    sync.Mutex
	files map[string]*file
	// Block limits each upstream read on slower connections. Zero uses the default.
	Block int64
}

// FastLink obtains or renews the original file via a confirmed self-transfer.
type FastLink func(context.Context) (string, error)

type file struct {
	fast     FastLink
	quality  string
	playlist *playlist
	path     string
	size     int64
	name     string
	prepare  sync.Once
	preview  context.Context // cancelled when its hover card goes away

	mu   sync.Mutex
	link string
}

// Start listens on a random port of 127.0.0.1.
func Start(src remote.Source, expired remote.Expired) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{src: src, expired: expired, ln: ln, files: map[string]*file{}}
	s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go s.srv.Serve(ln)
	return s, nil
}

// Close stops serving.
func (s *Server) Close() error { return s.srv.Close() }

// URL registers a netdisk file and returns the address a player reads it
// at. The address holds a random token: other programs cannot guess it.
func (s *Server) URL(p string, size int64) string {
	u, _ := s.register(&file{path: p, name: path.Base(p), size: size})
	return u
}

// PreviewURL registers a hover card. Release also cancels in-flight reads
// for this card, without interrupting other players of the same file.
func (s *Server) PreviewURL(p string, size int64, fast FastLink) (address string, release func()) {
	ctx, cancel := context.WithCancel(context.Background())
	name := path.Base(p)
	if _, ok := s.src.(remote.VideoSource); ok {
		name = "video.mp4"
	}
	address, tok := s.register(&file{path: p, name: name, size: size, preview: ctx, fast: fast})
	return address, func() {
		cancel()
		s.mu.Lock()
		delete(s.files, tok)
		s.mu.Unlock()
	}
}

func (s *Server) register(f *file) (string, string) {
	b := make([]byte, 16)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	s.mu.Lock()
	s.files[tok] = f
	s.mu.Unlock()
	return "http://" + s.ln.Addr().String() + "/" + tok + "/" + url.PathEscape(f.name), tok
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tok, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	s.mu.Lock()
	f := s.files[tok]
	s.mu.Unlock()
	if f == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	if f.preview != nil {
		// Pick the representation before even the first HEAD reports a size.
		f.prepare.Do(func() {
			src, ok := s.src.(remote.VideoSource)
			if !ok {
				return
			}
			ctx, cancel := context.WithTimeout(f.preview, 4*time.Second)
			defer cancel()
			v, err := src.Video(ctx, f.path, "")
			if err == nil && v.Format == "mp4" && v.Size > 0 && v.URL != "" && v.Quality != "" {
				f.size, f.quality, f.link, f.fast = v.Size, v.Quality, v.URL, nil
			} else {
				f.name = path.Base(f.path)
			}
		})
	}
	if f.playlist != nil {
		s.servePlaylist(w, r, f.playlist)
		return
	}
	start, end, partial, ok := parseRange(r.Header.Get("Range"), f.size)
	if !ok {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", f.size))
		http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	h := w.Header()
	h.Set("Accept-Ranges", "bytes")
	if ct := mime.TypeByExtension(path.Ext(f.name)); ct != "" {
		h.Set("Content-Type", ct)
	} else {
		h.Set("Content-Type", "application/octet-stream")
	}
	h.Set("Content-Length", strconv.FormatInt(end-start+1, 10))
	if partial {
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, f.size))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if r.Method == http.MethodHead || f.size == 0 {
		return
	}
	s.copy(r.Context(), w, f, start, end)
}

// parseRange reads a single range of a Range header: bytes=a-b, a-, or
// -n. No header means the whole file.
func parseRange(h string, size int64) (start, end int64, partial, ok bool) {
	if h == "" {
		return 0, size - 1, false, true
	}
	spec, found := strings.CutPrefix(h, "bytes=")
	if !found || strings.Contains(spec, ",") {
		return 0, 0, false, false
	}
	a, b, _ := strings.Cut(spec, "-")
	switch {
	case a == "":
		n, err := strconv.ParseInt(b, 10, 64)
		if err != nil || n <= 0 {
			return 0, 0, false, false
		}
		start, end = max(size-n, 0), size-1
	default:
		var err error
		if start, err = strconv.ParseInt(a, 10, 64); err != nil {
			return 0, 0, false, false
		}
		end = size - 1
		if b != "" {
			if end, err = strconv.ParseInt(b, 10, 64); err != nil {
				return 0, 0, false, false
			}
			end = min(end, size-1)
		}
	}
	if start < 0 || start >= size || end < start {
		return 0, 0, false, false
	}
	return start, end, true, true
}

// copy writes bytes [start, end] of f to w, fetching chunks ahead in
// parallel and writing them in order.
func (s *Server) copy(ctx context.Context, w io.Writer, f *file, start, end int64) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ahead, block := max(int64(remote.Parallel.Load()), 1), int64(chunk)
	if s.Block > 0 {
		block = s.Block
	}
	if f.preview != nil {
		stop := context.AfterFunc(f.preview, cancel)
		defer stop()
		// A seek often needs just the index and one keyframe. Avoid
		// fetching a full playback buffer at each pointer position.
		ahead, block = 1, 256<<10
	}
	// Reuse each slot only after its bytes have been written in order.
	type slot struct {
		wg   sync.WaitGroup
		data []byte
		err  error
	}
	slots := make([]slot, min(ahead, (end-start)/block+1))
	next := start
	launch := func(slt *slot) {
		off, n := next, min(block, end-next+1)
		next += n
		if slt.data == nil {
			slt.data = make([]byte, n)
		}
		slt.data = slt.data[:n]
		slt.wg.Go(func() { slt.err = s.fetch(ctx, f, off, slt.data) })
	}
	for i := range slots {
		launch(&slots[i])
	}
	for i := 0; start <= end && ctx.Err() == nil; i++ {
		slt := &slots[i%len(slots)]
		slt.wg.Wait()
		if slt.err != nil {
			return
		}
		if _, err := w.Write(slt.data); err != nil {
			return
		}
		start += int64(len(slt.data))
		if next <= end {
			launch(slt)
		}
	}
}

func (s *Server) fetch(ctx context.Context, f *file, off int64, dst []byte) error {
	var err error
	for attempt := range 4 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 400 * time.Millisecond):
			}
		}
		var link string
		link, err = s.link(ctx, f)
		if err != nil {
			continue
		}
		err = remote.ReadRange(ctx, s.src, link, off, dst)
		if err == nil {
			return nil
		}
		if s.expired != nil && s.expired(err) {
			f.mu.Lock()
			if f.link == link {
				f.link = ""
			}
			f.mu.Unlock()
		}
	}
	return err
}

// Never splice original bytes into an expiring MP4 rendition.
func (s *Server) link(ctx context.Context, f *file) (string, error) {
	// Resolve once even when all read-ahead workers start together.
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.link != "" {
		return f.link, nil
	}
	var err error
	if f.quality != "" {
		f.link, err = remote.RenewVideo(ctx, s.src, f.path, f.quality, f.size)
	} else {
		if f.fast != nil {
			f.link, err = f.fast(ctx)
			if err != nil && ctx.Err() == nil {
				f.fast = nil
			}
		}
		if f.fast == nil {
			f.link, err = s.src.DownloadURL(ctx, f.path)
		}
	}
	return f.link, err
}
