// Package baidu talks to Baidu Netdisk. It wraps BaiduPCS-Go's baidupcs
// package, building its client from cookies without its global config, and
// adds what the GUI needs that the library leaves out: listings with
// thumbnails, the user's profile, and links ready for range requests and
// mpv.
package baidu

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/netproxy"
	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
	"github.com/qjfoidnh/BaiduPCS-Go/pcsverbose"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

// AppID is the PCS app id the BaiduPCS-Go CLI uses by default.
const AppID = 266719

// UserAgent is what the netdisk's own client sends, which download links
// require.
var UserAgent = baidupcs.NetdiskUA

// ErrNotLoggedIn reports that the cookies no longer sign in.
var ErrNotLoggedIn = errors.New("登录已失效，请重新登录")

func init() {
	// The library logs to stderr when verbose; keep it quiet.
	pcsverbose.IsVerbose = false
}

// Credentials sign in to the netdisk.
type Credentials struct {
	Provider string `json:"provider,omitempty"`
	BDUSS    string `json:"bduss"`
	STOKEN   string `json:"stoken"`
	// Cookies is the whole cookie string of a browser or of the QR login,
	// which carries more than BDUSS and STOKEN; it may be empty.
	Cookies string `json:"cookies,omitempty"`
	UID     uint64 `json:"uid,omitempty"`
}

// cookieString returns every cookie of the credentials as one header, with
// BDUSS and STOKEN given priority.
func (cr Credentials) cookieString() string {
	m := parseCookies(cr.Cookies)
	var parts []string
	add := func(name, value string) {
		if value != "" {
			parts = append(parts, name+"="+value)
		}
	}
	add("BDUSS", cmp.Or(cr.BDUSS, m["BDUSS"]))
	add("STOKEN", cmp.Or(cr.STOKEN, m["STOKEN"]))
	delete(m, "BDUSS")
	delete(m, "STOKEN")
	for name, value := range m {
		add(name, value)
	}
	return strings.Join(parts, "; ")
}

// ParseCredentials reads what a user pastes: a browser's cookie header, a
// "BDUSS=…; STOKEN=…" pair, or a bare BDUSS.
func ParseCredentials(s string) (Credentials, error) {
	s = remote.CookieHeader(s)
	if s == "" {
		return Credentials{}, errors.New("请粘贴 Cookie 或 BDUSS")
	}
	if !strings.Contains(s, "=") {
		return Credentials{BDUSS: s}, nil
	}
	m := parseCookies(s)
	cr := Credentials{BDUSS: m["BDUSS"], STOKEN: m["STOKEN"]}
	if cr.BDUSS == "" {
		return Credentials{}, errors.New("没有找到 BDUSS")
	}
	if len(m) > 2 {
		cr.Cookies = s
	}
	return cr, nil
}

// parseCookies splits a cookie header into names and values.
func parseCookies(s string) map[string]string {
	m := map[string]string{}
	for part := range strings.SplitSeq(s, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || name == "" {
			continue
		}
		m[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	return m
}

// Client is a signed-in netdisk session. Its methods are safe from any
// goroutine.
type Client struct {
	mu    sync.Mutex
	token string   // bdstoken, once asked for
	hosts []string // download hosts, fastest first

	pcs     *baidupcs.BaiduPCS
	http    *http.Client
	content http.Client // same transport, manual cookies and no timeout on streaming bodies
	uidMu   sync.Mutex
	creds   Credentials // guarded by uidMu
	// onChange is told when creds change.
	onChange  atomic.Pointer[func()]
	verifier  atomic.Pointer[VerificationHandler]
	verifying atomic.Bool
	lastSMS   time.Time // guarded by mu
	// base is the netdisk's web API, a variable for tests.
	base string
}

// Open makes a client of the credentials. It does not check them: User
// does.
func Open(cr Credentials) *Client {
	pcs := baidupcs.NewPCSWithCookieStr(AppID, cr.cookieString())
	pcs.SetHTTPS(true)
	pcs.SetPanUserAgent(UserAgent)
	if cr.STOKEN != "" {
		pcs.SetStoken(cr.STOKEN)
	}
	if cr.UID != 0 {
		pcs.SetUID(cr.UID)
	}
	hc := pcs.GetClient()
	// The library makes its transport on first use and keeps it from then
	// on; make it, then put ours in its place.
	hc.SetKeepAlive(true)
	hc.Client.Transport = newTransport()
	return &Client{pcs: pcs, http: &hc.Client, content: http.Client{Transport: hc.Client.Transport}, creds: cr, base: panBase}
}

// newTransport is the session's transport, for the API and for content.
// It replaces the library's, which skips certificate checks, dials without
// the request's context or a timeout, and sends every connection to a
// host to the first address it resolved.
func newTransport() *http.Transport {
	d := &net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}
	return &http.Transport{
		Proxy:                 netproxy.Proxy,
		DialContext:           d.DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 25 * time.Second,
		ExpectContinueTimeout: time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   64,
	}
}

const panBase = "https://pan.baidu.com"
const diskHome = panBase + "/disk/home"

var panURL = &url.URL{Scheme: "https", Host: "pan.baidu.com", Path: "/"}

// OpenAt makes a client of a netdisk at base, a fake one in tests: its
// download links are base's /file.
func OpenAt(cr Credentials, base string) *Client {
	c := Open(cr)
	c.base = base
	return c
}

// fake reports whether the client talks to a pretend netdisk.
func (c *Client) fake() bool { return c.base != panBase }

// Credentials returns what the client signs in with now: with the uid
// once it is found, and with BDUSS and STOKEN as the netdisk last set them.
func (c *Client) Credentials() Credentials {
	c.uidMu.Lock()
	cr := c.creds
	c.uidMu.Unlock()
	if c.fake() {
		return cr
	}
	for _, ck := range c.http.Jar.Cookies(panURL) {
		switch ck.Name {
		case "BDUSS":
			cr.BDUSS = ck.Value
		case "STOKEN":
			cr.STOKEN = ck.Value
		}
	}
	return cr
}

// OnChange sets fn to be called, on any goroutine, when Credentials gain
// something worth keeping, such as the uid.
func (c *Client) OnChange(fn func()) { c.onChange.Store(&fn) }

func (c *Client) changed() {
	if fn := c.onChange.Load(); fn != nil {
		(*fn)()
	}
}

// PCS returns the library's client, for operations this package does not
// wrap.
func (c *Client) PCS() *baidupcs.BaiduPCS { return c.pcs }

// HTTP returns the session client used for the web API and PCS operations.
func (c *Client) HTTP() *http.Client { return c.http }

// panError is the error envelope of pan.baidu.com's API.
type panError struct {
	Errno   int    `json:"errno"`
	ErrMsg  string `json:"errmsg"`
	ShowMsg string `json:"show_msg"`
	// The PCS-style services (cloud_dl) answer with these instead.
	ErrorCode int    `json:"error_code"`
	ErrorMsg  string `json:"error_msg"`
}

// APIError is an error the netdisk answered with.
type APIError struct {
	Op    string
	Errno int
	Msg   string
	body  []byte // the whole answer, for what else it tells
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s失败：%s (%d)", e.Op, cmp.Or(e.Msg, errnoMessages[e.Errno], "未知错误"), e.Errno)
}

// IsNotFound reports whether the requested netdisk file or directory is missing.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.Errno == -9 || apiErr.Errno == 31066)
}

var errnoMessages = map[int]string{
	-6: "登录已失效", -4: "登录已失效", 111: "登录已失效",
	-7: "文件名不合法", -8: "已存在同名文件", -9: "文件不存在", 31066: "文件不存在",
	-10: "网盘空间不足", -32: "网盘空间不足", -21: "分享已失效",
	2: "参数错误", 12: "部分文件操作失败", 105: "链接格式错误",
	132: "需要安全验证，请在百度网盘网页版或 App 中完成后重试",
	-62: "需要验证码，请稍后再试", -70: "需要验证码，请稍后再试",
}

// API responses embed panError to decode the result and errno in one pass.
type response interface{ envelope() *panError }

func (e *panError) envelope() *panError { return e }

func (c *Client) getJSON(ctx context.Context, op, path string, q url.Values, v response) error {
	return c.doJSONFrom(ctx, op, path, diskHome, q, nil, v)
}

func (c *Client) postForm(ctx context.Context, op, path string, q, form url.Values, v response) error {
	return c.doJSONFrom(ctx, op, path, diskHome, q, form, v)
}

// doJSONFrom issues a GET, or a POST for non-nil forms, from the given page.
func (c *Client) doJSONFrom(ctx context.Context, op, path, referer string, q, form url.Values, v response) error {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	method := http.MethodGet
	var body io.Reader
	if form != nil {
		method = http.MethodPost
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Referer", referer)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	hc := c.http
	if path == "/api/authwidget" {
		// Do not forward a code in a 307/308 redirect.
		hc = &http.Client{Transport: c.http.Transport, Jar: c.http.Jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("%s失败：%w", op, err)
	}
	defer resp.Body.Close()
	if path == "/api/authwidget" && resp.StatusCode != http.StatusOK {
		return ErrSMSNetwork
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("%s失败：%w", op, err)
	}
	if v == nil {
		v = &panError{}
	}
	err = json.Unmarshal(data, v)
	pe := v.envelope()
	if err != nil {
		// Error replies may have a different payload shape. Preserve the API error.
		pe = &panError{}
		if json.Unmarshal(data, pe) != nil {
			return fmt.Errorf("%s失败：服务器返回 %s", op, resp.Status)
		}
	}
	if pe.Errno == 0 && pe.ErrorCode != 0 {
		pe.Errno, pe.ShowMsg = pe.ErrorCode, pe.ErrorMsg
	}
	// A proxy error or a redirected response cannot authorize a retry.
	if pe.Errno == 132 && (resp.StatusCode != http.StatusOK || resp.Request != nil && resp.Request.URL.String() != u) {
		return ErrVerificationRequired
	}
	switch pe.Errno {
	case -6, -4, 111:
		return ErrNotLoggedIn
	case 0:
		if err != nil {
			return fmt.Errorf("%s失败：%w", op, err)
		}
		return nil
	default:
		return &APIError{Op: op, Errno: pe.Errno, Msg: cmp.Or(pe.ShowMsg, pe.ErrMsg), body: data}
	}
}

// timeout gives a context a deadline for one API call.
func timeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 30*time.Second)
}
