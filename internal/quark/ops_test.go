package quark

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

func expectPayload(t *testing.T, r *http.Request, want string) {
	t.Helper()
	var got, expected any
	if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&got) != nil || json.Unmarshal([]byte(want), &expected) != nil || !reflect.DeepEqual(got, expected) {
		t.Errorf("unexpected request to %s: got %v, want %s", r.URL.Path, got, want)
	}
}

func TestOperations(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/a"] = "source"
	c.ids["/a/child"] = "child"
	var polls int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch strings.TrimPrefix(r.URL.Path, "/1/clouddrive/") {
		case "file":
			expectPayload(t, r, `{"file_name":"目标","pdir_fid":"0","dir_path":"","dir_init_lock":false}`)
			return reply(200, `{"data":{"fid":"target"}}`)
		case "file/rename":
			expectPayload(t, r, `{"fid":"source","file_name":"新目录"}`)
		case "file/copy", "file/move":
			expectPayload(t, r, `{"action_type":1,"filelist":["source"],"to_pdir_fid":"target","exclude_fids":[]}`)
		case "file/delete":
			expectPayload(t, r, `{"action_type":2,"filelist":["target"],"exclude_fids":[]}`)
			return reply(200, `{"data":{"finish":false,"task_id":"deleting"}}`)
		case "task":
			q := r.URL.Query()
			if r.Method != "GET" || q.Get("task_id") != "deleting" || q.Get("retry_index") != "0" {
				t.Fatal(q)
			}
			polls++
			return reply(200, `{"data":{"status":2}}`)
		default:
			t.Fatal(r.URL.Path)
		}
		return reply(200, `{"data":{"finish":true}}`)
	})
	ctx := t.Context()
	if err := c.Mkdir(ctx, "/目标"); err != nil {
		t.Fatal(err)
	}
	if err := c.Rename(ctx, "/a", "新目录"); err != nil {
		t.Fatal(err)
	}
	if c.ids["/a/child"] != "" || c.ids["/a"] != "" {
		t.Fatal("stale folder cache")
	}
	paths := []string{"/新目录"}
	if err := c.Relocate(ctx, remote.Copy, paths, nil, "/目标"); err != nil {
		t.Fatal(err)
	}
	if err := c.Relocate(ctx, remote.Move, paths, nil, "/目标"); err != nil {
		t.Fatal(err)
	}
	if c.ids["/新目录"] != "" {
		t.Fatal("stale source")
	}
	if err := c.Delete(ctx, []string{"/目标"}); err != nil {
		t.Fatal(err)
	}
	if polls != 1 || len(c.ids) != 1 || c.ids["/"] != "0" {
		t.Fatal(polls, c.ids)
	}
}

func TestEnsureDir(t *testing.T) {
	c := Open(baidu.Credentials{})
	var created int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" {
			if r.URL.Query().Get("pdir_fid") == "0" {
				return reply(200, `{"data":{"list":[{"file_name":"a","fid":"parent","dir":true}]}}`)
			}
			return reply(200, `{"data":{"list":[]}}`)
		}
		expectPayload(t, r, `{"file_name":"b","pdir_fid":"parent","dir_path":"","dir_init_lock":false}`)
		created++
		return reply(200, `{"data":{"fid":"nested"}}`)
	})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if id, err := c.ensureDir(t.Context(), "/a/b"); err != nil || id != "nested" {
				t.Error(id, err)
			}
		})
	}
	wg.Wait()
	if created != 1 {
		t.Fatal("duplicate directories", created)
	}
}

func TestInvalidOperations(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		t.Fatal("unexpected request", r.URL.Path)
		return nil, nil
	})
	ctx := t.Context()
	if c.Mkdir(ctx, "/") == nil || c.Rename(ctx, "/a", "../b") == nil || c.Relocate(ctx, remote.Copy, []string{"/a"}, nil, "/a/b") == nil || c.Relocate(ctx, remote.Move, []string{"/a"}, nil, "/") == nil || c.Delete(ctx, []string{"/"}) == nil || c.Relocate(ctx, remote.Copy, []string{"/f"}, []string{}, "/d") == nil {
		t.Fatal("invalid operation accepted")
	}
	if c.Delete(ctx, nil) != nil || c.Purge(ctx, nil) != nil || c.Restore(ctx, nil) != nil {
		t.Fatal("empty selection should do nothing")
	}
}

func TestOperationCancelled(t *testing.T) {
	c := Open(baidu.Credentials{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c.ids["/a"] = "source"
	var count int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method == "POST" {
			count++
			return reply(200, `{"data":{"task_id":"waiting"}}`)
		}
		cancel()
		return reply(200, `{"data":{"status":1}}`)
	})
	if err := c.Delete(ctx, []string{"/a"}); !errors.Is(err, context.Canceled) || count != 1 || c.ids["/a"] != "source" {
		t.Fatal(err, count, c.ids)
	}
}

func TestCopyAs(t *testing.T) {
	for _, ambiguous := range []bool{true, false} {
		c := Open(baidu.Credentials{})
		c.ids["/a.txt"] = "source"
		var copied, renamed bool
		var afterCopy int
		c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Path {
			case "/1/clouddrive/file/sort":
				entries := `{"fid":"source","file_name":"a.txt","file_type":1}`
				if copied {
					afterCopy++
				}
				if afterCopy > 1 {
					entries += `,{"fid":"new","file_name":"a(1).txt","file_type":1}`
					if ambiguous {
						entries += `,{"fid":"other","file_name":"a(2).txt","file_type":1}`
					}
				}
				return reply(200, `{"data":{"list":[`+entries+`]}}`)
			case "/1/clouddrive/file/copy":
				if copied {
					t.Fatal("repeated copy while waiting for the listing")
				}
				copied = true
				return reply(200, `{"data":{"task_id":"copy","finish":true}}`)
			case "/1/clouddrive/file/rename":
				expectPayload(t, r, `{"fid":"new","file_name":"a (1).txt"}`)
				renamed = true
				return reply(200, `{"data":{"finish":true}}`)
			}
			t.Fatal(r.URL.Path)
			return nil, nil
		})
		err := c.Relocate(t.Context(), remote.Copy, []string{"/a.txt"}, []string{"a (1).txt"}, "/")
		if afterCopy != 2 || ambiguous != (err != nil) || renamed == ambiguous || c.ids["/a.txt"] != "source" {
			t.Fatal(err, c.ids)
		}
	}
}

func TestMoveAsAndBatchFailure(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/a"] = "source"
	c.ids["/dir"] = "parent"
	var renamed bool
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/1/clouddrive/file/move":
			return reply(200, `{"data":{"task_id":"sync","finish":true}}`)
		case "/1/clouddrive/file/rename":
			expectPayload(t, r, `{"fid":"source","file_name":"a (1)"}`)
			renamed = true
			return reply(200, `{"data":{"finish":true}}`)
		case "/1/clouddrive/file/delete":
			return reply(200, `{"data":{"task_id":"failtask","finish":false}}`)
		case "/1/clouddrive/task":
			if r.URL.Query().Get("task_id") != "failtask" {
				t.Fatal("polled a complete task")
			}
			return reply(200, `{"data":{"status":2,"task_resp":{"list":[{"status":400,"code":32003}]}}}`)
		}
		t.Fatal(r.URL.Path)
		return nil, nil
	})
	if err := c.Relocate(t.Context(), remote.Move, []string{"/a"}, []string{"a (1)"}, "/dir"); err != nil || !renamed {
		t.Fatal(err, renamed)
	}
	if err := c.Delete(t.Context(), []string{"/dir"}); !errors.Is(err, baidu.ErrNoSpace) {
		t.Fatal(err)
	}
}
