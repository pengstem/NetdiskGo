package mcp

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

type action struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}

type offlineSelection interface {
	InspectOffline(context.Context, string) ([]quark.OfflineFile, error)
	AddSelectedOffline(context.Context, string, string, []string) (int64, error)
}

type offlineArgs struct {
	URL string `json:"url"`
	Dir string `json:"dir"`
}

func (s *Service) offline(srv *sdk.Server) {
	c := s.Drive
	q, selectable := c.(offlineSelection)
	manage := "action 为 cancel（停止）或 delete（删除任务记录）"
	if selectable || s.Provider == "夸克网盘" {
		manage = "先用 list_offline 确认 ID。夸克的 cancel 和 delete 都会停止任务并移除记录"
		tool(s, srv, "inspect_offline", "解析离线链接", "查看夸克可下载的文件，不创建任务。同名文件按名称合并，count 为文件数", read, func(ctx context.Context, a struct {
			URL string `json:"url"`
			paging
		}) (any, error) {
			if q == nil {
				return nil, problem("当前网盘不支持选择离线文件")
			}
			files, err := q.InspectOffline(ctx, strings.TrimSpace(a.URL))
			if err != nil {
				return nil, err
			}
			return page(a.paging, files, func(f quark.OfflineFile) object {
				return object{"name": f.Name, "size": f.Size, "count": f.Count}
			})
		})
		tool(s, srv, "add_offline", "新建离线任务", "让夸克网盘下载 HTTP、HTTPS、FTP 或磁力链接到指定目录。可先调用 inspect_offline 选文件，省略 names 将下载全部文件", add, func(ctx context.Context, a struct {
			offlineArgs
			Names []string `json:"names,omitempty" jsonschema:"精确文件名列表，同名文件一起下载"`
		}) (any, error) {
			if q == nil {
				return nil, problem("当前网盘不支持选择离线文件")
			}
			if !valid(a.Dir) {
				return nil, badPath
			}
			task, err := q.AddSelectedOffline(ctx, strings.TrimSpace(a.URL), a.Dir, a.Names)
			if err != nil {
				return nil, err
			}
			return object{"success": true, "id": id(task)}, nil
		})
	} else {
		tool(s, srv, "add_offline", "新建离线任务", "让百度网盘下载 HTTP、HTTPS、FTP 或磁力链接到指定网盘目录", add, func(ctx context.Context, a offlineArgs) (any, error) {
			if !valid(a.Dir) {
				return nil, badPath
			}
			u, err := url.Parse(a.URL)
			if err != nil || !(u.Scheme == "magnet" && u.Query().Get("xt") != "" || u.Host != "" && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "ftp")) {
				return nil, problem("请输入有效的离线下载链接")
			}
			return nil, c.AddOffline(ctx, a.URL, a.Dir)
		})
	}
	tool(s, srv, "list_offline", "查看离线任务", "返回进度百分比、保存位置和任务状态。dir 为空表示位置未知", read, func(ctx context.Context, a paging) (any, error) {
		tasks, err := c.Offlines(ctx)
		if err != nil {
			return nil, err
		}
		return page(a, tasks, func(t baidu.Offline) object {
			return object{"id": id(t.ID), "name": t.Name, "dir": t.SavePath, "size": t.Size, "done": t.Done, "percent": t.Percent(), "status": t.StatusText()}
		})
	})
	tool(s, srv, "manage_offline", "管理离线任务", manage, change, func(ctx context.Context, a action) (any, error) {
		n, err := strconv.ParseInt(a.ID, 10, 64)
		if err != nil || n <= 0 {
			return nil, problem("无效的任务 ID")
		}
		switch a.Action {
		case "cancel":
			return nil, c.CancelOffline(ctx, n)
		case "delete":
			return nil, c.DeleteOffline(ctx, n)
		}
		return nil, problem("请选择 cancel 或 delete")
	})
}
