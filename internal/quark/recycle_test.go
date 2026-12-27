package quark

import (
	"net/http"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestRecycleRecords(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/目录"] = "dir"
	var recoveries, removals int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/1/clouddrive/file/recycle/list":
			if r.Method != "GET" {
				t.Fatal("list must use GET")
			}
			if r.URL.Query().Get("_page") == "1" {
				return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"file_name":"说明.txt","fid":"a","record_id":"deleted-a","pdir_fid":"dir","file_type":1,"size":12,"move_recycle_at":1755000000000,"invisible_remain":90000000}]}}`)
			}
			return reply(200, `{"metadata":{"_total":2},"data":{"list":[{"file_name":"旧文件","fid":"b","record_id":"deleted-b","pdir_fid":"0","file_type":0}]}}`)
		case "/1/clouddrive/file/recycle/recover":
			recoveries++
			expectPayload(t, r, `{"select_mode":2,"record_list":["deleted-a"]}`)
			return reply(200, `{"data":{"task_id":"restore"}}`)
		case "/1/clouddrive/task":
			if r.URL.Query().Get("task_id") != "restore" {
				t.Fatal("wrong task")
			}
			return reply(200, `{"data":{"status":2}}`)
		case "/1/clouddrive/file/recycle/remove":
			removals++
			if removals == 1 {
				expectPayload(t, r, `{"select_mode":2,"record_list":["deleted-b"]}`)
			} else {
				expectPayload(t, r, `{"select_mode":2,"record_list":["deleted-a","deleted-b"]}`)
			}
			return reply(200, `{"data":{"finish":true}}`)
		}
		t.Fatal(r.URL.Path)
		return nil, nil
	})
	ctx := t.Context()
	files, err := c.RecycleList(ctx)
	if err != nil || len(files) != 2 || files[0].Path != "/目录/说明.txt" || files[0].LeftDays != 2 || files[0].Mtime != 1755000000 || !files[1].IsDir || files[1].LeftDays != -1 {
		t.Fatal(files, err)
	}
	c.expectLocked("/目录/说明.txt", "a", true)
	if err = c.Restore(ctx, []int64{key("a")}); err != nil {
		t.Fatal(err)
	}
	if !c.staleLocked("/目录", nil, true) || c.staleLocked("/目录", map[string]string{"/目录/说明.txt": "a"}, true) {
		t.Fatal("restore did not supersede deletion")
	}
	if err = c.Purge(ctx, []int64{key("b"), key("missing")}); err == nil {
		t.Fatal("accepted stale selection")
	}
	if err = c.Purge(ctx, []int64{files[1].FsID}); err != nil {
		t.Fatal(err)
	}
	if err = c.EmptyRecycle(ctx); err != nil {
		t.Fatal(err)
	}
	if recoveries != 1 || removals != 2 {
		t.Fatal(recoveries, removals)
	}
}

func TestRecycleUnknownParent(t *testing.T) {
	c := Open(baidu.Credentials{})
	var calls int
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/1/clouddrive/file/recycle/list":
			return reply(200, `{"data":{"list":[{"fid":"a","file_name":"a","record_id":"x","pdir_fid":"dir","invisible_remain":863999644},{"fid":"b","file_name":"b","record_id":"y","pdir_fid":"dir"},{"fid":"c","file_name":"c","record_id":"z","pdir_fid":"lost"}]}}`)
		case "/1/clouddrive/file/sort":
			calls++
			if r.URL.Query().Get("pdir_fid") == "lost" {
				return reply(404, "")
			}
			return reply(200, `{"data":{"full_path":[{"fid":"dir","file_name":"文档"}]}}`)
		}
		t.Fatal(r.URL.Path)
		return nil, nil
	})
	items, err := c.RecycleList(t.Context())
	if err != nil || len(items) != 3 || items[0].Path != "/文档/a" || items[1].Path != "/文档/b" || items[2].Path != "" || calls != 2 || items[0].LeftDays != 10 {
		t.Fatal(err, items, calls)
	}
}
