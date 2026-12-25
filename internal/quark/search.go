package quark

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"path"
	"strings"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

func (c *Client) folderPath(ctx context.Context, id string) (string, error) {
	trail, err := c.folderTrail(ctx, id)
	return trail[id], err
}

// Search results carry only a parent FID. Keep the full breadcrumb so
// later pages can reuse its ancestors without trusting an older search.
func (c *Client) folderTrail(ctx context.Context, id string) (map[string]string, error) {
	if id == "0" {
		return map[string]string{"0": "/"}, nil
	}
	if id == "" {
		return nil, errors.New("缺少夸克文件夹标识")
	}
	var r response[struct {
		Path []entry `json:"full_path"`
	}]
	q := url.Values{"pdir_fid": {id}, "_page": {"1"}, "_size": {"1"}, "_fetch_full_path": {"1"}}
	if err := c.api(ctx, drive+"/file/sort", q, nil, &r); err != nil {
		return nil, err
	}
	dir := "/"
	parents := make(map[string]string, len(r.Data.Path))
	for _, part := range r.Data.Path {
		if part.FID == "0" {
			continue
		}
		if part.FID == "" || !validName(part.Name) {
			return nil, errors.New("夸克返回了无效文件夹路径")
		}
		dir = path.Join(dir, part.Name)
		parents[part.FID] = dir
	}
	if parents[id] != dir {
		return nil, errors.New("文件夹路径已变化，请刷新后重试")
	}
	return parents, nil
}

type searchHit struct {
	entry
	Parent string `json:"pdir_fid"`
}

func (c *Client) Search(ctx context.Context, dir, word string) ([]baidu.File, bool, error) {
	const size = 50
	const pages = 10
	if !validPath(dir) {
		return nil, false, errors.New("无效的搜索目录")
	}
	// Quark may ignore the directory parameter. Restrict hits by resolved
	// path as well, including descendants but never adjacent directories.
	scope, err := c.resolve(ctx, dir)
	if err != nil {
		return nil, false, err
	}
	parents := map[string]string{"0": "/", scope: dir}
	seen := map[string]bool{}
	ids := map[string]string{}
	var files []baidu.File
	q := url.Values{"q": {word}, "_sort": {"file_name:asc"}}
	if dir != "/" {
		q.Set("pdir_fid", scope)
	}
	req := listRequest{path: "/file/search", query: q, size: size, limit: pages, missing: "夸克未返回搜索结果"}
	more, err := list(ctx, c, req, func(hits []searchHit) (int, error) {
		if err := c.searchParents(ctx, hits, parents); err != nil {
			return 0, err
		}
		for _, hit := range hits {
			if seen[hit.FID] {
				continue
			}
			seen[hit.FID] = true
			parent := parents[hit.Parent]
			if dir != "/" && parent != dir && !strings.HasPrefix(parent, dir+"/") {
				continue
			}
			f, err := hit.file(parent)
			if err != nil {
				return 0, err
			}
			if id := ids[f.Path]; id != "" && id != hit.FID {
				return 0, errors.New("搜索结果已变化，请重新搜索")
			}
			files = append(files, f)
			ids[f.Path] = hit.FID
		}
		return len(seen), nil
	})
	if err != nil {
		return nil, false, err
	}
	// Publish only a complete search. A newly discovered folder with an
	// old name also invalidates every cached descendant of the old folder.
	for id, p := range parents {
		if p == dir && id != scope {
			return nil, false, errors.New("搜索目录已变化，请重新搜索")
		}
		if p == dir || dir != "/" && !strings.HasPrefix(p, dir+"/") {
			continue
		}
		if old := ids[p]; old != "" && old != id {
			return nil, false, errors.New("搜索结果已变化，请重新搜索")
		}
		ids[p] = id
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	if c.ids[dir] != scope {
		return nil, false, errors.New("搜索目录已变化，请重新搜索")
	}
	var replaced []string
	for p, id := range ids {
		if old := c.ids[p]; old != "" && old != id {
			replaced = append(replaced, p)
		}
	}
	if len(replaced) > 0 {
		c.forgetLocked(replaced)
	}
	maps.Copy(c.ids, ids)
	return files, more, nil
}

func (c *Client) searchParents(ctx context.Context, hits []searchHit, parents map[string]string) error {
	var pending []string
	for _, hit := range hits {
		if _, ok := parents[hit.Parent]; !ok {
			pending = append(pending, hit.Parent)
			parents[hit.Parent] = ""
		}
	}
	// Resolve each unknown folder once, at most four requests at a time.
	trails := make([]map[string]string, len(pending))
	err := remote.ForEach(ctx, len(pending), 4, func(ctx context.Context, i int) error {
		trail, err := c.folderTrail(ctx, pending[i])
		trails[i] = trail
		return err
	})
	if err != nil {
		return err
	}
	for _, trail := range trails {
		for id, p := range trail {
			if old := parents[id]; old != "" && old != p {
				return errors.New("文件夹路径已变化，请刷新后重试")
			}
			parents[id] = p
		}
	}
	return nil
}
