package mcp

import (
	"cmp"
	"context"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

type empty struct{}
type fileArg struct {
	Path string `json:"path"`
}
type pathsArg struct {
	Paths []string `json:"paths"`
}
type paging struct {
	Offset int `json:"offset,omitempty" jsonschema:"从第几项开始，默认 0"`
	Limit  int `json:"limit,omitempty" jsonschema:"默认 50，最多 200"`
}
type listing struct {
	Dir  string `json:"dir,omitempty" jsonschema:"网盘目录，默认 /"`
	Sort string `json:"sort,omitempty" jsonschema:"name、size 或 time，默认按名称"`
	Desc bool   `json:"desc,omitempty"`
	paging
}
type search struct {
	listing
	Query string `json:"query"`
}
type relocate struct {
	Paths []string `json:"paths"`
	Dir   string   `json:"dir" jsonschema:"目标网盘目录"`
}

func page[T any](p paging, items []T, view func(T) object) (object, error) {
	if p.Offset < 0 || p.Limit < 0 || p.Limit > 200 {
		return nil, problem("offset 不能为负，limit 为 1 到 200")
	}
	n := len(items)
	start := min(n, p.Offset)
	end := min(n, start+cmp.Or(p.Limit, 50))
	rows := make([]object, 0, end-start)
	for _, item := range items[start:end] {
		rows = append(rows, view(item))
	}
	res := object{"items": rows, "total": n}
	if end < n {
		res["next_offset"] = end
	}
	return res, nil
}

func valid(p string) bool {
	return path.IsAbs(p) && path.Clean(p) == p && !strings.ContainsAny(p, "\\\x00")
}
func validFile(p string) bool { return valid(p) && p != "/" }
func validPaths(ps []string) bool {
	if len(ps) == 0 || len(ps) > 1000 {
		return false
	}
	seen := map[string]bool{}
	for _, p := range ps {
		if !validFile(p) || seen[p] {
			return false
		}
		seen[p] = true
	}
	return true
}

const badPath = problem("请提供有效的网盘绝对路径，修改操作不能作用于根目录，批量操作限 1 到 1000 个不同路径")
const missing = problem("找不到指定的网盘文件")

func id(n int64) string { return strconv.FormatInt(n, 10) }
func info(f baidu.File) object {
	v := object{"id": id(f.FsID), "path": f.Path, "name": f.Name, "directory": f.IsDir, "size": f.Size, "modified": f.Mtime, "created": f.Ctime}
	if f.MD5 != "" {
		v["md5"] = f.MD5
	}
	return v
}

func (s *Service) stat(ctx context.Context, p string) (baidu.File, error) {
	if !valid(p) {
		return baidu.File{}, badPath
	}
	if p == "/" {
		return baidu.File{Name: "/", Path: "/", IsDir: true}, nil
	}
	fs, err := s.Drive.List(ctx, path.Dir(p), baidu.Order{})
	if err != nil {
		return baidu.File{}, err
	}
	for _, f := range fs {
		if f.Path == p {
			return f, nil
		}
	}
	return baidu.File{}, missing
}

// Both providers aggregate pages and deduplicate by ID. Keep the sorted
// result briefly so successive offsets don't repeatedly scan a large drive.
type snapshot struct {
	key   search
	files []baidu.File
	more  bool
	until time.Time
}

func (s *Service) browse(ctx context.Context, q search) (any, error) {
	p := q.paging
	q.paging = paging{}
	q.Dir = cmp.Or(q.Dir, "/")
	q.Sort = cmp.Or(q.Sort, "name")
	if !valid(q.Dir) {
		return nil, badPath
	}
	if !slices.Contains([]string{"name", "size", "time"}, q.Sort) {
		return nil, problem("排序方式应为 name、size 或 time")
	}
	snap := s.last.Load()
	if p.Offset == 0 || snap == nil || snap.key != q || time.Now().After(snap.until) {
		prev := snap
		snap = &snapshot{key: q}
		var err error
		if q.Query == "" {
			snap.files, err = s.Drive.List(ctx, q.Dir, baidu.Order{By: q.Sort, Desc: q.Desc})
		} else {
			snap.files, snap.more, err = s.Drive.Search(ctx, q.Dir, q.Query)
		}
		if err != nil {
			return nil, err
		}
		slices.SortFunc(snap.files, func(a, b baidu.File) int {
			if a.IsDir != b.IsDir {
				if a.IsDir {
					return -1
				}
				return 1
			}
			var n int
			switch q.Sort {
			case "size":
				n = cmp.Compare(a.Size, b.Size)
			case "time":
				n = cmp.Compare(a.Mtime, b.Mtime)
			}
			if n == 0 {
				n = cmp.Compare(a.Name, b.Name)
			}
			if n == 0 {
				n = cmp.Compare(a.Path, b.Path)
			}
			if q.Desc {
				return -n
			}
			return n
		})
		snap.until = time.Now().Add(time.Minute)
		s.last.CompareAndSwap(prev, snap)
	}
	res, err := page(p, snap.files, info)
	if err == nil {
		res["truncated"] = snap.more
	}
	return res, err
}

func (s *Service) files(srv *sdk.Server) {
	tool(s, srv, "get_account", "查看账号", "返回当前网盘、会员与容量（字节）", read, func(ctx context.Context, _ empty) (any, error) {
		quota, err := s.Drive.Quota(ctx)
		if err != nil {
			return nil, err
		}
		v := object{"provider": s.Provider, "name": s.User.Name, "membership": s.User.VIPLabel(), "total": quota.Total, "used": quota.Used}
		if !s.User.VIPUntil.IsZero() {
			v["expires"] = s.User.VIPUntil
		}
		return v, nil
	})
	tool(s, srv, "list_files", "浏览目录", "文件夹优先。按 next_offset 继续翻页", read, func(ctx context.Context, a listing) (any, error) { return s.browse(ctx, search{listing: a}) })
	tool(s, srv, "search_files", "搜索文件", "递归搜索文件名。truncated 表示触及网盘搜索上限，可缩小范围", read, func(ctx context.Context, a search) (any, error) {
		if strings.TrimSpace(a.Query) == "" {
			return nil, problem("请输入搜索关键词")
		}
		return s.browse(ctx, a)
	})
	tool(s, srv, "get_file_info", "查看文件属性", "时间为 Unix 秒，大小为字节", read, func(ctx context.Context, a fileArg) (any, error) {
		f, err := s.stat(ctx, a.Path)
		return info(f), err
	})
	tool(s, srv, "create_folder", "新建文件夹", "传入完整网盘路径", add, func(ctx context.Context, a fileArg) (any, error) {
		if !validFile(a.Path) {
			return nil, badPath
		}
		return nil, s.Drive.Mkdir(ctx, a.Path)
	})
	tool(s, srv, "rename_file", "重命名", "name 仅为新文件名，不含目录", change, func(ctx context.Context, a struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}) (any, error) {
		if !validFile(a.Path) || !validFile("/"+a.Name) || path.Base(a.Name) != a.Name {
			return nil, badPath
		}
		return nil, s.Drive.Rename(ctx, a.Path, a.Name)
	})
	for _, op := range []remote.Relocation{remote.Move, remote.Copy} {
		tool(s, srv, op.Method()+"_files", op.Label()+"文件", "支持批量文件和目录，dir 为目标目录", change, func(ctx context.Context, a relocate) (any, error) {
			if !valid(a.Dir) || !validPaths(a.Paths) {
				return nil, badPath
			}
			for _, p := range a.Paths {
				if !op.Allows(p, a.Dir) {
					return nil, problem("目标目录无效")
				}
			}
			return nil, s.Drive.Relocate(ctx, op, a.Paths, nil, a.Dir)
		})
	}
	tool(s, srv, "delete_files", "删除文件", "将指定的文件和文件夹移至回收站", change, func(ctx context.Context, a pathsArg) (any, error) {
		if !validPaths(a.Paths) {
			return nil, badPath
		}
		return nil, s.Drive.Delete(ctx, a.Paths)
	})
}
