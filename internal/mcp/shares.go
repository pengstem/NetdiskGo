package mcp

import (
	"cmp"
	"context"
	"crypto/rand"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

type idsArg struct {
	IDs []string `json:"ids" jsonschema:"列表中返回的 ID 字符串数组"`
}

func (a idsArg) values() ([]int64, error) {
	if len(a.IDs) == 0 || len(a.IDs) > 1000 {
		return nil, problem("请指定 1 至 1000 个 ID")
	}
	seen := map[int64]bool{}
	var ids []int64
	for _, str := range a.IDs {
		n, err := strconv.ParseInt(str, 10, 64)
		if err != nil || n <= 0 || seen[n] {
			return nil, problem("无效或重复的 ID")
		}
		ids = append(ids, n)
		seen[n] = true
	}
	return ids, nil
}

type shareLink struct {
	Link     string `json:"link" jsonschema:"当前网盘的分享链接或分享文本"`
	Password string `json:"password,omitempty"`
	Dir      string `json:"dir,omitempty" jsonschema:"分享内的目录，默认顶层 /"`
}
type newShare struct {
	Paths    []string `json:"paths"`
	Password string   `json:"password,omitempty" jsonschema:"四位字母或数字，默认随机生成"`
	Days     *int     `json:"days,omitempty" jsonschema:"1、7、30 天或 0 永久，默认 7 天"`
}

// Reopen through the same provider and walk the selected folder so that
// Quark has all parent FIDs and fresh per-file save tokens.
func (s *Service) shared(ctx context.Context, a shareLink) (*baidu.Shared, []baidu.File, error) {
	parse := baidu.ParseShareLink
	if s.Provider == "夸克网盘" {
		parse = quark.ParseShareLink
	}
	link, pwd, ok := parse(a.Link)
	if !ok {
		return nil, nil, problem("分享链接与当前网盘不匹配")
	}
	dir := cmp.Or(a.Dir, "/")
	if !valid(dir) || strings.Count(dir, "/") > 100 {
		return nil, nil, badPath
	}
	sh, err := s.Drive.OpenShare(ctx, link, cmp.Or(a.Password, pwd))
	if err != nil {
		return nil, nil, err
	}
	files := sh.Files
	if dir != "/" {
		// Baidu top-level paths may include unshared ancestors.
		parent := ""
		for {
			i := slices.IndexFunc(files, func(f baidu.File) bool {
				return f.IsDir && validFile(f.Path) && (parent == "" || path.Dir(f.Path) == parent) && (dir == f.Path || strings.HasPrefix(dir, f.Path+"/"))
			})
			if i < 0 {
				return nil, nil, missing
			}
			p := files[i].Path
			files, err = sh.ReadDir(ctx, p)
			if err != nil {
				return nil, nil, err
			}
			if p == dir {
				break
			}
			parent = p
		}
	}
	return sh, files, nil
}

func (s *Service) shares(srv *sdk.Server) {
	tool(s, srv, "create_share", "创建分享", "返回分享链接和提取码", add, func(ctx context.Context, a newShare) (any, error) {
		if !validPaths(a.Paths) {
			return nil, badPath
		}
		days := 7
		if a.Days != nil {
			days = *a.Days
		}
		if !slices.Contains([]int{0, 1, 7, 30}, days) {
			return nil, problem("无效的分享天数")
		}
		pwd := cmp.Or(a.Password, rand.Text()[:4])
		if !baidu.ValidShareCode(pwd) {
			return nil, baidu.ErrSharePassword
		}
		link, err := s.Drive.CreateShare(ctx, a.Paths, pwd, days)
		return object{"link": link, "password": pwd, "days": days}, err
	})
	tool(s, srv, "list_shares", "查看我的分享", "指定 password_for 可单独查看该分享 ID 的提取码", read, func(ctx context.Context, a struct {
		paging
		PasswordFor string `json:"password_for,omitempty"`
	}) (any, error) {
		shares, err := s.Drive.Shares(ctx)
		if err != nil {
			return nil, err
		}
		if a.PasswordFor != "" {
			for _, sh := range shares {
				if id(sh.ID) == a.PasswordFor {
					pwd, err := s.Drive.SharePassword(ctx, sh.ID)
					return object{"link": sh.Link, "password": pwd}, err
				}
			}
			return nil, problem("找不到该分享")
		}
		return page(a.paging, shares, func(sh baidu.Share) object {
			return object{"id": id(sh.ID), "path": sh.Path, "link": sh.Link, "expires": sh.Expires, "expired": sh.Expired(time.Now()), "views": sh.Views, "created": sh.Created}
		})
	})
	tool(s, srv, "cancel_share", "取消分享", "传入 list_shares 的分享 ID，链接将失效", change, func(ctx context.Context, a idsArg) (any, error) {
		ids, err := a.values()
		if err != nil {
			return nil, err
		}
		return nil, s.Drive.CancelShares(ctx, ids)
	})
	tool(s, srv, "open_share", "浏览分享", "列出分享文件，传入返回的目录路径可浏览下一级", read, func(ctx context.Context, a struct {
		shareLink
		paging
	}) (any, error) {
		sh, files, err := s.shared(ctx, a.shareLink)
		if err != nil {
			return nil, err
		}
		res, err := page(a.paging, files, info)
		if err == nil {
			res["owner"] = sh.Owner
			res["expires"] = sh.Expires
		}
		return res, err
	})
	tool(s, srv, "save_share", "转存分享", "保存 dir 下选中的文件至网盘 destination。省略 ids 保存该层全部项目", add, func(ctx context.Context, a struct {
		shareLink
		Destination string   `json:"destination"`
		IDs         []string `json:"ids,omitempty"`
	}) (any, error) {
		if !valid(a.Destination) {
			return nil, badPath
		}
		sh, files, err := s.shared(ctx, a.shareLink)
		if err != nil {
			return nil, err
		}
		if sh.Mine {
			return nil, problem("不能转存自己的分享")
		}
		ids := baidu.FileIDs(files)
		if a.IDs != nil {
			chosen, err := (idsArg{a.IDs}).values()
			if err != nil {
				return nil, err
			}
			for _, n := range chosen {
				if !slices.Contains(ids, n) {
					return nil, problem("文件不在分享的指定目录中")
				}
			}
			ids = chosen
		}
		if len(ids) == 0 {
			return nil, problem("此分享目录为空")
		}
		return nil, sh.Save(ctx, ids, a.Destination)
	})
}

func (s *Service) recycle(srv *sdk.Server) {
	tool(s, srv, "list_recycle", "浏览回收站", "列出可恢复的项目及剩余天数", read, func(ctx context.Context, a paging) (any, error) {
		files, err := s.Drive.RecycleList(ctx)
		if err != nil {
			return nil, err
		}
		return page(a, files, func(f baidu.Recycled) object { v := info(f.File); v["days_left"] = f.LeftDays; return v })
	})
	tool(s, srv, "restore_files", "还原文件", "使用回收站项目 ID", add, func(ctx context.Context, a idsArg) (any, error) {
		ids, err := a.values()
		if err != nil {
			return nil, err
		}
		return nil, s.Drive.Restore(ctx, ids)
	})
	tool(s, srv, "purge_files", "永久删除", "从回收站永久删除指定 ID，无法撤销", change, func(ctx context.Context, a idsArg) (any, error) {
		ids, err := a.values()
		if err != nil {
			return nil, err
		}
		return nil, s.Drive.Purge(ctx, ids)
	})
	tool(s, srv, "empty_recycle", "清空回收站", "永久删除回收站内的全部项目，无法撤销", change, func(ctx context.Context, _ empty) (any, error) { return nil, s.Drive.EmptyRecycle(ctx) })
}
