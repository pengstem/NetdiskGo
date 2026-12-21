package baidu

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/netproxy"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

// QRState is where a QR login is.
type QRState int

const (
	QRWaiting   QRState = iota // shown, not scanned yet
	QRScanned                  // scanned, waiting for the phone to confirm
	QRConfirmed                // confirmed: call Finish
	QRExpired                  // the code is no longer valid: make another
)

const browserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36"

// passport is Baidu's sign-in host, a variable for tests.
var passport = "https://passport.baidu.com"

// QRLogin keeps the same three-minute lifetime across providers. Baidu
// long-polls, while Quark needs a delay between requests.
type QRLogin struct {
	Image    []byte
	started  time.Time
	interval time.Duration
	check    func(context.Context) (QRState, error)
	finish   func(context.Context) (Credentials, error)
}

func NewQRSession(interval time.Duration, check func(context.Context) (QRState, error), finish func(context.Context) (Credentials, error)) *QRLogin {
	return &QRLogin{started: time.Now(), interval: interval, check: check, finish: finish}
}

func (q *QRLogin) Finish(ctx context.Context) (Credentials, error) { return q.finish(ctx) }

func (q *QRLogin) Poll(ctx context.Context) (QRState, error) {
	if q.interval > 0 {
		if err := remote.Wait(ctx, q.interval); err != nil {
			return QRWaiting, err
		}
	}
	if time.Since(q.started) > 3*time.Minute {
		return QRExpired, nil
	}
	return q.check(ctx)
}

type passportLogin struct {
	hc           *http.Client
	gid, sign, v string
}

func (q *passportLogin) channel(ctx context.Context, path string, params url.Values) ([]byte, error) {
	now := millis()
	params.Set("gid", q.gid)
	params.Set("tpl", "netdisk")
	params.Set("apiver", "v3")
	params.Set("tt", now)
	params.Set("_", now)
	body, err := q.get(ctx, passport+path+"?"+params.Encode())
	return jsonp(body), err
}

// NewQRLogin asks Baidu for a QR code to show.
func NewQRLogin(ctx context.Context) (*QRLogin, error) {
	jar, _ := cookiejar.New(nil)
	q := &passportLogin{hc: &http.Client{Jar: jar, Transport: netproxy.Transport(), Timeout: 45 * time.Second}, gid: newGID()}
	login := NewQRSession(0, q.poll, q.finish)
	body, err := q.channel(ctx, "/v2/api/getqrcode", url.Values{"lp": {"pc"}, "qrloginfrom": {"pc"}})
	if err != nil {
		return nil, err
	}
	var res struct{ ImgURL, Sign string }
	if json.Unmarshal(body, &res) != nil || res.Sign == "" {
		return nil, errors.New("获取二维码失败")
	}
	q.sign = res.Sign
	img := res.ImgURL
	if !strings.HasPrefix(img, "http") {
		img = "https://" + strings.TrimPrefix(img, "//")
	}
	login.Image, err = q.get(ctx, img)
	if err != nil {
		return nil, fmt.Errorf("获取二维码失败：%w", err)
	}
	return login, nil
}

func (q *passportLogin) poll(ctx context.Context) (QRState, error) {
	body, err := q.channel(ctx, "/channel/unicast", url.Values{"channel_id": {q.sign}, "callback": {""}})
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) && ue.Timeout() {
			return QRWaiting, nil
		}
		return QRWaiting, err
	}
	var res struct {
		Errno    int
		ChannelV string `json:"channel_v"`
	}
	if json.Unmarshal(body, &res) != nil || res.Errno == 1 {
		return QRWaiting, nil
	}
	if res.Errno != 0 {
		return QRExpired, nil
	}
	var cv struct {
		Status int
		V      string
	}
	if json.Unmarshal([]byte(res.ChannelV), &cv) != nil {
		return QRWaiting, nil
	}
	switch {
	case cv.Status == 0 && cv.V != "":
		q.v = cv.V
		return QRConfirmed, nil
	case cv.Status == 1:
		return QRScanned, nil
	case cv.Status == 2: // cancelled on the phone
		return QRExpired, nil
	}
	return QRWaiting, nil
}

func (q *passportLogin) finish(ctx context.Context) (Credentials, error) {
	if q.v == "" {
		return Credentials{}, errors.New("二维码尚未确认")
	}
	now := millis()
	params := url.Values{
		"v": {now}, "bduss": {q.v}, "u": {diskHome}, "loginVersion": {"v4"}, "qrcode": {"1"},
		"tpl": {"netdisk"}, "apiver": {"v3"}, "tt": {now}, "traceid": {""}, "callback": {""},
	}
	if _, err := q.get(ctx, passport+"/v3/login/main/qrbdusslogin?"+params.Encode()); err != nil {
		return Credentials{}, fmt.Errorf("登录失败：%w", err)
	}
	// The netdisk's STOKEN comes from passport's auth redirect to it.
	auth := url.Values{"return_type": {"5"}, "tpl": {"netdisk"}, "u": {diskHome}}
	if _, err := q.get(ctx, passport+"/v3/login/api/auth/?"+auth.Encode()); err != nil {
		return Credentials{}, fmt.Errorf("获取 STOKEN 失败：%w", err)
	}
	header := cookieHeader(q.hc.Jar.Cookies(panURL))
	cr, err := ParseCredentials(header)
	if err != nil || cr.BDUSS == "" {
		return Credentials{}, errors.New("登录失败：没有拿到 BDUSS")
	}
	if cr.STOKEN == "" {
		return Credentials{}, errors.New("登录失败：没有拿到网盘的 STOKEN，请改用 Cookie 登录")
	}
	cr.Cookies = header
	return cr, nil
}

func (q *passportLogin) get(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Referer", panBase+"/")
	resp, err := q.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

// jsonp returns the JSON object inside a JSONP or parenthesized body.
func jsonp(b []byte) []byte {
	i, j := bytes.IndexByte(b, '{'), bytes.LastIndexByte(b, '}')
	if i < 0 || j < i {
		return b
	}
	return b[i : j+1]
}

func millis() string { return strconv.FormatInt(time.Now().UnixMilli(), 10) }

// newGID makes the random id the sign-in page gives itself.
func newGID() string {
	var b [16]byte
	rand.Read(b[:])
	h := fmt.Sprintf("%X", b[:])
	return h[0:7] + "-" + h[7:11] + "-4" + h[12:15] + "-" + h[15:19] + "-" + h[19:31]
}
