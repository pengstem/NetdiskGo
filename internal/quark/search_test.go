package quark

import (
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestSearchParents(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/文档"] = "d"
	var paths atomic.Int32
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/1/clouddrive/file/search":
			if q.Get("q") != "a" || q.Get("pdir_fid") != "d" {
				t.Error("missing query or scope")
			}
			return reply(200, `{"data":{"list":[
        {"fid":"f1","pdir_fid":"p","file_name":"a.txt"},
        {"fid":"f2","pdir_fid":"p","file_name":"a.jpg"},
        {"fid":"f3","pdir_fid":"else","file_name":"a.txt"},
        {"fid":"f4","pdir_fid":"0","file_name":"a.txt"}
    ]}}`)
		case "/1/clouddrive/file/sort":
			paths.Add(1)
			if q.Get("_fetch_full_path") != "1" {
				t.Error("missing full path")
			}
			if q.Get("pdir_fid") == "p" {
				return reply(200, `{"data":{"full_path":[{"fid":"d","file_name":"文档"},{"fid":"p","file_name":"子目录"}]}}`)
			}
			return reply(200, `{"data":{"full_path":[{"fid":"else","file_name":"文档副本"}]}}`)
		}
		return reply(404, "")
	})
	files, more, err := c.Search(t.Context(), "/文档", "a")
	if err != nil || more || len(files) != 2 || paths.Load() != 2 || files[0].Path != "/文档/子目录/a.txt" || c.ids[files[1].Path] != "f2" {
		t.Fatal(files, err, paths.Load())
	}
}
func TestCapacityErrors(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusBadRequest} {
		c := Open(baidu.Credentials{})
		c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
			return reply(status, `{"code":32003,"message":"capacity limit"}`)
		})
		if err := c.api(t.Context(), drive+"/file/upload/pre", nil, struct{}{}, &struct{}{}); !errors.Is(err, baidu.ErrNoSpace) {
			t.Fatalf("retryable quota error: %v", err)
		}
	}
}
