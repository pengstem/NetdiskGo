package baidu

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	ErrVerificationRequired = errors.New("百度要求安全验证，请在百度网盘官方客户端完成验证")
	ErrVerificationCanceled = errors.New("已取消百度安全验证")
	ErrVerificationTimeout  = errors.New("百度安全验证已超时，请重新发起操作")
	ErrVerificationBusy     = errors.New("已有百度安全验证正在进行，请先处理 NetdiskGo 中的验证窗口")
	ErrSMSUnavailable       = errors.New("百度未提供可用的短信验证方式，请到官方客户端验证")
	ErrSMSSend              = errors.New("发送验证码失败，请稍后重试")
	ErrSMSCode              = errors.New("验证码不正确或已过期，请重新输入")
	ErrSMSNetwork           = errors.New("无法连接百度验证服务，请检查网络")
)

type sourceKey struct{}

// ForMCP identifies the source in the trusted desktop prompt. No client-provided
// string, phone number or code is passed through the tool protocol.
func ForMCP(ctx context.Context) context.Context { return context.WithValue(ctx, sourceKey{}, true) }

type VerificationHandler func(context.Context, *Verification) error

func (c *Client) OnVerification(h VerificationHandler) { c.verifier.Store(&h) }
func (c *Client) Verifying() bool                      { return c.verifying.Load() }

// Verification exists only for the lifetime of one rejected request.
type Verification struct {
	Operation, Phone string
	MCP              bool
	client           *Client
	fields           url.Values
	mu               sync.Mutex
	sent, confirmed  bool
}

func (c *Client) checkedPost(ctx context.Context, op, endpoint, referer string, q, form url.Values, out response) error {
	send := func() error {
		req, cancel := timeout(ctx)
		defer cancel()
		return c.doJSONFrom(req, op, endpoint, referer, q, form, out)
	}
	err := send()
	var api *APIError
	if !errors.As(err, &api) || api.Errno != 132 {
		return err
	}
	h := c.verifier.Load()
	var reply struct {
		Widget struct {
			Template  string `json:"safetpl"`
			Random    string `json:"saferand"`
			Signature string `json:"safesign"`
		} `json:"authwidget"`
	}
	if h == nil || *h == nil || json.Unmarshal(api.body, &reply) != nil {
		return ErrVerificationRequired
	}
	w := reply.Widget
	if w.Template == "" || w.Random == "" || w.Signature == "" {
		return ErrVerificationRequired
	}
	if !c.verifying.CompareAndSwap(false, true) {
		return ErrVerificationBusy
	}
	defer c.verifying.Store(false)
	check := &Verification{
		Operation: op, MCP: ctx.Value(sourceKey{}) == true, client: c,
		fields: url.Values{"safetpl": {w.Template}, "saferand": {w.Random}, "safesign": {w.Signature}},
	}
	challenge, stop := context.WithTimeout(ctx, 2*time.Minute)
	defer stop()
	if err = check.load(challenge); err == nil {
		err = (*h)(challenge, check)
	}
	if ctx.Err() == context.Canceled {
		return context.Canceled
	}
	if challenge.Err() != nil {
		return ErrVerificationTimeout
	}
	if err != nil {
		return err
	}
	check.mu.Lock()
	confirmed := check.confirmed
	check.mu.Unlock()
	if !confirmed {
		return ErrVerificationCanceled
	}
	// Only an explicit rejection can be retried. Never replay an ambiguous
	// response, a whole batch, or a second challenge.
	if out != nil {
		*out.envelope() = panError{}
	}
	err = send()
	if errors.As(err, &api) && api.Errno == 132 {
		return ErrVerificationRequired
	}
	return err
}

// A malformed response must never be treated as a successful code check.
func (r *authReply) UnmarshalJSON(b []byte) error {
	type plain authReply
	var a struct {
		*plain
		Status *int `json:"errno"`
	}
	a.plain = (*plain)(r)
	if err := json.Unmarshal(b, &a); err != nil || a.Status == nil {
		return ErrSMSNetwork
	}
	r.Errno = *a.Status
	return nil
}

type authReply struct {
	panError
	Data struct {
		Supported []string    `json:"support_type"`
		SMS       string      `json:"sms"`
		NeedBind  json.Number `json:"sms_needbind"`
	} `json:"data"`
}

func (v *Verification) request(ctx context.Context, method string, extra url.Values) (*authReply, error) {
	for k, a := range v.fields {
		extra[k] = a
	}
	ctx, cancel := timeout(ctx)
	defer cancel()
	var reply authReply
	err := v.client.postForm(ctx, "百度安全验证", "/api/authwidget", url.Values{"method": {method}}, extra, &reply)
	if err == nil {
		return &reply, nil
	}
	if errors.Is(err, ErrNotLoggedIn) {
		return nil, ErrNotLoggedIn
	}
	var api *APIError
	if !errors.As(err, &api) {
		return nil, ErrSMSNetwork
	}
	switch method {
	case "send":
		return nil, ErrSMSSend
	case "check":
		return nil, ErrSMSCode
	default:
		return nil, ErrSMSUnavailable
	}
}

func (v *Verification) load(ctx context.Context) error {
	r, err := v.request(ctx, "get", url.Values{})
	if err != nil {
		return err
	}
	d := r.Data
	if !slices.Contains(d.Supported, "sms") || d.SMS == "" || d.NeedBind != "" && d.NeedBind != "0" {
		return ErrSMSUnavailable
	}
	v.Phone = "绑定手机"
	if strings.Contains(d.SMS, "*") && len(d.SMS) <= 32 {
		v.Phone = d.SMS
	}
	return nil
}

func (v *Verification) Send(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if v.confirmed {
		return ErrVerificationCanceled
	}
	if !v.client.smsAllowed() {
		return errors.New("请等待 60 秒后再发送验证码")
	}
	_, err := v.request(ctx, "send", url.Values{"type": {"sms"}})
	if err == nil {
		v.sent = true
	}
	return err
}

func (c *Client) smsAllowed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.lastSMS) < time.Minute {
		return false
	}
	c.lastSMS = time.Now()
	return true
}

func ValidSMS(code string) bool { return len(code) == 6 && strings.Trim(code, "0123456789") == "" }

func (v *Verification) Confirm(ctx context.Context, code string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.confirmed || !v.sent || !ValidSMS(code) {
		return ErrSMSCode
	}
	_, err := v.request(ctx, "check", url.Values{"vcode": {code}})
	v.confirmed = err == nil
	return err
}

func (v *Verification) ResendSeconds() int {
	c := v.client
	c.mu.Lock()
	defer c.mu.Unlock()
	return max(0, int((time.Minute-time.Since(c.lastSMS)+time.Second-1)/time.Second))
}
