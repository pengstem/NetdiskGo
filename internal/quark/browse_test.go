package quark

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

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

func TestReadAfterMutation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := Open(baidu.Credentials{})
		var writes, reads int
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/1/clouddrive/file", "/1/clouddrive/file/rename", "/1/clouddrive/file/delete":
				writes++
				return reply(200, `{"data":{"fid":"id"}}`)
			case "/1/clouddrive/file/sort":
				reads++
				if c.cachedID("/a") == "" && reads <= 2 {
					t.Fatal("stale listing evicted known ID")
				}
				switch reads {
				case 1, 2, 8, 9:
					return reply(200, `{"data":{"list":[]}}`)
				case 3, 4:
					return reply(200, `{"data":{"list":[{"file_name":"a","fid":"id","dir":true}]}}`)
				case 5, 6:
					return reply(200, `{"data":{"list":[{"file_name":"b","fid":"id","dir":true}]}}`)
				case 7:
					return reply(200, `{"data":{"list":[]}}`)
				case 10:
					return reply(200, `{"data":{"list":[{"file_name":"upload","fid":"uploaded"}]}}`)
				}
			}
			t.Fatal(r.URL.Path, reads)
			return nil, nil
		})
		ctx := t.Context()
		check := func(name string) {
			t.Helper()
			files, err := c.List(ctx, "/", baidu.Order{})
			if err != nil || name == "" && len(files) != 0 || name != "" && (len(files) != 1 || files[0].Name != name) {
				t.Fatal(files, err)
			}
		}
		if err := c.Mkdir(ctx, "/a"); err != nil {
			t.Fatal(err)
		}
		check("a")
		if err := c.Rename(ctx, "/a", "b"); err != nil {
			t.Fatal(err)
		}
		check("b")
		if err := c.Delete(ctx, []string{"/b"}); err != nil {
			t.Fatal(err)
		}
		check("")
		c.expectFile("/upload")
		if id, err := c.resolve(ctx, "/upload"); err != nil || id != "uploaded" {
			t.Fatal(id, err)
		}
		if writes != 3 || reads != 10 {
			t.Fatal(writes, reads)
		}
	})
}

func TestVisibilityTimeoutAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := Open(baidu.Credentials{})
		ctx, cancel := context.WithCancel(t.Context())
		calls := 0
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				cancel()
			}
			return reply(200, `{"data":{"list":[]}}`)
		})
		c.expectFile("/new")
		if _, err := c.List(ctx, "/", baidu.Order{}); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if _, err := c.List(t.Context(), "/", baidu.Order{}); !errors.Is(err, ErrSyncing) || calls != 7 {
			t.Fatal(err, calls)
		}
		time.Sleep(5 * time.Second)
		if _, err := c.List(t.Context(), "/", baidu.Order{}); err != nil || calls != 8 {
			t.Fatal(err, calls)
		}
	})
}
