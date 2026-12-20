package quark

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestMembership(t *testing.T) {
	for member, want := range map[string]int{"NORMAL": 0, "VIP": 1, "SUPER_VIP": 2, "": -1, "other": -1, "error": -1} {
		c := Open(baidu.Credentials{})
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path == "/desktop/account/userinfo" {
				return reply(200, `{"uid":"abc"}`)
			}
			if member == "error" {
				return reply(500, "")
			}
			return reply(200, `{"data":{"member_type":"`+member+`"}}`)
		})
		u, err := c.User(t.Context())
		if err != nil || u.VIP != want {
			t.Errorf("member %q: %+v %v", member, u, err)
		}
	}
}

func TestSendSelfOnce(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/movie.mkv"] = "fid"
	f := baidu.File{FsID: key("fid"), Path: "/movie.mkv", Name: "movie.mkv"}
	var calls atomic.Int32
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/1/clouddrive/chat/conv/msg/batch_send":
			calls.Add(1)
			if !strings.Contains(string(b), `"conversation_type":3`) || !strings.Contains(string(b), `"fid":"fid"`) {
				t.Error("not sent to self")
			}
			return reply(200, `{"data":{"send_msg_map":{"a":{"conversation_id":9999999999999999,"send_result":{"code":0},"message":{"msg_id":"42"}}}}}`)
		case "/1/clouddrive/chat/conv/file/acquire_dl_token":
			if string(b) != `{"conversation_id":"9999999999999999","conversation_type":3,"msg_id":"42"}` {
				t.Error("wrong receipt")
			}
			return reply(200, `{"data":{"token":"temporary"}}`)
		case "/1/clouddrive/file/download":
			if string(b) != `{"fids":["fid"],"speedup_session":"","token":"temporary"}` {
				t.Error("wrong token")
			}
			return reply(200, `{"data":[{"download_url":"https://cdn.quark.cn/test"}]}`)
		}
		return reply(404, "")
	})
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			r, err := c.SendSelf(t.Context(), f)
			if err != nil {
				t.Error(err)
				return
			}
			u, err := c.SelfURL(t.Context(), r)
			if err != nil || u != "https://cdn.quark.cn/test" {
				t.Error("bad link", err)
			}
		})
	}
	wg.Wait()
	f.FsID++
	if _, err := c.SendSelf(t.Context(), f); err == nil {
		t.Error("accepted changed file")
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate send", calls.Load())
	}
}

func TestInterruptedSelfSend(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/a"] = "fid"
	var calls int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		return nil, context.Canceled
	})
	for range 2 {
		if _, err := c.SendSelf(t.Context(), baidu.File{FsID: key("fid"), Path: "/a", Name: "a"}); err == nil {
			t.Fatal("missing error")
		}
	}
	if calls != 1 {
		t.Fatal("retried ambiguous send")
	}
}

func TestSelfReceiptEnvelope(t *testing.T) {
	r, ok := selfReceipt([]byte(`{"message":"success","conversation_id":12,"msg_data":{"store_msg_id":"34"}}`), "fid")
	if !ok || r.Conversation != "12" || r.Message != "34" {
		t.Fatal(r, ok)
	}
	for _, bad := range []string{`{"conversation_type":2,"conversation_id":12,"msg_id":34}`, `{"send_result":{"code":1},"conversation_id":12,"msg_id":34}`, `{"msg_id":34}`} {
		if _, ok := selfReceipt([]byte(bad), "fid"); ok {
			t.Fatal("invalid receipt")
		}
	}
}
