package quark

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

type recycleItem struct {
	baidu.Recycled
	record string
	parent string
}

// A file keeps its FID when deleted, but Quark's recovery and permanent
// removal endpoints only accept recycle record IDs.
func (c *Client) recycled(ctx context.Context) ([]recycleItem, error) {
	const size = 100
	var items []recycleItem
	seen := map[string]bool{}
	for page := 1; ; page++ {
		var r struct {
			Data struct {
				List []struct {
					entry
					Record  json.RawMessage `json:"record_id"`
					Parent  string          `json:"pdir_fid"`
					Deleted int64           `json:"move_recycle_at"`
					Remain  *int64          `json:"invisible_remain"`
				}
			}
			Metadata struct {
				Total int `json:"_total"`
			}
		}
		q := url.Values{"_page": {strconv.Itoa(page)}, "_size": {strconv.Itoa(size)}, "_fetch_total": {"1"}, "_sort": {"move_recycle_at:desc"}}
		if err := c.api(ctx, drive+"/file/recycle/list", q, nil, &r); err != nil {
			return nil, err
		}
		if r.Data.List == nil {
			return nil, errors.New("未取得夸克回收站列表")
		}
		before := len(items)
		for _, raw := range r.Data.List {
			record := strings.Trim(string(raw.Record), "\"")
			if record == "" || record == "null" {
				return nil, errors.New("夸克未返回回收站记录标识")
			}
			if seen[record] {
				continue
			}
			seen[record] = true
			file, err := raw.entry.file("/")
			if err != nil {
				return nil, err
			}
			if raw.Deleted > 0 {
				file.Mtime = raw.Deleted / 1000
			}
			days := -1
			if raw.Remain != nil {
				const day = 24 * 60 * 60 * 1000
				days = int((max(*raw.Remain, 0) + day - 1) / day)
			}
			items = append(items, recycleItem{baidu.Recycled{File: file, LeftDays: days}, record, raw.Parent})
		}
		if r.Metadata.Total > 0 && len(items) >= r.Metadata.Total || r.Metadata.Total == 0 && len(r.Data.List) < size {
			return items, nil
		}
		if before == len(items) {
			return nil, errors.New("回收站内容已变化，请刷新重试")
		}
	}
}

func (c *Client) RecycleList(ctx context.Context) ([]baidu.Recycled, error) {
	items, err := c.recycled(ctx)
	if err != nil {
		return nil, err
	}
	// Only the display needs original paths. Bound the extra work for
	// accounts with many deleted or inaccessible parent folders.
	parents := map[string]string{"": ""}
	c.mu.Lock()
	for p, id := range c.ids {
		parents[id] = p
	}
	c.mu.Unlock()
	lookup, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	files := make([]baidu.Recycled, len(items))
	for i, it := range items {
		dir, known := parents[it.parent]
		if !known && lookup.Err() == nil {
			dir, _ = c.folderPath(lookup, it.parent)
			parents[it.parent] = dir
		}
		it.Path = ""
		if dir != "" {
			it.Path = path.Join(dir, it.Name)
		}
		files[i] = it.Recycled
	}
	return files, nil
}

func (c *Client) Restore(ctx context.Context, ids []int64) error {
	return c.recycleAction(ctx, ids, false, false)
}

func (c *Client) Purge(ctx context.Context, ids []int64) error {
	return c.recycleAction(ctx, ids, true, false)
}

func (c *Client) EmptyRecycle(ctx context.Context) error {
	return c.recycleAction(ctx, nil, true, true)
}

func (c *Client) recycleAction(ctx context.Context, ids []int64, purge, all bool) error {
	if !all && len(ids) == 0 {
		return nil
	}
	items, err := c.recycled(ctx)
	if err != nil {
		return err
	}
	wanted := make(map[int64]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	var records []string
	for _, item := range items {
		if all || wanted[item.FsID] {
			records = append(records, item.record)
			delete(wanted, item.FsID)
		}
	}
	if len(wanted) > 0 {
		return errors.New("回收站中未找到所选文件，请刷新后重试")
	}
	op, endpoint := "还原", "/file/recycle/recover"
	if purge {
		op, endpoint = "彻底删除", "/file/recycle/remove"
	}
	for len(records) > 0 {
		n := min(100, len(records))
		body := map[string]any{"select_mode": 2, "record_list": records[:n]}
		if _, err := c.mutate(ctx, op, endpoint, body); err != nil {
			return err
		}
		records = records[n:]
	}
	return nil
}
