package quark

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

const sampleShare = "https://pan.quark.cn/s/abc123d4E567"

func TestParseShareLink(t *testing.T) {
	for _, tt := range []struct{ text, want string }{
		{sampleShare, ""},
		{"我用夸克网盘分享了文件\n链接：" + sampleShare + "\n提取码：1Xyz\n点击打开", "1Xyz"},
		{"提取码 66Ff  链接: " + sampleShare, "66Ff"},
		{"pan.quark.cn/s/abc123d4E567?fr=pc&pwd=W7z9#/list", "W7z9"},
		{"http://pan.quark.cn/s/abc123d4E567?passcode=44pq 提取码：abcd", "44pq"},
		{sampleShare + " 密码：abcdx", ""},
		{sampleShare + " https://pan.baidu.com/s/1demo 提取码：abcd", ""},
	} {
		link, pwd, ok := ParseShareLink(tt.text)
		if !ok || link != sampleShare || pwd != tt.want {
			t.Errorf("parse %q got %q %q", tt.text, link, pwd)
		}
	}
	for _, text := range []string{"https://pan.baidu.com/s/1demo", "https://pan.quark.cn/", "https://pan.quark.cn.example.org/s/1234", "https://example.org/pan.quark.cn/s/1234", "https://evilpan.quark.cn/s/1234"} {
		if _, _, ok := ParseShareLink(text); ok {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestShareErrors(t *testing.T) {
	for _, tt := range []struct {
		status int
		body   string
		want   error
	}{
		{403, `{"code":41008,"status":403}`, baidu.ErrSharePassword},
		{200, `{"code":"41009"}`, baidu.ErrSharePassword},
		{404, `{"code":41006}`, baidu.ErrShareGone},
		{200, `{"code":41012}`, baidu.ErrShareGone},
		{401, `{"code":31001}`, baidu.ErrNotLoggedIn},
	} {
		c := Open(baidu.Credentials{})
		c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) { return reply(tt.status, tt.body) })
		if _, err := c.OpenShare(t.Context(), sampleShare, ""); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v", tt.body, err)
		}
	}
}

func TestSharedDirAndSave(t *testing.T) {
	c := Open(baidu.Credentials{})
	var saves, polls int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/1/clouddrive/share/sharepage/token":
			var b map[string]string
			if json.NewDecoder(r.Body).Decode(&b) != nil || b["pwd_id"] != "abc123d4E567" || b["passcode"] != "aB12" {
				t.Error("invalid share token request")
			}
			return reply(200, `{"data":{"stoken":"a+b/=","author":{"nick_name":"云朵","avatar_url":"http://example.com/p.png"}}}`)
		case "/1/clouddrive/share/sharepage/detail":
			if q.Get("stoken") != "a+b/=" {
				t.Error("share credential lost")
			}
			switch q.Get("pdir_fid") + "#" + q.Get("_page") {
			case "0#1":
				return reply(200, `{"metadata":{"_total":2},"data":{"is_owner":0,"share":{"created_at":1700000000000,"expired_type":1,"expired_at":4102416000000},"list":[{"file_name":"资料","dir":true,"fid":"folder","share_fid_token":"t1"}]}}`)
			case "0#2":
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"file_name":"说明.txt","fid":"doc","share_fid_token":"t2"}]}}`)
			case "folder#1":
				return reply(200, `{"data":{"list":[{"file_name":"示例.mp4","size":32,"fid":"video","share_fid_token":"t3"}]}}`)
			}
		case "/1/clouddrive/file/sort":
			return reply(200, `{"data":{"list":[{"file_name":"资料","dir":true,"fid":"destination"}]}}`)
		case "/1/clouddrive/share/sharepage/save":
			saves++
			var b struct {
				IDs           []string `json:"fid_list"`
				Tokens        []string `json:"fid_token_list"`
				To            string   `json:"to_pdir_fid"`
				Parent        string   `json:"pdir_fid"`
				Stoken, Scene string
			}
			if json.NewDecoder(r.Body).Decode(&b) != nil || b.To != "destination" || b.Stoken != "a+b/=" || b.Scene != "link" {
				t.Error("invalid save request")
			}
			if saves == 1 {
				if b.Parent != "folder" || !slices.Equal(b.IDs, []string{"video"}) || !slices.Equal(b.Tokens, []string{"t3"}) {
					t.Error("wrong nested selection")
				}
			} else if b.Parent != "0" || !slices.Equal(b.IDs, []string{"folder", "doc"}) || !slices.Equal(b.Tokens, []string{"t1", "t2"}) {
				t.Error("wrong root selection")
			}
			return reply(200, `{"data":{"task_id":"pending"}}`)
		case "/1/clouddrive/task":
			polls++
			if q.Get("task_id") != "pending" {
				t.Error("wrong task")
			}
			if polls == 1 {
				return reply(200, `{"data":{"status":1}}`)
			}
			if saves == 3 {
				return reply(200, `{"data":{"status":3}}`)
			}
			return reply(200, `{"data":{"status":2}}`)
		}
		t.Errorf("unexpected %s", r.URL.Path)
		return reply(400, "")
	})
	ctx := t.Context()
	s, err := c.OpenShare(ctx, sampleShare+"?pwd=aB12", "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Owner != "云朵" || s.Avatar != "https://example.com/p.png" || s.Expires != 0 || s.Created != 1700000000 || len(s.Files) != 2 || !s.Files[0].IsDir {
		t.Fatal("incorrect share metadata")
	}
	fs, err := c.SharedDir(ctx, s, "/资料")
	if err != nil || len(fs) != 1 || fs[0].Path != "/资料/示例.mp4" {
		t.Fatal("child folder", err)
	}
	if len(c.ids) != 1 || saves != 0 {
		t.Fatal("opening a share changed the account's own files")
	}
	if err := c.SaveShared(ctx, s, []int64{999}, "/资料"); err == nil || saves != 0 {
		t.Fatal("unknown selection accepted")
	}
	if err := c.SaveShared(ctx, s, []int64{fs[0].FsID}, "/资料"); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveShared(ctx, s, nil, "/资料"); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveShared(ctx, s, []int64{fs[0].FsID, s.Files[0].FsID, s.Files[1].FsID}, "/资料"); err == nil {
		t.Fatal("failed task reported success")
	}
	if saves != 3 || polls != 4 {
		t.Fatalf("got %d submissions, %d status checks", saves, polls)
	}
}
