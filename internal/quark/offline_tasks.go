package quark

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

const offlineBase = "https://drive.quark.cn/1/clouddrive"

// Only operate on task IDs returned for this account's offline downloads.
// Other kinds of cloud operations share the same task/status endpoint.
type offlineRef struct {
	raw, dir  string
	submitted time.Time
}

type offlineTask struct {
	ID       string      `json:"task_id"`
	Type     int         `json:"task_type"`
	Title    string      `json:"task_title"`
	Status   *int        `json:"status"`
	Created  int64       `json:"created_at"`
	Progress int         `json:"progress"`
	Size     json.Number `json:"size"`
	Total    json.Number `json:"total_size"`
	Dir      string      `json:"dir_fid"`
	Result   struct {
		List []struct {
			Name   string      `json:"file_name"`
			Parent string      `json:"pdir_fid"`
			Size   json.Number `json:"size"`
		} `json:"list"`
	} `json:"offdl_result"`
}

func (t offlineTask) item(dir string) baidu.Offline {
	it := baidu.Offline{ID: key(t.ID), Name: t.Title, Created: t.Created, SavePath: dir, Permille: min(1000, max(0, t.Progress))}
	if it.Created > 1e12 {
		it.Created /= 1000
	}
	it.Size, _ = t.Size.Int64()
	if it.Size <= 0 {
		it.Size, _ = t.Total.Int64()
	}
	var total int64
	for _, f := range t.Result.List {
		if it.Name == "" {
			it.Name = f.Name
		}
		n, _ := f.Size.Int64()
		total += max(n, 0)
	}
	it.Name = cmp.Or(it.Name, "离线任务")
	if it.Size <= 0 {
		it.Size = total
	}
	switch *t.Status {
	case 0, 1:
		it.Status = 1
	case 2:
		it.Status, it.Permille = 0, 1000
	case 4:
		it.Status = 7
	default:
		it.Status = 5
	}
	it.Done = it.Size/1000*int64(it.Permille) + it.Size%1000*int64(it.Permille)/1000
	return it
}

func (c *Client) offlineList(ctx context.Context) ([]offlineTask, error) {
	q := url.Values{"task_type": {"5"}, "status": {"0,1,2,3,4"}, "_size": {"100"}}
	var tasks []offlineTask
	seen := map[string]bool{}
	for range 10 {
		var r struct {
			apiStatus
			Data     struct{ List []offlineTask }
			Metadata struct {
				EndID   string      `json:"filter_end_task_id"`
				EndTime json.Number `json:"filter_end_time"`
			}
		}
		if err := c.api(ctx, offlineBase+"/task/current/list", q, nil, &r); err != nil {
			return nil, err
		}
		if r.Data.List == nil {
			return nil, errors.New("未取得夸克离线任务列表")
		}
		for _, t := range r.Data.List {
			if t.Type == 5 && t.ID != "" && t.Status != nil && !seen[t.ID] {
				seen[t.ID] = true
				tasks = append(tasks, t)
			}
		}
		m := r.Metadata
		if len(r.Data.List) == 0 || m.EndID == "" || m.EndTime == "" || m.EndTime == "0" || m.EndID == q.Get("filter_end_task_id") {
			break
		}
		q.Set("filter_end_time", m.EndTime.String())
		q.Set("filter_end_task_id", m.EndID)
	}
	return tasks, nil
}

// A just-submitted task can be absent from the history. Quark returns
// individual tasks both at the top level and inside data.
type taskDetail struct {
	offlineTask
	Data offlineTask
	Code json.RawMessage
}

func (r *taskDetail) check(endpoint string) error {
	if string(r.Code) == "14013" {
		return nil
	}
	return (apiStatus{Code: r.Code}).check(endpoint)
}

func (c *Client) offlineDetail(ctx context.Context, raw string) (offlineTask, error) {
	var r taskDetail
	err := c.api(ctx, offlineBase+"/task", url.Values{"task_id": {raw}}, nil, &r)
	var httpErr *baidu.HTTPError
	if errors.As(err, &httpErr) && httpErr.Status == 404 {
		return offlineTask{}, nil
	}
	if r.Data.ID != "" {
		return r.Data, err
	}
	return r.offlineTask, err
}

func (c *Client) Offlines(ctx context.Context) ([]baidu.Offline, error) {
	c.offlineMu.Lock()
	defer c.offlineMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tasks, err := c.offlineList(ctx)
	if err != nil {
		return nil, err
	}
	listed := make(map[int64]bool, len(tasks))
	for _, t := range tasks {
		listed[key(t.ID)] = true
	}
	for id, ref := range c.offlineTasks {
		if ref.submitted.IsZero() || listed[id] {
			continue
		}
		t, err := c.offlineDetail(ctx, ref.raw)
		if err != nil {
			return nil, err
		}
		if t.ID == ref.raw && t.Type == 5 && t.Status != nil {
			tasks = append(tasks, t)
		} else if t.ID == "" && time.Since(ref.submitted) < 30*time.Second {
			// Keep polling while the accepted ID propagates to both endpoints.
			tasks = append(tasks, offlineTask{ID: ref.raw, Type: 5, Title: "等待夸克同步任务", Created: ref.submitted.Unix(), Status: new(int)})
		}
	}
	lookup, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	dirs := map[string]string{"": "", "0": "/"}
	c.mu.Lock()
	for dir, id := range c.ids {
		dirs[id] = dir
	}
	c.mu.Unlock()
	next := make(map[int64]offlineRef, len(tasks))
	items := make([]baidu.Offline, 0, len(tasks))
	for _, t := range tasks {
		id := key(t.ID)
		ref := c.offlineTasks[id]
		dir := ref.dir
		if dir == "" {
			parent := t.Dir
			if len(t.Result.List) > 0 {
				parent = cmp.Or(t.Result.List[0].Parent, parent)
			}
			var known bool
			dir, known = dirs[parent]
			if !known && lookup.Err() == nil {
				dir, _ = c.folderPath(lookup, parent)
				dirs[parent] = dir
			}
		}
		items = append(items, t.item(dir))
		ref.raw, ref.dir = t.ID, dir
		if listed[id] {
			ref.submitted = time.Time{}
		}
		next[id] = ref
	}
	c.offlineTasks = next
	slices.SortStableFunc(items, func(a, b baidu.Offline) int { return cmp.Compare(b.Created, a.Created) })
	return items, nil
}

// Quark removes the record when canceling. Neither action deletes saved files.
func (c *Client) CancelOffline(ctx context.Context, id int64) error {
	return c.DeleteOffline(ctx, id)
}

func (c *Client) DeleteOffline(ctx context.Context, id int64) error {
	c.offlineMu.Lock()
	defer c.offlineMu.Unlock()
	ref, ok := c.offlineTasks[id]
	if !ok {
		return OfflineError("请先刷新夸克离线任务列表，确认任务 ID")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := c.offlineDriver().CancelOfflineDownload(ctx, ref.raw); err != nil {
		return offlineError(err)
	}
	delete(c.offlineTasks, id)
	return nil
}
