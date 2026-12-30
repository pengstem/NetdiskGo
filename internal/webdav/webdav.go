// Package webdav is a read-only WebDAV client for browsing, downloading and
// reading byte ranges of files (RFC 4918). It never sends write requests.
package webdav

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Config describes how to reach one WebDAV server.
type Config struct {
	// URL is the server address, with an optional base path such as
	// https://cloud.example.com/remote.php/dav/files/alice/ or https://nas/dav.
	URL string
	// Root restricts the client to a folder inside the server, such as "/照片".
	// Empty or "/" means the server root.
	Root string
	// Username and Password are sent with HTTP Basic authentication. Leave both
	// empty for anonymous access.
	Username string
	Password string
	// AllowHTTP permits a plaintext http:// URL. It must be set explicitly.
	AllowHTTP bool
	// HTTPClient overrides the default client. TLS certificate verification is
	// never disabled by this package; nil uses the default transport.
	HTTPClient *http.Client
}

// Client is a read-only WebDAV client. It is safe for concurrent use.
type Client struct {
	base      *url.URL // scheme and host only
	mount     string   // decoded server path of Root, "/" at the server root
	username  string
	password  string
	allowHTTP bool
	http      *http.Client
	ifMatch   string
}

// Errors returned by the client. Callers can test them with errors.Is.
var (
	ErrChanged         = errors.New("webdav: 文件已变更，请刷新后重新下载")
	ErrUnauthorized    = errors.New("webdav: 认证失败 (401)")
	ErrForbidden       = errors.New("webdav: 没有权限 (403)")
	ErrNotFound        = errors.New("webdav: 路径不存在 (404)")
	ErrRangeIgnored    = errors.New("webdav: 服务器忽略 Range，只能顺序读取")
	ErrRangeMismatch   = errors.New("webdav: 206 响应的 Content-Range 与请求不匹配")
	ErrRangeOutOfRange = errors.New("webdav: 请求范围超出文件大小 (416)")
)

// HTTPError is an unexpected HTTP status from the server.
type HTTPError struct {
	Method string
	Path   string
	Status int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("webdav: %s %s 返回 %d", e.Method, e.Path, e.Status)
}

// Open validates cfg and returns a client. It performs no network requests.
func Open(cfg Config) (*Client, error) {
	raw := strings.TrimSpace(cfg.URL)
	if raw == "" {
		return nil, errors.New("webdav: 地址不能为空")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("webdav: 地址无效，请检查服务器地址")
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
	case "http":
		if !cfg.AllowHTTP {
			return nil, errors.New("webdav: 仅允许 HTTPS；如确认使用明文 HTTP，请显式允许")
		}
	default:
		return nil, errors.New("webdav: 地址必须以 https:// 或 http:// 开头")
	}
	if u.Hostname() == "" {
		return nil, errors.New("webdav: 地址缺少主机名")
	}
	if strings.Contains(cfg.Username, ":") || (cfg.Username == "" && cfg.Password != "") {
		return nil, errors.New("webdav: 请填写有效的用户名")
	}
	if u.User != nil {
		return nil, errors.New("webdav: 地址不能包含用户名或密码")
	}
	if u.RawQuery != "" || u.ForceQuery {
		return nil, errors.New("webdav: 地址不能包含查询参数")
	}
	if u.Fragment != "" {
		return nil, errors.New("webdav: 地址不能包含片段")
	}

	basePath := u.Path
	if basePath == "" {
		basePath = "/"
	}
	if err := validatePath(basePath, "地址路径"); err != nil {
		return nil, err
	}
	basePath = path.Clean(basePath)
	if basePath == "/" {
		basePath = ""
	}
	root, err := cleanRoot(cfg.Root)
	if err != nil {
		return nil, err
	}
	mount := joinPath(basePath, root)

	hc := cfg.HTTPClient
	if hc == nil {
		hc = defaultHTTPClient()
	}
	return &Client{
		base:      &url.URL{Scheme: scheme, Host: u.Host},
		mount:     mount,
		username:  cfg.Username,
		password:  cfg.Password,
		allowHTTP: cfg.AllowHTTP,
		http:      hc,
	}, nil
}

func defaultHTTPClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	tr.TLSHandshakeTimeout = 15 * time.Second
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{Transport: tr}
}

func validatePath(p, what string) error {
	if strings.ContainsRune(p, 0) {
		return fmt.Errorf("webdav: %s不能包含 NUL 字符", what)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return fmt.Errorf("webdav: %s不能包含 ..", what)
		}
	}
	return nil
}

func cleanRoot(root string) (string, error) {
	if root == "" {
		return "", nil
	}
	if !strings.HasPrefix(root, "/") {
		return "", errors.New("webdav: 根目录必须以 / 开头")
	}
	if err := validatePath(root, "根目录"); err != nil {
		return "", err
	}
	c := path.Clean(root)
	if c == "/" {
		return "", nil
	}
	return c, nil
}

func joinPath(base, root string) string {
	b := strings.Trim(base, "/")
	r := strings.Trim(root, "/")
	switch {
	case b == "" && r == "":
		return "/"
	case b == "":
		return "/" + r
	case r == "":
		return "/" + b
	default:
		return "/" + b + "/" + r
	}
}

// cleanVirtual normalizes a path relative to Root. All paths in the public API
// use this form: leading slash, slash separated, no trailing slash except "/".
func cleanVirtual(p string) (string, error) {
	if p == "" {
		return "/", nil
	}
	if !strings.HasPrefix(p, "/") {
		return "", errors.New("webdav: 路径必须以 / 开头")
	}
	if err := validatePath(p, "路径"); err != nil {
		return "", err
	}
	return path.Clean(p), nil
}

// urlFor builds the request URL of a normalized virtual path. Assigning Path
// lets net/url percent-encode each byte, including ?, #, %, spaces and UTF-8.
func (c *Client) urlFor(virtual string, collection bool) string {
	full := c.mount
	if virtual != "/" && virtual != "" {
		if full == "/" {
			full = virtual
		} else {
			full += virtual
		}
	}
	if collection && full != "/" {
		full += "/"
	}
	u := *c.base
	u.Path = full
	return u.String()
}

const maxRedirects = 5

func isRedirect(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

// do sends one request, following a few same-host redirects while keeping the
// method, body and credentials. It never sends credentials to another host or
// downgrades HTTPS to HTTP.
func (c *Client) do(ctx context.Context, method, target string, header http.Header, body []byte) (*http.Response, error) {
	client := *c.http
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	current := target
	for hop := 0; ; hop++ {
		var bodyReader io.Reader
		if body != nil {
			bodyReader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, current, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("webdav: 构造请求失败：%w", err)
		}
		for k, vs := range header {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
		if method == http.MethodGet && c.ifMatch != "" {
			req.Header.Set("If-Match", c.ifMatch)
		}
		if c.username != "" || c.password != "" {
			req.SetBasicAuth(c.username, c.password)
		}
		resp, err := client.Do(req)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return nil, fmt.Errorf("webdav: 请求失败：%w", err)
		}
		if !isRedirect(resp.StatusCode) {
			return resp, nil
		}
		loc := resp.Header.Get("Location")
		if loc == "" {
			resp.Body.Close()
			return nil, &HTTPError{Method: method, Path: req.URL.Path, Status: resp.StatusCode}
		}
		next, err := req.URL.Parse(loc)
		if err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("webdav: 重定向地址无效：%w", err)
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if hop >= maxRedirects {
			return nil, errors.New("webdav: 重定向次数过多")
		}
		if next.Scheme != "https" && next.Scheme != "http" {
			return nil, errors.New("webdav: 不支持的重定向地址")
		}
		if !strings.EqualFold(next.Host, req.URL.Host) {
			return nil, errors.New("webdav: 拒绝跨主机重定向")
		}
		if req.URL.Scheme == "https" && next.Scheme != "https" {
			return nil, errors.New("webdav: 拒绝降级为明文 HTTP 的重定向")
		}
		if next.Scheme == "http" && !c.allowHTTP {
			return nil, errors.New("webdav: 仅允许 HTTPS")
		}
		if next.User != nil {
			return nil, errors.New("webdav: 不支持带凭据的重定向地址")
		}
		current = next.String()
	}
}

func statusError(method, virtual string, resp *http.Response) error {
	switch resp.StatusCode {
	case http.StatusPreconditionFailed:
		return ErrChanged
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %s %s", ErrUnauthorized, method, virtual)
	case http.StatusForbidden:
		return fmt.Errorf("%w: %s %s", ErrForbidden, method, virtual)
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s %s", ErrNotFound, method, virtual)
	default:
		return &HTTPError{Method: method, Path: virtual, Status: resp.StatusCode}
	}
}
