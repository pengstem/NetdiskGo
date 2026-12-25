package quark

import (
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

func TestAccountAndCookieRotation(t *testing.T) {
	if _, err := ParseCredentials("BDUSS=baidu"); err == nil {
		t.Fatal("accepted foreign cookie")
	}
	cr, err := ParseCredentials("Cookie: __puus=old; __uid=42")
	if err != nil {
		t.Fatal(err)
	}
	c := Open(cr)
	var saved baidu.Credentials
	c.OnChange(func() { saved = c.Credentials() })
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/desktop/account/userinfo":
			resp, _ := reply(200, `{"code":"OK","data":{"uid":"42","nickname":"测试","avatarUri":"http://image.quark.cn/test.jpg"}}`)
			resp.Header.Set("Set-Cookie", "__puus=new; Path=/; Secure")
			return resp, nil
		case "/1/clouddrive/member":
			if !strings.Contains(r.Header.Get("Cookie"), "__puus=new") {
				t.Error("stale cookie")
			}
			return reply(200, `{"data":{"total_capacity":123,"use_capacity":100}}`)
		default:
			return reply(200, `{"code":"AUTH_ERROR:50052"}`)
		}
	})
	u, err := c.User(t.Context())
	if err != nil || u.Avatar != "https://image.quark.cn/test.jpg" || u.Name != "测试" || u.UK >= 0 || saved.Provider != Provider || strings.Contains(saved.Cookies, "old") {
		t.Fatalf("user or rotation failed: %v", err)
	}
	quota, err := c.Quota(t.Context())
	if err != nil || quota.Total != 123 || quota.Used != 100 {
		t.Fatalf("quota: %v %v", quota, err)
	}
	if _, err := c.List(t.Context(), "/", baidu.Order{}); !errors.Is(err, baidu.ErrNotLoggedIn) {
		t.Fatal(err)
	}
}

func TestRangeConnections(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Connection", r.RemoteAddr)
		w.Header().Set("Content-Range", "bytes "+strings.TrimPrefix(r.Header.Get("Range"), "bytes=")+"/8")
		w.WriteHeader(http.StatusPartialContent)
		io.WriteString(w, "x")
	}))
	server.EnableHTTP2 = true
	server.TLS = &tls.Config{NextProtos: []string{"h2", "http/1.1"}}
	server.StartTLS()
	defer server.Close()

	c := Open(baidu.Credentials{})
	defer c.content.CloseIdleConnections()
	tr := c.content.Transport.(*http.Transport)
	tr.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	if c.http.Transport != nil {
		t.Fatal("API and uploads should still use the default transport")
	}

	// Leave bodies unread until every range has a connection. A second
	// batch should reuse all four, even though Go only keeps two by default.
	seen := map[string]bool{}
	for batch := range 2 {
		var responses []*http.Response
		for i := range 4 {
			r, err := c.Fetch(t.Context(), server.URL, int64(batch*4+i), 1)
			if err != nil {
				t.Fatal(err)
			}
			if r.Proto != "HTTP/1.1" {
				r.Body.Close()
				t.Fatalf("range used %s", r.Proto)
			}
			seen[r.Header.Get("X-Connection")] = true
			responses = append(responses, r)
		}
		for _, r := range responses {
			_, err := io.Copy(io.Discard, r.Body)
			r.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		if len(seen) != 4 {
			t.Fatalf("after batch %d used %d connections, want 4", batch+1, len(seen))
		}
	}
}

func TestNestedPreviewRefresh(t *testing.T) {
	c := Open(baidu.Credentials{Provider: Provider, Cookies: "__puus=test"})
	c.ids["/文件"], c.ids["/文件/子目录/旧文件"] = "replaced", "stale"
	c.ids["/文"], c.ids["/文/旧文件"] = "removed", "stale"
	downloads := 0
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/1/clouddrive/file/search":
			return reply(200, `{"data":{"list":[{"fid":"abc","pdir_fid":"opaque","file_name":"Test.txt","file_type":1,"size":4,"updated_at":4000}]}}`)
		case "/1/clouddrive/file/sort":
			switch q.Get("pdir_fid") + ":" + q.Get("_page") {
			case "0:1":
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"other","file_name":"文件","file_type":1}]}}`)
			case "0:2":
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"opaque","file_name":"文档","dir":true}]}}`)
			case "opaque:1":
				return reply(200, `{"metadata":{"_total":1},"data":{"list":[{"fid":"abc","file_name":"Test.txt","file_type":1,"size":4,"updated_at":4000}]}}`)
			}
		case "/1/clouddrive/file/download":
			b, _ := io.ReadAll(r.Body)
			if r.Method != "POST" || string(b) != `{"fids":["abc"]}` {
				t.Error("wrong download request")
			}
			downloads++
			if downloads == 1 {
				return reply(200, `{"data":[{"download_url":"https://cdn.quark.cn/stale"}]}`)
			}
			return reply(200, `{"data":{"list":[{"download_url":"https://cdn.example.org/fresh"}]}}`)
		case "/stale":
			return reply(403, "")
		case "/fresh":
			if r.Header.Get("Range") != "bytes=0-3" || r.Header.Get("Cookie") != "" {
				t.Error("range or cookie isolation failed")
			}
			resp, _ := reply(206, "demo")
			resp.Header.Set("Content-Range", "bytes 0-3/4")
			return resp, nil
		}
		t.Errorf("unexpected request %s", r.URL.Path)
		return reply(404, "")
	})
	c.content.Transport = c.http.Transport
	b, err := remote.ReadAll(t.Context(), c, baidu.Expired, "/文档/Test.txt", 4, 4, nil)
	if err != nil || string(b) != "demo" || downloads != 2 {
		t.Fatalf("preview: %v %q", err, b)
	}
	if c.ids["/文件"] != "other" || c.ids["/文档"] != "opaque" || c.ids["/文件/子目录/旧文件"] != "" || c.ids["/文/旧文件"] != "" {
		t.Fatal("stale cache", c.ids)
	}
	files, more, err := c.Search(t.Context(), "/文档", "test")
	if err != nil || more || len(files) != 1 || files[0].FsID <= 0 || files[0].Mtime != 4 || files[0].Path != "/文档/Test.txt" {
		t.Fatalf("search: %v %v", files, err)
	}
}

func TestQRExchange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := Open(baidu.Credentials{})
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/cas/ajax/getTokenForQrcodeLogin":
				return reply(200, `{"status":2000000,"data":{"members":{"token":"scan"}}}`)
			case "/cas/ajax/getServiceTicketByQrcodeToken":
				if r.URL.Query().Get("token") != "scan" {
					t.Error("missing token")
				}
				return reply(200, `{"status":2000000,"data":{"members":{"service_ticket":"ticket"}}}`)
			case "/desktop/account/login":
				if r.URL.Query().Get("st") != "ticket" {
					t.Error("missing ticket")
				}
				resp, _ := reply(200, `{"code":"OK","success":true}`)
				resp.Header.Set("Set-Cookie", "__puus=login; Secure")
				return resp, nil
			}
			return reply(404, "")
		})
		q, err := startQR(t.Context(), c)
		if err != nil || len(q.Image) == 0 {
			t.Fatal(err)
		}
		if st, err := q.Poll(t.Context()); err != nil || st != baidu.QRConfirmed {
			t.Fatal(st, err)
		}
		cr, err := q.Finish(t.Context())
		if err != nil || cr.Provider != Provider || cr.Cookies != "__puus=login" {
			t.Fatal("exchange failed", err)
		}
	})
}

func TestPlaylistSelection(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/video.mp4"] = "opaque"
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/1/clouddrive/file/v2/play" {
			t.Error("unexpected endpoint")
		}
		return reply(200, `{"data":{"video_list":[
 {"resolution":"low","accessable":true,"video_info":{"url":"https://play.quark.cn/low","format":"m3u8"}},
 {"resolution":"super","accessable":false,"video_info":{"url":"https://play.quark.cn/super","format":"m3u8"}},
 {"resolution":"high","accessable":true,"video_info":{"url":"https://play.quark.cn/high","format":"m3u8"}}]}}`)
	})
	if got, err := c.Video(t.Context(), "/video.mp4", ""); err != nil || got.URL != "https://play.quark.cn/high" {
		t.Fatal(got, err)
	}
}

func TestQuarkChecksRangeBeforeWriting(t *testing.T) {
	c := Open(baidu.Credentials{})
	for _, tc := range []struct {
		status       int
		contentRange string
		offset       int64
		ok           bool
	}{
		{200, "", 0, true},
		{200, "", 4, false},
		{206, "bytes 0-3/8", 4, false},
		{206, "bytes 4-7/8", 4, true},
		{206, "bytes 4-6/8", 4, false},
	} {
		c.content.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
			resp, _ := reply(tc.status, "demo")
			resp.ContentLength = 4
			resp.Header.Set("Content-Range", tc.contentRange)
			return resp, nil
		})
		resp, err := c.Fetch(t.Context(), "https://cdn.quark.cn/file", tc.offset, 4)
		if resp != nil {
			resp.Body.Close()
		}
		if (err == nil) != tc.ok {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
