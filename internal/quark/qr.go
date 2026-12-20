package quark

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/skip2/go-qrcode"
)

const cas = "https://uop.quark.cn/cas/ajax/"

type QRLogin struct {
	Image                 []byte
	client                *Client
	device, token, ticket string
	started               time.Time
}

type qrResult struct {
	apiStatus
	Data struct {
		Members struct {
			Token  string
			Ticket string `json:"service_ticket"`
		}
	}
}

func (q *QRLogin) query(ctx context.Context, method string) (qrResult, error) {
	params := url.Values{"client_id": {"386"}, "v": {"1.2"}, "request_id": {uuid.NewString()}, "ut": {q.device}, "uc_param_str": {"utprfr"}}
	if q.token != "" {
		params.Set("token", q.token)
	}
	var r qrResult
	err := q.client.api(ctx, cas+method, params, nil, &r)
	return r, err
}

func NewQRLogin(ctx context.Context) (*QRLogin, error) {
	return startQR(ctx, Open(baidu.Credentials{}))
}

func startQR(ctx context.Context, c *Client) (*QRLogin, error) {
	q := &QRLogin{client: c, device: uuid.NewString(), started: time.Now()}
	r, err := q.query(ctx, "getTokenForQrcodeLogin")
	if err != nil {
		return nil, err
	}
	q.token = r.Data.Members.Token
	if string(r.Status) != "2000000" || q.token == "" {
		return nil, errors.New("无法获取夸克二维码，请重试或使用 Cookie 登录")
	}
	params := url.Values{"token": {q.token}, "client_id": {"386"}, "sch": {"pckk@information_ch"}, "sve": {version}, "ssb": {"weblogin"}, "uc_param_str": {""}, "uc_biz_str": {"S:custom|OPT:SAREA@0|OPT:IMMERSIVE@1|OPT:BACK_BTN_STYLE@0"}}
	q.Image, err = qrcode.Encode("https://su.quark.cn/4_eMHBJ?"+params.Encode(), qrcode.Medium, 512)
	return q, err
}

func (q *QRLogin) Poll(ctx context.Context) (baidu.QRState, error) {
	select {
	case <-ctx.Done():
		return baidu.QRWaiting, ctx.Err()
	case <-time.After(2 * time.Second):
	}
	if time.Since(q.started) > 3*time.Minute {
		return baidu.QRExpired, nil
	}
	r, err := q.query(ctx, "getServiceTicketByQrcodeToken")
	if err != nil {
		return baidu.QRWaiting, err
	}
	if string(r.Status) == "50004002" {
		return baidu.QRExpired, nil
	}
	if string(r.Status) == "2000000" && r.Data.Members.Ticket != "" {
		q.ticket = r.Data.Members.Ticket
		return baidu.QRConfirmed, nil
	}
	return baidu.QRWaiting, nil
}

func (q *QRLogin) Finish(ctx context.Context) (baidu.Credentials, error) {
	if q.ticket == "" {
		return baidu.Credentials{}, errors.New("请先在夸克 App 确认登录")
	}
	if err := q.client.api(ctx, pan+"/desktop/account/login", url.Values{"st": {q.ticket}}, nil, &apiStatus{}); err != nil {
		return baidu.Credentials{}, err
	}
	return ParseCredentials(q.client.Credentials().Cookies)
}
