package baidu

import (
	"cmp"
	"context"
	"net/url"
	"path"
	"slices"
	"strconv"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

// File is a file or directory of the netdisk.
type File struct {
	FsID     int64  `json:"fs_id"`
	Path     string `json:"path"`
	Name     string `json:"server_filename"`
	Size     int64  `json:"size"`
	IsDir    bool   `json:"-"`
	Ctime    int64  `json:"server_ctime"`
	Mtime    int64  `json:"server_mtime"`
	MD5      string `json:"md5"` // of the content, as the netdisk tells it
	Category int    `json:"category"`
	ETag     string `json:"-"` // WebDAV version at listing time
	// Thumb is the URL of a thumbnail, for pictures and videos, about
	// 360×270; ThumbSmall of one about 140×90.
	Thumb      string `json:"-"`
	ThumbSmall string `json:"-"`
}

// FileIDs preserves the selection order for file operations and shares.
func FileIDs(files []File) []int64 {
	ids := make([]int64, len(files))
	for i, f := range files {
		ids[i] = f.FsID
	}
	return ids
}

// Categories of files, as the netdisk sorts them.
const (
	CategoryVideo   = 1
	CategoryAudio   = 2
	CategoryImage   = 3
	CategoryDoc     = 4
	CategoryApp     = 5
	CategoryOther   = 6
	CategoryTorrent = 7
)

// Share roots send file numbers as strings, folders and normal listings as numbers.
type rawFile struct {
	FsID     flexInt `json:"fs_id"`
	Path     string  `json:"path"`
	Name     string  `json:"server_filename"`
	Size     flexInt `json:"size"`
	IsDir    flexInt `json:"isdir"`
	Ctime    flexInt `json:"server_ctime"`
	Mtime    flexInt `json:"server_mtime"`
	Category flexInt `json:"category"`
	Thumbs   struct {
		URL1 string `json:"url1"`
		URL2 string `json:"url2"`
		URL3 string `json:"url3"`
	} `json:"thumbs"`
}

func (r rawFile) file() File {
	f := File{
		FsID: int64(r.FsID), Path: r.Path, Name: r.Name, Size: int64(r.Size), IsDir: r.IsDir == 1,
		Ctime: int64(r.Ctime), Mtime: int64(r.Mtime), Category: int(r.Category),
	}
	if f.Name == "" {
		f.Name = path.Base(f.Path)
	}
	f.Thumb = cmp.Or(r.Thumbs.URL2, r.Thumbs.URL3, r.Thumbs.URL1)
	f.ThumbSmall = cmp.Or(r.Thumbs.URL1, f.Thumb)
	return f
}

// Only the signed-in account's listings include the scrambled checksum.
type diskFile struct {
	rawFile
	MD5 string `json:"md5"`
}

func (r diskFile) file() File {
	f := r.rawFile.file()
	f.MD5 = baidupcs.DecryptMD5(r.MD5)
	return f
}

// Order is how a listing is sorted.
type Order struct {
	By   string // "name", "time" or "size"
	Desc bool
}

type listResponse[T any] struct {
	panError
	List []T `json:"list"`
}

type listRequest struct {
	op, path, referer string
	query             url.Values
	size, limit       int
}

// List returns the files of a directory, directories first, reading every page.
func (c *Client) List(ctx context.Context, dir string, o Order) ([]File, error) {
	q := url.Values{"dir": {dir}, "order": {cmp.Or(o.By, "name")}, "desc": {boolStr(o.Desc)}, "showempty": {"1"}}
	files, _, err := c.files(ctx, listRequest{op: "读取目录", path: "/api/list", query: q, size: 1000})
	return files, err
}

// Search recursively finds names containing key. More reports a full last page at the limit.
func (c *Client) Search(ctx context.Context, dir, key string) (files []File, more bool, err error) {
	q := url.Values{"dir": {dir}, "key": {key}, "recursion": {"1"}}
	return c.files(ctx, listRequest{op: "搜索", path: "/api/search", query: q, size: 500, limit: 6})
}

func (c *Client) files(ctx context.Context, req listRequest) ([]File, bool, error) {
	return collect(ctx, c, req, diskFile.file, func(f File) int64 { return f.FsID })
}

// collect reuses a single response buffer, clearing omitted fields between pages.
func collect[T, V any](ctx context.Context, c *Client, req listRequest, convert func(T) V, key func(V) int64) ([]V, bool, error) {
	q := req.query
	if req.referer == "" {
		req.referer = diskHome
		q.Set("clienttype", "0")
		q.Set("web", "1")
	}
	q.Set("num", strconv.Itoa(req.size))
	var seen map[int64]bool
	var res listResponse[T]
	var all []V
	more, err := remote.Pages(req.size, req.limit, nil, func(page int) ([]T, int, error) {
		clear(res.List)
		res = listResponse[T]{List: res.List[:0]}
		q.Set("page", strconv.Itoa(page))
		pctx, cancel := timeout(ctx)
		defer cancel()
		err := c.doJSONFrom(pctx, req.op, req.path, req.referer, q, nil, &res)
		return res.List, 0, err
	}, func(items []T) (int, error) {
		if key != nil && seen == nil {
			seen = make(map[int64]bool, len(items))
		}
		all = slices.Grow(all, len(items))
		for _, r := range items {
			v := convert(r)
			if key != nil {
				id := key(v)
				if seen[id] {
					continue
				}
				seen[id] = true
			}
			all = append(all, v)
		}
		return len(all), nil
	})
	if err != nil {
		return nil, false, err
	}
	return all, more, nil
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
