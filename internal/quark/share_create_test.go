package quark

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestCreatePrivateShare(t *testing.T) {
	for days, expiry := range map[int]int{1: 2, 7: 3, 30: 4, 0: 1} {
		c := Open(baidu.Credentials{})
		c.ids["/A.txt"], c.ids["/B"] = "file", "folder"
		var posts int
		c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Path {
			case "/1/clouddrive/share":
				posts++
				var b struct {
					FIDs            []string `json:"fid_list"`
					Passcode, Title string
					URLType         int `json:"url_type"`
					Expiry          int `json:"expired_type"`
				}
				if err := json.NewDecoder(req.Body).Decode(&b); err != nil || req.Method != "POST" || !slices.Equal(b.FIDs, []string{"file", "folder"}) || b.Title != "A.txt 等 2 项" || b.Passcode != "aB42" || b.Expiry != expiry || b.URLType != 2 {
					t.Fatalf("bad share creation payload: %+v %v", b, err)
				}
				return reply(200, `{"data":{"task_id":"job"}}`)
			case "/1/clouddrive/task":
				q := req.URL.Query()
				if q.Get("task_id") != "job" {
					t.Fatal("missing task")
				}
				if days == 7 && q.Get("retry_index") == "0" {
					return reply(200, `{"data":{"status":1}}`)
				}
				return reply(200, `{"data":{"status":2,"share_id":"opaque-id"}}`)
			case "/1/clouddrive/share/password":
				body, _ := io.ReadAll(req.Body)
				if string(body) != `{"share_id":"opaque-id"}` {
					t.Fatal("wrong id")
				}
				return reply(200, `{"data":{"url_type":2,"passcode":"aB42","share_url":"https://pan.quark.cn/s/abc?pwd=aB42"}}`)
			}
			t.Fatalf("unexpected request path %q", req.URL.Path)
			return nil, nil
		})
		link, err := c.CreateShare(t.Context(), []string{"/A.txt", "/B"}, "aB42", days)
		if err != nil || link != "https://pan.quark.cn/s/abc" || posts != 1 {
			t.Fatal(link, err, posts)
		}
	}
}

func TestShareMissingConfirmation(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/A"] = "file"
	var posts int
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/1/clouddrive/share" {
			posts++
			return reply(200, `{"data":{"share_id":"opaque-id"}}`)
		}
		return reply(200, `{"data":{"share_url":"https://pan.quark.cn/s/abc","url_type":1}}`)
	})
	for _, v := range []struct {
		code string
		days int
	}{{"abc", 1}, {"abcd", 2}, {"aB42", 7}} {
		if link, err := c.CreateShare(t.Context(), []string{"/A"}, v.code, v.days); err == nil || link != "" {
			t.Fatal("returned unverified link")
		}
	}
	if posts != 1 {
		t.Fatal(posts)
	}
}

func TestManageOwnShares(t *testing.T) {
	c := Open(baidu.Credentials{})
	var deletes int
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/1/clouddrive/share/mypage/detail":
			if req.Method != "GET" || req.URL.Query().Get("_fetch_total") != "1" {
				t.Fatal("invalid list request")
			}
			if req.URL.Query().Get("_page") == "1" {
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"share_id":"id1","title":"文件.txt","share_url":"https://pan.quark.cn/s/abc?pwd=1234","created_at":10000,"click_pv":123,"expired_type":1,"expired_at":3600000000}]}}`)
			}
			return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"share_id":"id2","pwd_id":"xyz","first_file":{"file_name":"文件夹"},"expired_type":3,"expired_at":42000}]}}`)
		case "/1/clouddrive/share/password":
			body, _ := io.ReadAll(req.Body)
			if string(body) != `{"share_id":"id1"}` {
				t.Fatal("wrong ID")
			}
			return reply(200, `{"data":{"url_type":2,"passcode":"1234"}}`)
		case "/1/clouddrive/share/delete":
			deletes++
			body, _ := io.ReadAll(req.Body)
			if req.Method != "POST" || string(body) != `{"share_ids":["id1","id2"]}` {
				t.Fatal("incorrect deletion payload")
			}
			if deletes == 1 {
				return reply(200, `{"code":500}`)
			}
			return reply(200, `{"code":0}`)
		}
		t.Fatalf("unexpected path %s", req.URL.Path)
		return nil, nil
	})
	items, err := c.Shares(t.Context())
	if err != nil || len(items) != 2 || items[0].Created != 10 || items[0].Link != pan+"/s/abc" || items[0].Path != "/文件.txt" || items[0].Views != 123 || items[0].Expires != 0 || items[1].Path != "/文件夹" || items[1].Link != pan+"/s/xyz" || !items[1].Expired(time.Unix(50, 0)) {
		t.Fatal(items, err)
	}
	ids := []int64{items[0].ID, items[1].ID}
	if err := Open(baidu.Credentials{}).CancelShares(t.Context(), ids); err == nil {
		t.Fatal("accepted unknown IDs")
	}
	if err := c.CancelShares(t.Context(), ids); err == nil {
		t.Fatal("accepted failed cancellation")
	}
	if pwd, err := c.SharePassword(t.Context(), ids[0]); err != nil || pwd != "1234" {
		t.Fatal("password lookup", err)
	}
	if err := c.CancelShares(t.Context(), ids); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelShares(t.Context(), ids); err == nil || deletes != 2 {
		t.Fatal("reused cancelled IDs")
	}
}

func TestSharePasswordValidation(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.shareIDs = map[int64]string{10: "expected"}
	for _, test := range []struct {
		data string
		want string
		ok   bool
	}{
		{`{"share_id":"expected","url_type":1}`, "", true},
		{`{"url_type":2,"share_url":"https://pan.quark.cn/s/abc?pwd=Ab12"}`, "Ab12", true},
		{`{"url_type":2,"passcode":"123"}`, "", false},
		{`{"share_id":"other","passcode":"Ab12"}`, "", false},
		{`{}`, "", false},
	} {
		c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) { return reply(200, `{"data":`+test.data+`}`) })
		got, err := c.SharePassword(t.Context(), 10)
		if got != test.want || (err == nil) != test.ok {
			t.Errorf("data %s: got %q %v", test.data, got, err)
		}
	}
}
