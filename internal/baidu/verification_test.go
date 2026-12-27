package baidu

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestVerificationRetryBoundaries(t *testing.T) {
	const challenge = `{"errno":132,"authwidget":{"safetpl":"pan","saferand":"random","safesign":"signature"}}`
	for _, tc := range []struct {
		name   string
		want   error
		writes int32
	}{
		{"no handler", ErrVerificationRequired, 1},
		{"proxy error", ErrVerificationRequired, 1},
		{"unsupported", ErrSMSUnavailable, 1},
		{"not confirmed", ErrVerificationCanceled, 1},
		{"canceled", context.Canceled, 1},
		{"missing status", ErrSMSNetwork, 1},
		{"redirect", ErrSMSNetwork, 1},
		{"second challenge", ErrVerificationRequired, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var writes atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/recycle/delete":
					writes.Add(1)
					if tc.name == "proxy error" {
						w.WriteHeader(http.StatusBadGateway)
					}
					io.WriteString(w, challenge)
				case "/api/authwidget":
					switch r.URL.Query().Get("method") {
					case "get":
						if tc.name == "unsupported" {
							io.WriteString(w, `{"errno":0,"data":{"support_type":["email"]}}`)
							return
						}
						io.WriteString(w, `{"errno":0,"data":{"support_type":["sms"],"sms":"13812345678"}}`)
					case "send":
						io.WriteString(w, `{"errno":0}`)
					case "check":
						switch tc.name {
						case "redirect":
							http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
						case "missing status":
							io.WriteString(w, `{"data":{}}`)
						default:
							io.WriteString(w, `{"errno":0}`)
						}
					default:
						t.Error("unexpected verification method")
					}
				default:
					t.Errorf("unexpected request to %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			c := OpenAt(Credentials{BDUSS: "x"}, srv.URL)
			c.token = "token"
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.name != "no handler" {
				c.OnVerification(func(ctx context.Context, v *Verification) error {
					if v.Phone != "绑定手机" || !c.Verifying() {
						t.Fatal("unexpected prompt state")
					}
					if tc.name == "not confirmed" {
						return nil
					}
					if err := v.Send(ctx); err != nil {
						return err
					}
					if v.ResendSeconds() <= 0 || v.Send(ctx) == nil {
						t.Fatal("missing SMS cooldown")
					}
					if err := v.Confirm(ctx, "123456"); err != nil {
						return err
					}
					if tc.name == "canceled" {
						cancel()
					}
					return nil
				})
			}
			err := c.Purge(ctx, []int64{1})
			if !errors.Is(err, tc.want) || writes.Load() != tc.writes || c.Verifying() {
				t.Fatalf("err=%v writes=%d pending=%t", err, writes.Load(), c.Verifying())
			}
		})
	}
}
