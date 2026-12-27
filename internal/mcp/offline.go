package mcp

import (
	"context"
	"net/url"
	"strconv"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
)

type action struct {
	ID     string `json:"id"`
	Action string `json:"action"`
}

func (s *Service) offline(srv *sdk.Server) {
	// The stdio bridge publishes the same catalog without a drive.
	c, _ := s.Drive.(*baidu.Client)
	tool(s, srv, "add_offline", "新建离线任务", "让百度网盘下载 HTTP、HTTPS、FTP 或磁力链接到指定网盘目录", add, func(ctx context.Context, a struct {
		URL string `json:"url"`
		Dir string `json:"dir"`
	}) (any, error) {
		if !valid(a.Dir) {
			return nil, badPath
		}
		u, err := url.Parse(a.URL)
		if err != nil || !(u.Scheme == "magnet" && u.Query().Get("xt") != "" || u.Host != "" && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "ftp")) {
			return nil, problem("请输入有效的离线下载链接")
		}
		return nil, c.AddOffline(ctx, a.URL, a.Dir)
	})
	tool(s, srv, "list_offline", "查看离线任务", "返回进度、保存位置和任务状态", read, func(ctx context.Context, a paging) (any, error) {
		tasks, err := c.Offlines(ctx)
		if err != nil {
			return nil, err
		}
		return page(a, tasks, func(t baidu.Offline) object {
			return object{"id": id(t.ID), "name": t.Name, "dir": t.SavePath, "size": t.Size, "done": t.Done, "status": t.StatusText()}
		})
	})
	tool(s, srv, "manage_offline", "管理离线任务", "action 为 cancel（停止）或 delete（删除任务记录）", change, func(ctx context.Context, a action) (any, error) {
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
