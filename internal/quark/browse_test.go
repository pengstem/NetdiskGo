package quark

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestConcurrentColdLookups(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := Open(baidu.Credentials{})
		start := make(chan struct{})
		var calls atomic.Int32
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			calls.Add(1)
			<-start
			if r.URL.Query().Get("_page") == "1" {
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"A","file_name":"a"}]}}`)
			}
			return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"B","file_name":"b"}]}}`)
		})
		for name, want := range map[string]string{"/a": "A", "/b": "B"} {
			go func() {
				if got, err := c.resolve(t.Context(), name); err != nil || got != want {
					t.Error(name, got, err)
				}
			}()
		}
		synctest.Wait()
		close(start)
		synctest.Wait()
		if calls.Load() != 2 {
			t.Errorf("wanted one request per page, got %d", calls.Load())
		}
	})
}

func TestCanceledLookupDoesNotCancelSibling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := Open(baidu.Credentials{})
		ctx, cancel := context.WithCancel(t.Context())
		var calls atomic.Int32
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				<-r.Context().Done()
				return nil, r.Context().Err()
			}
			return reply(200, `{"data":{"list":[{"fid":"A","file_name":"a"}]}}`)
		})
		go func() {
			if _, err := c.resolve(ctx, "/b"); !errors.Is(err, context.Canceled) {
				t.Error(err)
			}
		}()
		synctest.Wait()
		go func() {
			if id, err := c.resolve(t.Context(), "/a"); err != nil || id != "A" {
				t.Error(id, err)
			}
		}()
		synctest.Wait()
		cancel()
		synctest.Wait()
		if calls.Load() != 2 {
			t.Error(calls.Load())
		}
	})
}

func TestRefreshSupersedesColdLookup(t *testing.T) {
	c := Open(baidu.Credentials{})
	var calls atomic.Int32
	started, resume := make(chan struct{}), make(chan struct{})
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			close(started)
			<-resume
			return reply(200, `{"data":{"list":[{"fid":"old","file_name":"a"}]}}`)
		}
		return reply(200, `{"data":{"list":[{"fid":"new","file_name":"a"}]}}`)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		if id, err := c.resolve(t.Context(), "/a"); err != nil || id != "new" {
			t.Error(id, err)
		}
	}()
	<-started
	_, err := c.List(t.Context(), "/", baidu.Order{})
	close(resume)
	<-done
	if err != nil || c.cachedID("/a") != "new" || calls.Load() != 2 {
		t.Error(err, c.ids, calls.Load())
	}
}

func TestSearchSharesAncestorsAcrossPages(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/a"], c.ids["/a/old"] = "old", "stale"
	var paths atomic.Int32
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/1/clouddrive/file/sort" {
			paths.Add(1)
			return reply(200, `{"data":{"full_path":[{"fid":"new","file_name":"a"},{"fid":"b","file_name":"b"}]}}`)
		}
		if r.URL.Query().Get("_page") == "1" {
			return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"1","pdir_fid":"b","file_name":"x"}]}}`)
		}
		return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"fid":"2","pdir_fid":"new","file_name":"x"}]}}`)
	})
	files, more, err := c.Search(t.Context(), "/", "x")
	if err != nil || more || len(files) != 2 || paths.Load() != 1 || files[1].Path != "/a/x" || c.cachedID("/a/old") != "" || c.cachedID("/a/b/x") != "1" {
		t.Fatal(err, files, c.ids, paths.Load())
	}
}
