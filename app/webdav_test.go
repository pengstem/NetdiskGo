package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	xwebdav "golang.org/x/net/webdav"

	"github.com/pengstem/NetdiskGo/internal/auth"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

const (
	davUser = "tester"
	davPass = "secret"
)

func startDAV(t *testing.T, files map[string][]byte, wrap func(http.Handler) http.Handler) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := &xwebdav.Handler{FileSystem: xwebdav.Dir(dir), LockSystem: xwebdav.NewMemLS()}
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != davUser || p != davPass {
			w.Header().Set("WWW-Authenticate", `Basic realm="dav"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
	if wrap != nil {
		handler = wrap(handler)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv.URL
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 120, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWebDAVDrive(t *testing.T) {
	url := startDAV(t, map[string][]byte{
		"说明.txt":   []byte("hello webdav"),
		"照片/a.txt": []byte("a in folder"),
	}, nil)
	cfg := webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true}
	d, err := newWebDAVDrive(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if d.Credentials().Provider != webdavProvider {
		t.Fatal("provider")
	}
	u, err := d.User(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if u.UK != webdavUK(cfg) || u.Name != davUser || u.UK <= 0 {
		t.Fatalf("user %+v", u)
	}
	bad, err := newWebDAVDrive(webdavConfig{URL: url, Username: davUser, Password: "wrong", AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.User(context.Background()); err == nil || !strings.Contains(err.Error(), "认证失败") {
		t.Fatalf("wrong password error: %v", err)
	}
	files, err := d.List(context.Background(), "/", baidu.Order{By: "name"})
	if err != nil {
		t.Fatal(err)
	}
	var file, dir *baidu.File
	for i := range files {
		switch files[i].Name {
		case "说明.txt":
			file = &files[i]
		case "照片":
			dir = &files[i]
		}
	}
	if file == nil || dir == nil || !dir.IsDir || file.IsDir {
		t.Fatalf("listing %+v", files)
	}
	if file.Path != "/说明.txt" || file.Size != int64(len("hello webdav")) || file.FsID <= 0 {
		t.Fatalf("file %+v", *file)
	}
	if _, err := d.List(context.Background(), "/照片", baidu.Order{}); err != nil {
		t.Fatal(err)
	}
	// The preview path reads bounded ranges through Fetch.
	got, err := remote.ReadAll(context.Background(), d, baidu.Expired, file.Path, file.Size, 1<<20, nil)
	if err != nil || string(got) != "hello webdav" {
		t.Fatalf("ReadAll %q, %v", got, err)
	}
	resp, err := d.Fetch(context.Background(), file.Path, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || string(body) != "llo " || resp.Header.Get("Content-Range") != "bytes 2-5/12" {
		t.Fatalf("range %d %q %q", resp.StatusCode, body, resp.Header.Get("Content-Range"))
	}
	full, err := d.Fetch(context.Background(), file.Path, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := io.ReadAll(full.Body)
	full.Body.Close()
	if full.StatusCode != http.StatusOK || string(all) != "hello webdav" {
		t.Fatalf("download %d %q", full.StatusCode, all)
	}
	if q, err := d.Quota(context.Background()); err != nil || q.Total != 0 {
		t.Fatalf("quota %+v %v", q, err)
	}
	if err := d.Mkdir(context.Background(), "/x"); err == nil || !strings.Contains(err.Error(), "只读") {
		t.Fatalf("mkdir %v", err)
	}
	if err := d.Upload(context.Background(), "local", "/x", 1, nil, nil, nil); err == nil {
		t.Fatal("upload allowed")
	}
}

func TestWebDAVSavedAccountRoundTrip(t *testing.T) {
	cfg := webdavConfig{URL: "https://dav.example.com/remote.php/dav/files/alice/", Root: "/照片", Username: "alice", Password: "app-pass"}
	acc := savedAccount{Credentials: baidu.Credentials{Provider: webdavProvider}, WebDAV: &cfg, UK: webdavUK(cfg), Name: "alice"}
	data, err := json.Marshal(accountFile{savedAccount: acc, Others: []savedAccount{{UK: 7, Name: "other"}}})
	if err != nil {
		t.Fatal(err)
	}
	var got accountFile
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Provider != webdavProvider || got.WebDAV == nil || *got.WebDAV != cfg || got.UK != acc.UK || len(got.Others) != 1 {
		t.Fatalf("round trip %+v", got)
	}
	c, err := openSaved(got.savedAccount)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := c.(*webdavDrive)
	if !ok || d.cfg != cfg || d.Credentials().Provider != webdavProvider {
		t.Fatalf("opened %T", c)
	}
	if providerName(webdavProvider) != "WebDAV" || accountLabel(got.savedAccount) != "WebDAV · alice" {
		t.Fatalf("labels %q %q", providerName(webdavProvider), accountLabel(got.savedAccount))
	}
}

func TestWebDAVLoginAndReadOnlyUI(t *testing.T) {
	url := startDAV(t, map[string][]byte{
		"说明.txt":   []byte("你好，WebDAV"),
		"照片/猫.png": testPNG(t),
	}, nil)
	a := New()
	a.fake = true
	a.phase = phaseLogin
	tt := ui.NewTester(a.View, 900, 760)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	t.Cleanup(a.onSignedOut)
	t.Cleanup(a.closePreview)
	tt.Advance(300 * time.Millisecond)
	mustClick(t, tt, "WebDAV")
	tt.Advance(200 * time.Millisecond)
	save(t, tt, "webdav-login")
	if tt.HasText("请用百度网盘 App 扫码") {
		t.Fatal("WebDAV shows a QR code")
	}
	focusType := func(label, text string) {
		t.Helper()
		if err := tt.Focus("WebDAV " + label); err != nil {
			t.Fatalf("focus %q: %v", label, err)
		}
		tt.Type(text)
		tt.Advance(50 * time.Millisecond)
	}
	focusType("地址", url)
	focusType("用户名", davUser)
	focusType("应用密码", davPass)
	mustClick(t, tt, "连接")
	waitFor(t, tt, "仅允许 HTTPS")
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "允许明文 HTTP")
	if !ok || sw.Offscreen {
		t.Fatal("missing Allow HTTP switch")
	}
	r := sw.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(100 * time.Millisecond)
	mustClick(t, tt, "连接")
	waitFor(t, tt, "说明.txt")
	tt.Advance(500 * time.Millisecond)
	if !a.isWebDAV() || !a.readOnly() || a.sess.provider != webdavProvider {
		t.Fatalf("session %+v", a.sess)
	}
	all := strings.Join(tt.Texts(), "\n")
	for _, hidden := range []string{"回收站", "离线下载", "跨网盘分享", "上传", "新建文件夹"} {
		if strings.Contains(all, hidden) {
			t.Fatalf("read-only browser shows %q: %s", hidden, all)
		}
	}
	for _, shown := range []string{"我的文件", "传输", "说明.txt", "照片"} {
		if !strings.Contains(all, shown) {
			t.Fatalf("browser missing %q: %s", shown, all)
		}
	}
	save(t, tt, "webdav-files")
	// Context menu on a file offers reading only.
	rightClickRow(t, tt, "说明.txt")
	tt.Advance(300 * time.Millisecond)
	all = strings.Join(tt.Texts(), "\n")
	for _, hidden := range []string{"删除", "重命名", "分享", "移动到…", "复制到…", "新建文件夹"} {
		if strings.Contains(all, hidden) {
			t.Fatalf("read-only menu shows %q: %s", hidden, all)
		}
	}
	for _, shown := range []string{"打开", "下载", "复制路径", "显示详情"} {
		if !strings.Contains(all, shown) {
			t.Fatalf("read-only menu missing %q: %s", shown, all)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	// Text and image previews read through bounded ranges.
	a.open(fileNamed(t, a, "/", "说明.txt"))
	waitPreview(t, a, tt, func() bool { return a.pv.buf != nil })
	if got := a.pv.buf.Line(0); got != "你好，WebDAV" {
		t.Fatalf("text preview %q", got)
	}
	a.closePreview()
	a.router.Push(filesRoute("/照片"))
	waitFor(t, tt, "猫.png")
	a.open(fileNamed(t, a, "/照片", "猫.png"))
	waitPreview(t, a, tt, func() bool { return a.pv.image != nil })
	a.closePreview()
	// Settings shows the current connection and disconnect only.
	a.router.Push("/settings")
	waitFor(t, tt, "断开连接")
	tt.Advance(500 * time.Millisecond)
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "WebDAV · 只读") {
		t.Fatalf("settings texts %q", tt.Texts())
	}
	if tt.HasText("MCP 服务") || tt.HasText("上传") || tt.HasText("网盘空间") {
		t.Fatalf("read-only settings texts %q", tt.Texts())
	}
	save(t, tt, "webdav-settings")
	mustClick(t, tt, "断开连接")
	waitUntil(t, tt, "signed out", func() bool { return a.phase == phaseLogin })
	if a.sess != nil || a.login.provider != webdavProvider {
		t.Fatalf("after disconnect %+v", a.login)
	}
}

func TestWebDAVSequentialFallback(t *testing.T) {
	const content = "blocks of text that cannot be ranged"
	url := startDAV(t, map[string][]byte{"说明.txt": []byte(content), "other.txt": []byte("abcdef")}, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/说明.txt" {
				r.Header.Del("Range")
			}
			next.ServeHTTP(w, r)
		})
	})
	d, err := newWebDAVDrive(webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	files, err := d.List(ctx, "/", baidu.Order{})
	if err != nil || len(files) != 2 {
		t.Fatalf("list: %v %v", files, err)
	}
	var f baidu.File
	for _, file := range files {
		if file.Path == "/说明.txt" {
			f = file
		}
	}
	if err := d.probeRange(ctx, f); !errors.Is(err, remote.ErrRangeIgnored) {
		t.Fatal(err)
	}
	data, err := remote.ReadAll(ctx, d, nil, f.Path, f.Size, 1024, nil)
	if err != nil || string(data) != content {
		t.Fatalf("preview %q: %v", data, err)
	}
	if _, err := remote.ReadAll(ctx, d, nil, f.Path, -1, 4, nil); !errors.Is(err, remote.ErrTooLarge) {
		t.Fatalf("unknown size limit: %v", err)
	}
	resp, err := d.Fetch(ctx, "/other.txt", 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	m := transfer.New(d, nil, "")
	defer m.Close()
	finished := make(chan transfer.Task, 2)
	m.OnFinish = func(task transfer.Task) { finished <- task }
	for _, size := range []int64{int64(len(content)), -1} {
		f.Size = size
		dir := t.TempDir()
		m.AddDownload(f, dir, nil)
		select {
		case task := <-finished:
			got, err := os.ReadFile(task.Local)
			if err != nil || string(got) != content || task.Size != int64(len(content)) || task.State != transfer.Done {
				t.Fatalf("download %+v: %q %v", task, got, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("sequential download stalled: %+v", m.Tasks())
		}
	}
}

func TestWebDAVChangedFile(t *testing.T) {
	url := startDAV(t, map[string][]byte{"file": []byte("abcdef")}, nil)
	d, err := newWebDAVDrive(webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []remote.Source{d.ForFile(4, ""), d.ForFile(6, `"previous"`)} {
		if _, err := src.Fetch(t.Context(), "/file", 0, 4); !errors.Is(err, remote.ErrFileChanged) {
			t.Fatalf("changed file: %v", err)
		}
	}
}

func TestWebDAVNotRelayTarget(t *testing.T) {
	a := New()
	a.sess = &session{user: &baidu.User{UK: 1}}
	a.accounts = []savedAccount{{UK: 2, Credentials: baidu.Credentials{Provider: webdavProvider}}}
	r := a.newRelay()
	defer a.stopRelay()
	if len(r.disks) != 1 || r.dst != nil {
		t.Fatal("WebDAV offered in cross-drive transfers")
	}
}

func TestWebDAVPersist(t *testing.T) {
	url := startDAV(t, map[string][]byte{"说明.txt": []byte("saved")}, nil)
	cfg := webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true}
	d, err := newWebDAVDrive(cfg)
	if err != nil {
		t.Fatal(err)
	}
	u, err := d.User(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	a := New()
	a.store = &auth.Store{Dir: t.TempDir()}
	a.accounts = []savedAccount{savedFromClient(d, u)}
	a.saving = d
	a.persist(d)
	var file accountFile
	if err := a.store.Load(&file); err != nil {
		t.Fatal(err)
	}
	if file.Provider != webdavProvider || file.UK != u.UK || file.Name != davUser || file.WebDAV == nil || *file.WebDAV != cfg {
		t.Fatalf("saved %+v", file.savedAccount)
	}
	c, err := openSaved(file.savedAccount)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.(*webdavDrive); !ok {
		t.Fatalf("restored %T", c)
	}
}

func TestWebDAVRestore(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	mygo.App.SetPath(mygo.PathCache, t.TempDir())
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathCache, "") })
	url := startDAV(t, map[string][]byte{"说明.txt": []byte("restored")}, nil)
	cfg := webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true}
	d, err := newWebDAVDrive(cfg)
	if err != nil {
		t.Fatal(err)
	}
	u, err := d.User(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		t.Fatal(err)
	}
	store := &auth.Store{Dir: dir}
	if err := store.Save(accountFile{savedAccount: savedFromClient(d, u)}); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.store = store
	a.settings = settings{Manual: true}
	a.boot()
	tt := ui.NewTester(a.View, 1000, 700)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	t.Cleanup(a.onSignedOut)
	t.Cleanup(a.closePreview)
	waitFor(t, tt, "说明.txt")
	if !a.isWebDAV() || a.sess.user == nil || a.sess.user.UK != u.UK {
		t.Fatalf("restored session %+v", a.sess)
	}
	accounts := a.accountList()
	if len(accounts) != 1 || accounts[0].Provider != webdavProvider || accounts[0].WebDAV == nil || *accounts[0].WebDAV != cfg {
		t.Fatalf("accounts %+v", accounts)
	}
}

func TestWebDAVDownload(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), (5<<20)/16)
	url := startDAV(t, map[string][]byte{"大文件.bin": data}, nil)
	d, err := newWebDAVDrive(webdavConfig{URL: url, Username: davUser, Password: davPass, AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	u, err := d.User(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	a := New()
	a.fake = true
	a.signedIn(d, u, false)
	tt := ui.NewTester(a.View, 900, 600)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	t.Cleanup(a.onSignedOut)
	fdir := t.TempDir()
	a.settings.DownloadDir = fdir
	waitFor(t, tt, "大文件.bin")
	f := fileNamed(t, a, "/", "大文件.bin")
	a.download([]baidu.File{f})
	dest := filepath.Join(fdir, "大文件.bin")
	deadline := time.Now().Add(20 * time.Second)
	for {
		time.Sleep(20 * time.Millisecond)
		tt.Advance(50 * time.Millisecond)
		if b, err := os.ReadFile(dest); err == nil && bytes.Equal(b, data) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("download tasks %+v", a.transfers.tasks)
		}
	}
}
