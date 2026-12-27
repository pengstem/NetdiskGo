package quark

import (
	"net/http"
	"testing"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

func TestOfflineHistory(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.offlineTasks = map[int64]offlineRef{key("new"): {raw: "new", dir: "/文档", submitted: time.Now()}}
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/1/clouddrive/task/current/list":
			if q.Get("task_type") != "5" {
				t.Fatal(q)
			}
			if q.Get("filter_end_task_id") == "" {
				return reply(200, `{"data":{"list":[
					{"task_id":"other","task_type":1,"status":1},
					{"task_id":"done","task_type":5,"status":2,"created_at":1700000000000,
					 "offdl_result":{"list":[{"file_name":"书.pdf","pdir_fid":"0","size":"128"}]}}
				]},"metadata":{"filter_end_time":123,"filter_end_task_id":"done"}}`)
			}
			if q.Get("filter_end_task_id") != "done" || q.Get("filter_end_time") != "123" {
				t.Fatal(q)
			}
			return reply(200, `{"data":{"list":[{"task_id":"done","task_type":5,"status":2},{"task_id":"failed","task_type":5,"status":3}]}}`)
		case "/1/clouddrive/task":
			if q.Get("task_id") != "new" {
				t.Fatal(q)
			}
			return reply(200, `{"task_id":"new","task_type":5,"task_title":"新任务","status":1,"progress":375,"created_at":1700000001}`)
		}
		t.Fatal(r.URL.Path)
		return nil, nil
	})
	tasks, err := c.Offlines(t.Context())
	if err != nil || len(tasks) != 3 {
		t.Fatal(tasks, err)
	}
	if tasks[0].SavePath != "/文档" || tasks[0].Percent() != 37.5 || tasks[0].Status != 1 || tasks[0].Size != 0 {
		t.Fatal(tasks[0])
	}
	if tasks[1].Name != "书.pdf" || tasks[1].SavePath != "/" || tasks[1].Done != 128 || tasks[1].Percent() != 100 || tasks[2].Status != 5 {
		t.Fatal(tasks)
	}
	if c.offlineTasks[key("done")].raw != "done" || len(c.offlineTasks) != 3 {
		t.Fatal(c.offlineTasks)
	}
	if c.CancelOffline(t.Context(), key("other")) == nil {
		t.Fatal("accepted unrelated task")
	}
}

func TestOfflineInput(t *testing.T) {
	for _, src := range []string{"magnet:?xt=urn:btih:example", "https://example.org/file", "ftp://example.org/file"} {
		if _, err := offlineRequest(src); err != nil {
			t.Fatal(src, err)
		}
	}
	for _, src := range []string{"magnet:", "file:///tmp/test", "http:///file", "not a URL"} {
		if _, err := offlineRequest(src); err == nil {
			t.Fatal(src)
		}
	}
}
