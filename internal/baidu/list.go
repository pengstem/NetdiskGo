package baidu

import (
	"cmp"
	"context"
	"net/url"
	"path"
	"slices"
	"strconv"

	"github.com/qjfoidnh/BaiduPCS-Go/baidupcs"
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
	// Thumb is the URL of a thumbnail, for pictures and videos, about
	// 360×270; ThumbSmall of one about 140×90.
	Thumb      string `json:"-"`
	ThumbSmall string `json:"-"`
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

const (
	listPage    = 1000
	searchPage  = 500
	searchPages = 6
)

// List returns the files of a directory, directories first, reading every page.
func (c *Client) List(ctx context.Context, dir string, o Order) ([]File, error) {
	q := url.Values{"dir": {dir}, "order": {cmp.Or(o.By, "name")}, "desc": {boolStr(o.Desc)}, "showempty": {"1"}}
	files, _, err := c.files(ctx, "读取目录", "/api/list", q, listPage, 0)
	return files, err
}

// Search recursively finds names containing key. More reports a full last page at the limit.
func (c *Client) Search(ctx context.Context, dir, key string) (files []File, more bool, err error) {
	q := url.Values{"dir": {dir}, "key": {key}, "recursion": {"1"}}
	return c.files(ctx, "搜索", "/api/search", q, searchPage, searchPages)
}

func (c *Client) files(ctx context.Context, op, path string, q url.Values, size, limit int) ([]File, bool, error) {
	q.Set("clienttype", "0")
	q.Set("web", "1")
	q.Set("num", strconv.Itoa(size))
	var files []File
	var seen map[int64]bool
	var res listResponse[diskFile]
	for page := 1; limit == 0 || page <= limit; page++ {
		q.Set("page", strconv.Itoa(page))
		pctx, cancel := timeout(ctx)
		err := c.getJSON(pctx, op, path, q, &res)
		cancel()
		if err != nil {
			return nil, false, err
		}
		if page == 1 {
			seen = make(map[int64]bool, len(res.List))
		}
		before := len(files)
		files = slices.Grow(files, len(res.List))
		for _, r := range res.List {
			id := int64(r.FsID)
			if !seen[id] {
				seen[id] = true
				files = append(files, r.file())
			}
		}
		if len(res.List) < size || len(files) == before {
			return files, false, nil
		}
		// Reuse the page buffer without carrying omitted fields across pages.
		clear(res.List)
		res = listResponse[diskFile]{List: res.List[:0]}
	}
	return files, true, nil
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
