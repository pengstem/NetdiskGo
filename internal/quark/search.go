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

// Search results carry only a parent FID. Ask for its breadcrumb instead
// of presenting a nested file as a root file, which could target a namesake.
func (c *Client) folderPath(ctx context.Context, id string) (string, error) {
	if id == "0" {
		return "/", nil
	}
	if id == "" {
		return "", errors.New("缺少夸克文件夹标识")
	}
	var r response[struct {
		Path []entry `json:"full_path"`
	}]
	q := url.Values{"pdir_fid": {id}, "_page": {"1"}, "_size": {"1"}, "_fetch_full_path": {"1"}}
	if err := c.api(ctx, drive+"/file/sort", q, nil, &r); err != nil {
		return "", err
	}
	dir := "/"
	ids := map[string]string{}
	for _, part := range r.Data.Path {
		if part.FID == "0" {
			continue
		}
		if part.FID == "" || !validName(part.Name) {
			return "", errors.New("夸克返回了无效文件夹路径")
		}
		dir = path.Join(dir, part.Name)
		ids[dir] = part.FID
	}
	if ids[dir] != id {
		return "", errors.New("文件夹路径已变化，请刷新后重试")
	}
	c.mu.Lock()
	maps.Copy(c.ids, ids)
	c.mu.Unlock()
	return dir, nil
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
	var files []baidu.File
	for page := 1; page <= pages; page++ {
		q := pageQuery(page, size)
		q.Set("q", word)
		q.Set("_sort", "file_name:asc")
		if dir != "/" {
			q.Set("pdir_fid", scope)
		}
		var r listPage[searchHit]
		if err := c.api(ctx, drive+"/file/search", q, nil, &r); err != nil {
			return nil, false, err
		}
		if r.Data.List == nil {
			return nil, false, errors.New("夸克未返回搜索结果")
		}
		if err := c.searchParents(ctx, r.Data.List, parents); err != nil {
			return nil, false, err
		}
		before := len(seen)
		ids := map[string]string{}
		for _, hit := range r.Data.List {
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
				return nil, false, err
			}
			files = append(files, f)
			ids[f.Path] = hit.FID
		}
		c.mu.Lock()
		maps.Copy(c.ids, ids)
		c.mu.Unlock()
		if len(seen) == before || r.done(len(seen), len(r.Data.List), size) {
			return files, false, nil
		}
	}
	return files, true, nil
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
	dirs := make([]string, len(pending))
	err := remote.ForEach(ctx, len(pending), 4, func(ctx context.Context, i int) error {
		dir, err := c.folderPath(ctx, pending[i])
		dirs[i] = dir
		return err
	})
	if err != nil {
		return err
	}
	for i, id := range pending {
		parents[id] = dirs[i]
	}
	return nil
}
