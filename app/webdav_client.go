package app

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
	"github.com/pengstem/NetdiskGo/internal/webdav"
)

// webdavProvider is the provider name of a read-only WebDAV connection.
const webdavProvider = "webdav"

// webdavConfig is what one WebDAV connection is made of. It is stored in
// the encrypted session file beside the other accounts.
type webdavConfig struct {
	URL       string `json:"url"`
	Root      string `json:"root,omitempty"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	AllowHTTP bool   `json:"allow_http,omitempty"`
}

var errWebDAVReadOnly = errors.New("WebDAV 连接为只读，不能执行此操作")

// webdavError shows a WebDAV client error in words for the interface while
// still matching the package's errors with errors.Is.
type webdavError struct {
	err error
	msg string
}

func (e webdavError) Error() string { return e.msg }
func (e webdavError) Unwrap() error { return e.err }

func webdavErr(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.TrimPrefix(err.Error(), "webdav: ")
	switch {
	case errors.Is(err, webdav.ErrUnauthorized):
		msg = "认证失败 (401)：用户名或应用密码不正确"
	case errors.Is(err, webdav.ErrForbidden):
		msg = "没有权限访问该地址或根目录 (403)"
	case errors.Is(err, webdav.ErrNotFound):
		msg = "路径不存在 (404)"
	case errors.Is(err, webdav.ErrRangeIgnored):
		return remote.ErrRangeIgnored
	case errors.Is(err, webdav.ErrChanged):
		return remote.ErrFileChanged
	case errors.Is(err, webdav.ErrRangeMismatch):
		msg = "服务器返回的范围与请求不匹配，已拒绝数据"
	case errors.Is(err, webdav.ErrRangeOutOfRange):
		msg = "请求的范围超出文件大小 (416)"
	}
	return webdavError{err: err, msg: msg}
}

func isWebDAVUnauthorized(err error) bool {
	return errors.Is(err, webdav.ErrUnauthorized)
}

// webdavDrive is a diskClient over a read-only WebDAV server. Reading,
// listing and range requests work; every write operation refuses.
type webdavDrive struct {
	client *webdav.Client
	cfg    webdavConfig
	uk     int64
	name   string
	size   int64 // expected length of a particular read, or -1
	etag   string
}

var _ diskClient = (*webdavDrive)(nil)

func newWebDAVDrive(cfg webdavConfig) (*webdavDrive, error) {
	cfg.URL = strings.TrimSpace(cfg.URL)
	cfg.Root = strings.TrimSpace(cfg.Root)
	c, err := webdav.Open(webdav.Config{
		URL:       cfg.URL,
		Root:      cfg.Root,
		Username:  cfg.Username,
		Password:  cfg.Password,
		AllowHTTP: cfg.AllowHTTP,
	})
	if err != nil {
		return nil, webdavErr(err)
	}
	return &webdavDrive{
		client: c,
		size:   -1,
		cfg:    cfg,
		uk:     webdavUK(cfg),
		name:   webdavName(cfg),
	}, nil
}

// webdavUK gives a connection a stable positive account number of its own.
func webdavUK(cfg webdavConfig) int64 {
	return webdavID("webdav\x00" + strings.TrimRight(cfg.URL, "/") + "\x00" +
		strings.TrimRight(cfg.Root, "/") + "\x00" + cfg.Username)
}

func webdavName(cfg webdavConfig) string {
	if name := strings.TrimSpace(cfg.Username); name != "" {
		return name
	}
	if u, err := url.Parse(strings.TrimSpace(cfg.URL)); err == nil && u.Host != "" {
		return u.Host
	}
	return "WebDAV"
}

// The existing UI reserves zero and negative IDs for temporary entries.
func webdavID(p string) int64 {
	sum := sha256.Sum256([]byte(p))
	id := int64(binary.BigEndian.Uint64(sum[:8]) & (1<<63 - 1))
	if id == 0 {
		id = 1
	}
	return id
}

func (d *webdavDrive) address() string {
	if d.cfg.Root == "" || d.cfg.Root == "/" {
		return d.cfg.URL
	}
	return strings.TrimRight(d.cfg.URL, "/") + d.cfg.Root
}

func (d *webdavDrive) Credentials() baidu.Credentials {
	return baidu.Credentials{Provider: webdavProvider}
}

func (d *webdavDrive) OnChange(func()) {}

func (d *webdavDrive) User(ctx context.Context) (*baidu.User, error) {
	root, err := d.client.Stat(ctx, "/")
	if err != nil {
		return nil, webdavErr(err)
	}
	if !root.IsDir {
		return nil, errors.New("WebDAV 根目录必须是文件夹")
	}
	return &baidu.User{UK: d.uk, Name: d.name}, nil
}

func (d *webdavDrive) Quota(context.Context) (baidu.Quota, error) {
	return baidu.Quota{}, nil
}

func (d *webdavDrive) List(ctx context.Context, dir string, _ baidu.Order) ([]baidu.File, error) {
	entries, err := d.client.ReadDir(ctx, dir)
	if err != nil {
		return nil, webdavErr(err)
	}
	files := make([]baidu.File, 0, len(entries))
	for _, e := range entries {
		files = append(files, webdavFile(e))
	}
	return files, nil
}

func webdavFile(e webdav.Entry) baidu.File {
	f := baidu.File{
		FsID:  webdavID(e.Path),
		Path:  e.Path,
		Name:  path.Base(e.Path),
		ETag:  e.ETag,
		Size:  e.Size,
		IsDir: e.IsDir,
	}
	if !e.ModTime.IsZero() {
		f.Mtime = e.ModTime.Unix()
	}
	return f
}

// DownloadURL names the file; Fetch reads the bytes through the WebDAV
// client, which authenticates every request itself.
func (d *webdavDrive) DownloadURL(_ context.Context, p string) (string, error) {
	return p, nil
}

// ForFile binds the listing metadata to this read only. Refreshing the
// directory cannot change the validator of an in-flight or resumed task.
func (d webdavDrive) ForFile(size int64, etag string) remote.Source {
	d.size, d.etag = size, etag
	d.client = d.client.WithETag(etag)
	return &d
}

func (d *webdavDrive) Fetch(ctx context.Context, u string, off, n int64) (*http.Response, error) {
	var f *webdav.File
	var err error
	if off == 0 && n == 0 {
		f, err = d.client.Download(ctx, u)
	} else {
		f, err = d.client.OpenRange(ctx, u, off, n)
	}
	if err != nil {
		return nil, webdavErr(err)
	}
	if (d.size >= 0 && f.Size >= 0 && d.size != f.Size) ||
		(d.etag != "" && f.ETag != "" && d.etag != f.ETag) {
		f.Close()
		return nil, remote.ErrFileChanged
	}
	return f.Response, nil
}

func (d *webdavDrive) OpenWhole(ctx context.Context, path string) (io.ReadCloser, error) {
	resp, err := d.Fetch(ctx, path, 0, 0)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (d *webdavDrive) probeRange(ctx context.Context, f baidu.File) error {
	if f.Size <= 0 {
		return errors.New("文件为空或大小未知，请下载后播放")
	}
	resp, err := d.ForFile(f.Size, f.ETag).Fetch(ctx, f.Path, 0, 1)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// Read-only connection: operations that change the server refuse.
func (d *webdavDrive) Upload(context.Context, string, string, int, func(int64, int64), *baidu.UploadState, func(baidu.UploadState)) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) Receive(context.Context, string, remote.Relay) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) CreateShare(context.Context, []string, string, int) (string, error) {
	return "", errWebDAVReadOnly
}

func (d *webdavDrive) Shares(context.Context) ([]baidu.Share, error) {
	return nil, errWebDAVReadOnly
}

func (d *webdavDrive) SharePassword(context.Context, int64) (string, error) {
	return "", errWebDAVReadOnly
}

func (d *webdavDrive) CancelShares(context.Context, []int64) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) OpenShare(context.Context, string, string) (*baidu.Shared, error) {
	return nil, errWebDAVReadOnly
}

func (d *webdavDrive) Mkdir(context.Context, string) error { return errWebDAVReadOnly }

func (d *webdavDrive) Rename(context.Context, string, string) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) Relocate(context.Context, remote.Relocation, []string, []string, string) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) Delete(context.Context, []string) error { return errWebDAVReadOnly }

func (d *webdavDrive) RecycleList(context.Context) ([]baidu.Recycled, error) {
	return nil, errWebDAVReadOnly
}

func (d *webdavDrive) Restore(context.Context, []int64) error { return errWebDAVReadOnly }

func (d *webdavDrive) Purge(context.Context, []int64) error { return errWebDAVReadOnly }

func (d *webdavDrive) EmptyRecycle(context.Context) error { return errWebDAVReadOnly }

func (d *webdavDrive) Search(context.Context, string, string) ([]baidu.File, bool, error) {
	return nil, false, errWebDAVReadOnly
}

func (d *webdavDrive) AddOffline(context.Context, string, string) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) Offlines(context.Context) ([]baidu.Offline, error) {
	return nil, errWebDAVReadOnly
}

func (d *webdavDrive) CancelOffline(context.Context, int64) error {
	return errWebDAVReadOnly
}

func (d *webdavDrive) DeleteOffline(context.Context, int64) error {
	return errWebDAVReadOnly
}
