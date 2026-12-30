package webdav

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/webdav"
)

const (
	testUser    = "alice"
	testPass    = "secret app password"
	chineseName = "中文 文件 #1 100%.txt"
)

var (
	helloData   = []byte("hello webdav\n")
	chineseData = []byte("中文内容\n")
)

type fixture struct {
	srv *httptest.Server
	dir string
}

func writeFile(t *testing.T, p string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func sampleBytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + 1)
	}
	return b
}

func writeFixture(t *testing.T, base string) {
	t.Helper()
	writeFile(t, filepath.Join(base, "hello.txt"), helloData)
	writeFile(t, filepath.Join(base, "中文 目录", chineseName), chineseData)
	writeFile(t, filepath.Join(base, "sub", "a.bin"), sampleBytes(300))
	writeFile(t, filepath.Join(base, "empty.txt"), nil)
	if err := os.MkdirAll(filepath.Join(base, "空目录"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func newFixture(t *testing.T, prefix, rootSub string, wrap func(http.Handler) http.Handler) fixture {
	t.Helper()
	dir := t.TempDir()
	base := dir
	if rootSub != "" {
		base = filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(rootSub, "/")))
	}
	writeFixture(t, base)
	h := http.Handler(&webdav.Handler{Prefix: prefix, FileSystem: webdav.Dir(dir), LockSystem: webdav.NewMemLS()})
	if wrap != nil {
		h = wrap(h)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return fixture{srv: srv, dir: dir}
}

func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != testUser || p != testPass {
			w.Header().Set("WWW-Authenticate", "Basic realm=\"webdav-test\"")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type methodRecorder struct {
	mu sync.Mutex
	m  map[string]int
}

func (r *methodRecorder) record(method string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[method]++
}

func (r *methodRecorder) snapshot() map[string]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]int, len(r.m))
	for k, v := range r.m {
		out[k] = v
	}
	return out
}

func readOnly(rec *methodRecorder, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.record(r.Method)
		if r.Method != http.MethodGet && r.Method != "PROPFIND" {
			http.Error(w, "read only", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func standardWrap(rec *methodRecorder) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return requireAuth(readOnly(rec, h))
	}
}

func authedTestClient(t *testing.T, f fixture, root string) *Client {
	t.Helper()
	c, err := Open(Config{URL: f.srv.URL, Root: root, Username: testUser, Password: testPass, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestConfigValidation(t *testing.T) {
	bad := []struct {
		name string
		cfg  Config
	}{
		{"http without consent", Config{URL: "http://example.com/dav"}},
		{"ftp", Config{URL: "ftp://example.com/dav", AllowHTTP: true}},
		{"missing host", Config{URL: "https:///dav"}},
		{"empty url", Config{}},
		{"userinfo", Config{URL: "https://u:p@example.com/dav"}},
		{"query", Config{URL: "https://example.com/dav?a=1"}},
		{"fragment", Config{URL: "https://example.com/dav#top"}},
		{"root relative", Config{URL: "https://example.com/dav", Root: "照片"}},
		{"root dotdot", Config{URL: "https://example.com/dav", Root: "/照片/../secret"}},
		{"root nul", Config{URL: "https://example.com/dav", Root: "/a\x00b"}},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Open(tt.cfg); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	good := []Config{
		{URL: "https://example.com/dav"},
		{URL: "http://example.com/dav", AllowHTTP: true},
		{URL: "https://example.com/remote.php/dav/files/alice/", Root: "/照片"},
		{URL: "https://example.invalid/dav/", Root: "/"},
	}
	for i, cfg := range good {
		if _, err := Open(cfg); err != nil {
			t.Errorf("good config %d: %v", i, err)
		}
	}
}

func TestTLSCertificateVerification(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	h := requireAuth(&webdav.Handler{FileSystem: webdav.Dir(dir), LockSystem: webdav.NewMemLS()})
	srv := httptest.NewUnstartedServer(h)
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	defer srv.Close()

	c, err := Open(Config{URL: srv.URL, Username: testUser, Password: testPass})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadDir(t.Context(), "/"); err == nil {
		t.Fatal("ReadDir succeeded against a self-signed certificate")
	}

	c2, err := Open(Config{URL: srv.URL, Username: testUser, Password: testPass, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c2.ReadDir(t.Context(), "/"); err != nil {
		t.Fatalf("trusted client: %v", err)
	}
}

func TestAuthentication(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	tests := []struct {
		name, user, pass string
		wantErr          bool
	}{
		{"no credentials", "", "", true},
		{"wrong password", testUser, "nope", true},
		{"correct", testUser, testPass, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := Open(Config{URL: f.srv.URL, AllowHTTP: true, Username: tt.user, Password: tt.pass})
			if err != nil {
				t.Fatal(err)
			}
			entries, err := c.ReadDir(t.Context(), "/")
			if tt.wantErr {
				if !errors.Is(err, ErrUnauthorized) {
					t.Fatalf("err = %v, want ErrUnauthorized", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 5 {
				t.Errorf("got %d entries, want 5", len(entries))
			}
		})
	}
}

func TestReadDirAndStat(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	c := authedTestClient(t, f, "")
	ctx := t.Context()

	entries, err := c.ReadDir(ctx, "/")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("root entries = %d, want 5", len(entries))
	}
	if !sort.SliceIsSorted(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name }) {
		t.Error("entries not sorted by name")
	}
	byName := make(map[string]Entry, len(entries))
	for _, e := range entries {
		byName[e.Name] = e
		if e.Path == "/" || strings.HasSuffix(e.Path, "/") {
			t.Errorf("unexpected entry path %q", e.Path)
		}
	}
	hello, ok := byName["hello.txt"]
	if !ok {
		t.Fatal("missing hello.txt")
	}
	if hello.Path != "/hello.txt" || hello.IsDir || hello.Size != int64(len(helloData)) || hello.ModTime.IsZero() {
		t.Errorf("hello = %+v", hello)
	}
	if !strings.HasPrefix(hello.ContentType, "text/plain") {
		t.Errorf("hello content type = %q", hello.ContentType)
	}
	dir, ok := byName["中文 目录"]
	if !ok {
		t.Fatal("missing 中文 目录")
	}
	if dir.Path != "/中文 目录" || !dir.IsDir {
		t.Errorf("dir = %+v", dir)
	}
	if _, ok := byName["空目录"]; !ok {
		t.Error("missing 空目录")
	}

	nested, err := c.ReadDir(ctx, "/中文 目录")
	if err != nil {
		t.Fatal(err)
	}
	if len(nested) != 1 {
		t.Fatalf("nested entries = %d, want 1", len(nested))
	}
	file := nested[0]
	if file.Name != chineseName || file.Path != "/中文 目录/"+chineseName || file.IsDir || file.Size != int64(len(chineseData)) {
		t.Errorf("nested file = %+v", file)
	}

	for _, p := range []string{"/", "/sub", "/中文 目录/" + chineseName} {
		e, err := c.Stat(ctx, p)
		if err != nil {
			t.Fatalf("Stat %q: %v", p, err)
		}
		if e.Path != p {
			t.Errorf("Stat %q path = %q", p, e.Path)
		}
		switch p {
		case "/", "/sub":
			if !e.IsDir {
				t.Errorf("Stat %q: IsDir = false", p)
			}
		default:
			if e.IsDir || e.Size != int64(len(chineseData)) {
				t.Errorf("Stat %q: %+v", p, e)
			}
		}
	}

	empty, err := c.ReadDir(ctx, "/空目录")
	if err != nil {
		t.Fatal(err)
	}
	if len(empty) != 0 {
		t.Errorf("empty dir has %d entries", len(empty))
	}

	if _, err := c.Stat(ctx, "/missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Stat missing: %v", err)
	}
	if _, err := c.ReadDir(ctx, "/missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadDir missing: %v", err)
	}
}

func TestInvalidPathsNotSent(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv.Close()
	c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/../secret", "/a/../b", "relative", "/a\x00b"} {
		if _, err := c.ReadDir(t.Context(), p); err == nil {
			t.Errorf("ReadDir(%q) succeeded", p)
		}
		if _, err := c.Download(t.Context(), p); err == nil {
			t.Errorf("Download(%q) succeeded", p)
		}
		if _, err := c.OpenRange(t.Context(), p, 0, 1); err == nil {
			t.Errorf("OpenRange(%q) succeeded", p)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("sent %d requests for invalid paths", hits.Load())
	}
}

func TestDownload(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	writeFile(t, filepath.Join(f.dir, "big.bin"), sampleBytes(1<<20+7))
	c := authedTestClient(t, f, "")
	ctx := t.Context()

	cases := []struct {
		path string
		want []byte
	}{
		{"/hello.txt", helloData},
		{"/中文 目录/" + chineseName, chineseData},
		{"/big.bin", sampleBytes(1<<20 + 7)},
	}
	for _, tt := range cases {
		t.Run(tt.path, func(t *testing.T) {
			file, err := c.Download(ctx, tt.path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if file.StatusCode != 200 || file.Partial || file.Size != int64(len(tt.want)) || file.Start != 0 || file.End != int64(len(tt.want))-1 {
				t.Errorf("meta = %+v", file)
			}
			got, err := io.ReadAll(file.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("body mismatch: got %d bytes, want %d", len(got), len(tt.want))
			}
		})
	}

	t.Run("empty file", func(t *testing.T) {
		file, err := c.Download(ctx, "/empty.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if file.Size != 0 || file.Start != 0 || file.End != -1 {
			t.Errorf("meta = %+v", file)
		}
		got, err := io.ReadAll(file.Body)
		if err != nil || len(got) != 0 {
			t.Errorf("empty body: %d bytes, err %v", len(got), err)
		}
	})

	t.Run("unknown length", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			io.WriteString(w, "chunked body")
		}))
		defer srv.Close()
		cc, err := Open(Config{URL: srv.URL, AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		file, err := cc.Download(ctx, "/stream.txt")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if file.Size != -1 || file.Start != 0 || file.End != -1 || file.Partial {
			t.Errorf("meta = %+v", file)
		}
		got, err := io.ReadAll(file.Body)
		if err != nil || string(got) != "chunked body" {
			t.Errorf("body = %q, err %v", got, err)
		}
	})
}

func TestHTTPErrors(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	c := authedTestClient(t, f, "")
	if _, err := c.Download(t.Context(), "/missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing download: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimSuffix(r.URL.Path, "/") {
		case "/forbidden":
			http.Error(w, "no", http.StatusForbidden)
		case "/boom":
			http.Error(w, "boom", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c2, err := Open(Config{URL: srv.URL, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c2.Download(t.Context(), "/forbidden"); !errors.Is(err, ErrForbidden) {
		t.Errorf("forbidden: %v", err)
	}
	if _, err := c2.ReadDir(t.Context(), "/forbidden"); !errors.Is(err, ErrForbidden) {
		t.Errorf("propfind forbidden: %v", err)
	}
	_, err = c2.Download(t.Context(), "/boom")
	var he *HTTPError
	if !errors.As(err, &he) || he.Status != 500 || he.Method != "GET" || he.Path != "/boom" {
		t.Fatalf("boom err = %v", err)
	}
}

func TestOpenRange(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	c := authedTestClient(t, f, "")
	ctx := t.Context()
	cases := []struct {
		name        string
		off, length int64
		want        []byte
	}{
		{"first bytes", 0, 5, helloData[:5]},
		{"middle", 2, 4, helloData[2:6]},
		{"tail", int64(len(helloData) - 3), 3, helloData[len(helloData)-3:]},
		{"single byte", 0, 1, helloData[:1]},
		{"clamped at EOF", 5, 100, helloData[5:]},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			file, err := c.OpenRange(ctx, "/hello.txt", tt.off, tt.length)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if file.StatusCode != 206 || !file.Partial {
				t.Errorf("meta = %+v", file)
			}
			if file.Start != tt.off {
				t.Errorf("Start = %d, want %d", file.Start, tt.off)
			}
			if file.End != tt.off+int64(len(tt.want))-1 {
				t.Errorf("End = %d, want %d", file.End, tt.off+int64(len(tt.want))-1)
			}
			if file.Size != int64(len(helloData)) {
				t.Errorf("Size = %d, want %d", file.Size, len(helloData))
			}
			got, err := io.ReadAll(file.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	if _, err := c.OpenRange(ctx, "/hello.txt", int64(len(helloData))+5, 10); !errors.Is(err, ErrRangeOutOfRange) {
		t.Errorf("416: %v", err)
	}
	for _, args := range [][2]int64{{-1, 1}, {0, 0}, {0, -1}, {math.MaxInt64 - 2, 10}} {
		if _, err := c.OpenRange(ctx, "/hello.txt", args[0], args[1]); err == nil {
			t.Errorf("OpenRange(%d, %d) succeeded", args[0], args[1])
		}
	}
	if _, err := c.OpenRange(ctx, "/missing", 0, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing range: %v", err)
	}
}

func TestRangeIgnored(t *testing.T) {
	var sawRange atomic.Bool
	dir := t.TempDir()
	writeFixture(t, dir)
	h := &webdav.Handler{FileSystem: webdav.Dir(dir), LockSystem: webdav.NewMemLS()}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
			sawRange.Store(true)
			r.Header.Del("Range")
		}
		h.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(requireAuth(inner))
	defer srv.Close()
	c, err := Open(Config{URL: srv.URL, AllowHTTP: true, Username: testUser, Password: testPass})
	if err != nil {
		t.Fatal(err)
	}

	file, err := c.OpenRange(t.Context(), "/hello.txt", 2, 4)
	if file != nil {
		t.Fatalf("got file %+v for ignored range", file)
	}
	if !errors.Is(err, ErrRangeIgnored) {
		t.Fatalf("err = %v, want ErrRangeIgnored", err)
	}
	if !sawRange.Load() {
		t.Error("server never received the Range header")
	}

	dl, err := c.Download(t.Context(), "/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer dl.Close()
	got, err := io.ReadAll(dl.Body)
	if err != nil || !bytes.Equal(got, helloData) {
		t.Errorf("download fallback: %q, err %v", got, err)
	}
}

func TestRangeMismatch(t *testing.T) {
	const wantBody = "0123456789"
	cases := []struct {
		name, contentRange, body string
	}{
		{"wrong start", "bytes 9-19/100", wantBody},
		{"short end", "bytes 10-18/100", "012345678"},
		{"long end", "bytes 10-20/100", wantBody + "x"},
		{"total at range end", "bytes 10-19/15", wantBody},
		{"star total", "bytes 10-19/*", wantBody},
		{"missing header", "", wantBody},
		{"wrong unit", "items 10-19/100", wantBody},
		{"multiple ranges", "bytes 10-19/100, bytes 20-29/100", wantBody},
		{"bad syntax", "bytes 10/100", wantBody},
		{"content length short", "bytes 10-19/100", "012345678"},
		{"content length long", "bytes 10-19/100", wantBody + "x"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Range") != "bytes=10-19" {
					http.Error(w, "bad request", http.StatusBadRequest)
					return
				}
				if tt.contentRange != "" {
					w.Header().Set("Content-Range", tt.contentRange)
				}
				w.WriteHeader(http.StatusPartialContent)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()
			c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			file, err := c.OpenRange(t.Context(), "/file", 10, 10)
			if file != nil {
				t.Errorf("returned file %+v on mismatch", file)
			}
			if !errors.Is(err, ErrRangeMismatch) {
				t.Fatalf("err = %v, want ErrRangeMismatch", err)
			}
		})
	}

	t.Run("valid", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Range") != "bytes=10-19" {
				http.Error(w, "bad range", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Range", "bytes 10-19/100")
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", "\"e1\"")
			w.WriteHeader(http.StatusPartialContent)
			io.WriteString(w, wantBody)
		}))
		defer srv.Close()
		c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		file, err := c.OpenRange(t.Context(), "/file", 10, 10)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if file.Start != 10 || file.End != 19 || file.Size != 100 || !file.Partial || file.StatusCode != 206 || file.ETag != "\"e1\"" {
			t.Errorf("meta = %+v", file)
		}
		got, err := io.ReadAll(file.Body)
		if err != nil || string(got) != wantBody {
			t.Errorf("body = %q, err %v", got, err)
		}
	})
}

func TestHugeRange(t *testing.T) {
	const total = int64(8) << 30
	const off = int64(6)<<30 + 123
	const n = 64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Range")
		want := fmt.Sprintf("bytes=%d-%d", off, off+n-1)
		if r.Method != http.MethodGet || r.URL.Path != "/huge.bin" || got != want {
			http.Error(w, "unexpected request "+got, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, total))
		w.WriteHeader(http.StatusPartialContent)
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = byte((off + int64(i)) % 251)
		}
		w.Write(buf)
	}))
	defer srv.Close()
	c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	file, err := c.OpenRange(t.Context(), "/huge.bin", off, n)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if file.Start != off || file.End != off+n-1 || file.Size != total || !file.Partial {
		t.Errorf("meta = %+v", file)
	}
	got, err := io.ReadAll(file.Body)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, n)
	for i := range want {
		want[i] = byte((off + int64(i)) % 251)
	}
	if !bytes.Equal(got, want) {
		t.Error("huge range bytes differ")
	}
}

func TestNonRootURLAndRoot(t *testing.T) {
	for _, suffix := range []string{"", "/"} {
		t.Run("suffix "+suffix, func(t *testing.T) {
			rec := &methodRecorder{m: map[string]int{}}
			f := newFixture(t, "/dav", "/照片", standardWrap(rec))
			c, err := Open(Config{URL: f.srv.URL + "/dav" + suffix, Root: "/照片", Username: testUser, Password: testPass, AllowHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			entries, err := c.ReadDir(t.Context(), "/")
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 5 {
				t.Fatalf("entries = %d, want 5: %+v", len(entries), entries)
			}
			nested, err := c.ReadDir(t.Context(), "/中文 目录")
			if err != nil {
				t.Fatal(err)
			}
			if len(nested) != 1 || nested[0].Name != chineseName || nested[0].Path != "/中文 目录/"+chineseName {
				t.Fatalf("nested = %+v", nested)
			}
			file, err := c.Download(t.Context(), nested[0].Path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(file.Body)
			file.Close()
			if err != nil || !bytes.Equal(got, chineseData) {
				t.Errorf("body = %q, err %v", got, err)
			}
		})
	}
}

func TestURLSpecialCharacters(t *testing.T) {
	const filePath = "/a?b#c 100% d/中.txt"
	var gotURI, gotQuery, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI, gotQuery, gotPath = r.RequestURI, r.URL.RawQuery, r.URL.Path
		if r.Method == http.MethodGet {
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, "ok")
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusMultiStatus)
		io.WriteString(w, "<multistatus xmlns=\"DAV:\"></multistatus>")
	}))
	defer srv.Close()
	c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Download(t.Context(), filePath)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if gotQuery != "" || gotPath != filePath {
		t.Errorf("GET path=%q query=%q uri=%q", gotPath, gotQuery, gotURI)
	}
	for _, enc := range []string{"%3F", "%23", "%25", "%20", "%E4%B8%AD"} {
		if !strings.Contains(strings.ToUpper(gotURI), enc) {
			t.Errorf("GET URI %q missing %s", gotURI, enc)
		}
	}
	if strings.Contains(gotURI, "?") {
		t.Errorf("GET URI has a raw query separator: %q", gotURI)
	}

	if _, err := c.ReadDir(t.Context(), "/dir?x#y 1%"); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "" || gotPath != "/dir?x#y 1%/" {
		t.Errorf("PROPFIND path=%q query=%q uri=%q", gotPath, gotQuery, gotURI)
	}
	if !strings.HasSuffix(strings.ToUpper(gotURI), "/DIR%3FX%23Y%201%25/") {
		t.Errorf("PROPFIND URI = %q", gotURI)
	}
}

func TestPropfindHrefAndXML(t *testing.T) {
	const tmpl = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n" +
		"<{T}multistatus {NS}>\n" +
		"  <{T}response>\n" +
		"    <{T}href>/照片/</{T}href>\n" +
		"    <{T}propstat>\n" +
		"      <{T}prop><{T}displayname>照片</{T}displayname><{T}resourcetype><{T}collection/></{T}resourcetype></{T}prop>\n" +
		"      <{T}status>HTTP/1.1 200 OK</{T}status>\n" +
		"    </{T}propstat>\n" +
		"  </{T}response>\n" +
		"  <{T}response>\n" +
		"    <{T}href>/照片/%E4%B8%AD%E6%96%87.txt</{T}href>\n" +
		"    <{T}propstat>\n" +
		"      <{T}prop>\n" +
		"        <{T}displayname>中文.txt</{T}displayname>\n" +
		"        <{T}resourcetype/>\n" +
		"        <{T}getcontentlength>6</{T}getcontentlength>\n" +
		"        <{T}getlastmodified>Mon, 02 Jan 2006 15:04:05 GMT</{T}getlastmodified>\n" +
		"        <{T}getetag>\"v1\"</{T}getetag>\n" +
		"        <{T}getcontenttype>text/plain</{T}getcontenttype>\n" +
		"      </{T}prop>\n" +
		"      <{T}status>HTTP/1.1 200 OK</{T}status>\n" +
		"    </{T}propstat>\n" +
		"    <{T}propstat>\n" +
		"      <{T}prop><{T}displayname>ignored</{T}displayname></{T}prop>\n" +
		"      <{T}status>HTTP/1.1 404 Not Found</{T}status>\n" +
		"    </{T}propstat>\n" +
		"  </{T}response>\n" +
		"  <{T}response>\n" +
		"    <{T}href>{HOST}/%E7%85%A7%E7%89%87/abs.txt</{T}href>\n" +
		"    <{T}propstat>\n" +
		"      <{T}prop><{T}resourcetype/><{T}getcontentlength>3</{T}getcontentlength></{T}prop>\n" +
		"      <{T}status>HTTP/1.1 200 OK</{T}status>\n" +
		"    </{T}propstat>\n" +
		"  </{T}response>\n" +
		"  <{T}response>\n" +
		"    <{T}href>/other/evil.txt</{T}href>\n" +
		"    <{T}propstat><{T}prop><{T}getcontentlength>1</{T}getcontentlength></{T}prop><{T}status>HTTP/1.1 200 OK</{T}status></{T}propstat>\n" +
		"  </{T}response>\n" +
		"  <{T}response>\n" +
		"    <{T}href>/照片/../evil.txt</{T}href>\n" +
		"    <{T}propstat><{T}prop><{T}getcontentlength>1</{T}getcontentlength></{T}prop><{T}status>HTTP/1.1 200 OK</{T}status></{T}propstat>\n" +
		"  </{T}response>\n" +
		"</{T}multistatus>"
	for _, prefix := range []string{"D:", ""} {
		t.Run("prefix "+prefix, func(t *testing.T) {
			var bodySeen, depthSeen string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "PROPFIND" {
					http.Error(w, "method", http.StatusMethodNotAllowed)
					return
				}
				depthSeen = r.Header.Get("Depth")
				b, _ := io.ReadAll(r.Body)
				bodySeen = string(b)
				ns := "xmlns=\"DAV:\""
				if prefix != "" {
					ns = "xmlns:D=\"DAV:\""
				}
				xml := strings.NewReplacer("{T}", prefix, "{NS}", ns, "{HOST}", "http://"+r.Host).Replace(tmpl)
				w.Header().Set("Content-Type", "application/xml; charset=utf-8")
				w.WriteHeader(http.StatusMultiStatus)
				io.WriteString(w, xml)
			}))
			defer srv.Close()
			c, err := Open(Config{URL: srv.URL, Root: "/照片", AllowHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			entries, err := c.ReadDir(t.Context(), "/")
			if err != nil {
				t.Fatal(err)
			}
			if depthSeen != "1" {
				t.Errorf("Depth = %q, want 1", depthSeen)
			}
			if !strings.Contains(bodySeen, "propfind") {
				t.Errorf("request body = %q", bodySeen)
			}
			if len(entries) != 2 {
				t.Fatalf("entries = %d: %+v", len(entries), entries)
			}
			if entries[0].Name != "abs.txt" || entries[0].Path != "/abs.txt" || entries[0].Size != 3 {
				t.Errorf("entry 0 = %+v", entries[0])
			}
			e := entries[1]
			wantTime := time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)
			if e.Name != "中文.txt" || e.Path != "/中文.txt" || e.Size != 6 || e.ETag != "\"v1\"" || e.ContentType != "text/plain" || !e.ModTime.Equal(wantTime) {
				t.Errorf("entry 1 = %+v", e)
			}
		})
	}
}

func TestPropfindErrors(t *testing.T) {
	t.Run("malformed xml", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusMultiStatus)
			io.WriteString(w, "<multistatus>")
		}))
		defer srv.Close()
		c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.ReadDir(t.Context(), "/"); err == nil {
			t.Fatal("expected error for malformed XML")
		}
	})
	t.Run("non 207", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, "<multistatus/>")
		}))
		defer srv.Close()
		c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.ReadDir(t.Context(), "/"); err == nil {
			t.Fatal("expected error for non-207 response")
		}
	})
}

func TestReadOnlyMethods(t *testing.T) {
	rec := &methodRecorder{m: map[string]int{}}
	f := newFixture(t, "", "", standardWrap(rec))
	c := authedTestClient(t, f, "")
	ctx := t.Context()
	if _, err := c.ReadDir(ctx, "/"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Stat(ctx, "/hello.txt"); err != nil {
		t.Fatal(err)
	}
	dl, err := c.Download(ctx, "/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, dl.Body)
	dl.Close()
	r, err := c.OpenRange(ctx, "/hello.txt", 0, 4)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, r.Body)
	r.Close()

	seen := rec.snapshot()
	for m := range seen {
		if m != http.MethodGet && m != "PROPFIND" {
			t.Errorf("client sent %s", m)
		}
	}
	if seen[http.MethodGet] == 0 || seen["PROPFIND"] == 0 {
		t.Errorf("methods = %v", seen)
	}
}

func TestRedirects(t *testing.T) {
	t.Run("same host preserves PROPFIND and credentials", func(t *testing.T) {
		var mu sync.Mutex
		var gotMethod, gotAuth, gotBody string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/old/":
				http.Redirect(w, r, "/new/", http.StatusMovedPermanently)
			case "/new/":
				b, _ := io.ReadAll(r.Body)
				mu.Lock()
				gotMethod, gotAuth, gotBody = r.Method, r.Header.Get("Authorization"), string(b)
				mu.Unlock()
				w.WriteHeader(http.StatusMultiStatus)
				io.WriteString(w, `<multistatus xmlns="DAV:"><response><href>/new/file.txt</href>
					<propstat><prop><displayname>other/name</displayname></prop><status>HTTP/1.1 200 OK</status></propstat>
				</response></multistatus>`)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()
		c, err := Open(Config{URL: srv.URL, Username: "u", Password: "p", AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		entries, err := c.ReadDir(t.Context(), "/old")
		if err != nil || len(entries) != 1 || entries[0].Path != "/old/file.txt" || entries[0].Name != "file.txt" || entries[0].Size != -1 {
			t.Fatalf("redirect listing: %+v %v", entries, err)
		}
		mu.Lock()
		defer mu.Unlock()
		if gotMethod != "PROPFIND" || gotAuth == "" || !strings.Contains(gotBody, "propfind") {
			t.Errorf("redirected request: method=%q auth=%q body=%q", gotMethod, gotAuth, gotBody)
		}
	})
	t.Run("cross host rejected", func(t *testing.T) {
		var targetHits atomic.Int32
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			targetHits.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer target.Close()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL+"/file", http.StatusFound)
		}))
		defer srv.Close()
		c, err := Open(Config{URL: srv.URL, Username: "u", Password: "p", AllowHTTP: true})
		if err != nil {
			t.Fatal(err)
		}
		if f, err := c.Download(t.Context(), "/file"); err == nil {
			f.Close()
			t.Fatal("expected cross-host redirect error")
		}
		if targetHits.Load() != 0 {
			t.Error("request followed to another host")
		}
	})
}

func TestContextCancelled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.Download(ctx, "/slow"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
}

func TestConcurrentUse(t *testing.T) {
	f := newFixture(t, "", "", requireAuth)
	c := authedTestClient(t, f, "")
	ctx := t.Context()
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				if _, err := c.ReadDir(ctx, "/"); err != nil {
					errs <- err
					return
				}
				if _, err := c.Stat(ctx, "/hello.txt"); err != nil {
					errs <- err
					return
				}
				file, err := c.OpenRange(ctx, "/hello.txt", 1, 4)
				if err != nil {
					errs <- err
					return
				}
				got, err := io.ReadAll(file.Body)
				file.Close()
				if err != nil || !bytes.Equal(got, helloData[1:5]) {
					errs <- fmt.Errorf("range got %q, err %v", got, err)
					return
				}
				dl, err := c.Download(ctx, "/hello.txt")
				if err != nil {
					errs <- err
					return
				}
				got, err = io.ReadAll(dl.Body)
				dl.Close()
				if err != nil || !bytes.Equal(got, helloData) {
					errs <- fmt.Errorf("download got %q, err %v", got, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestEntryLength(t *testing.T) {
	for _, length := range []string{"0", "17", "-1", "bad", "9223372036854775808"} {
		t.Run(length, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusMultiStatus)
				fmt.Fprintf(w, `<multistatus xmlns="DAV:"><response><href>/file</href>
				<propstat><prop><getetag>"v1"</getetag></prop><status>HTTP/1.1 200 OK</status></propstat>
				<propstat><prop><getcontentlength>%s</getcontentlength></prop><status>HTTP/1.1 200 OK</status></propstat>
				</response></multistatus>`, length)
			}))
			defer srv.Close()
			c, err := Open(Config{URL: srv.URL, AllowHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			e, err := c.Stat(t.Context(), "/file")
			if length == "0" || length == "17" {
				if err != nil || fmt.Sprint(e.Size) != length || e.ETag != `"v1"` {
					t.Fatalf("metadata: %+v %v", e, err)
				}
			} else if err == nil {
				t.Fatal("accepted invalid size")
			}
		})
	}
}
