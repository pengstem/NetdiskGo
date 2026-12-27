package mcp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

type upload struct {
	Local string `json:"local" jsonschema:"本机文件或文件夹的绝对路径"`
	Dir   string `json:"dir" jsonschema:"目标网盘目录"`
}

func queued(ids []int64, err error) (any, error) {
	if errors.Is(err, os.ErrNotExist) {
		return nil, problem("文件不存在或目录为空")
	}
	if errors.Is(err, os.ErrExist) {
		return nil, problem("同名下载已存在")
	}
	if err != nil {
		return nil, err
	}
	keys := make([]string, min(len(ids), 200))
	for i := range keys {
		keys[i] = id(ids[i])
	}
	return object{"queued": len(ids), "ids": keys, "truncated": len(ids) > len(keys)}, nil
}

// Do not let an upload of a profile or a parent folder export the app's
// session store. Resolve parent symlinks before comparing local identities.
func inside(parent, child string) bool {
	for {
		if strings.EqualFold(parent, child) {
			return true
		}
		up := filepath.Dir(child)
		if up == child {
			return false
		}
		child = up
	}
}

func (s *Service) transfers(srv *sdk.Server) {
	tool(s, srv, "upload", "上传文件", "将指定的本机普通文件或目录加入传输队列，可能覆盖网盘同名文件。不接受符号链接", change, func(ctx context.Context, a upload) (any, error) {
		if !valid(a.Dir) {
			return nil, badPath
		}
		local := filepath.Clean(a.Local)
		if !filepath.IsAbs(local) || filepath.Dir(local) == local || strings.HasPrefix(filepath.VolumeName(local), `\\`) {
			return nil, problem("请提供本机文件或目录的绝对路径")
		}
		st, err := os.Lstat(local)
		if err != nil || st.Mode()&os.ModeSymlink != 0 {
			return nil, problem("本机文件不存在或是符号链接")
		}
		local, err = filepath.EvalSymlinks(local)
		if err != nil {
			return nil, err
		}
		private, err := filepath.EvalSymlinks(s.Dir)
		if err != nil || inside(private, local) || inside(local, private) {
			return nil, problem("上传范围不能包含 NetdiskGo 的账号数据")
		}
		return queued(s.Queue.EnqueueTree(ctx, transfer.Upload, local, a.Dir))
	})
	tool(s, srv, "download", "下载文件", "将网盘文件或目录加入传输队列，保存到 NetdiskGo 设置的下载目录，自动避开重名", add, func(ctx context.Context, a fileArg) (any, error) {
		if !validFile(a.Path) {
			return nil, badPath
		}
		dir := s.DownloadDir()
		if !filepath.IsAbs(dir) {
			return nil, problem("请先设置下载目录")
		}
		return queued(s.Queue.EnqueueTree(ctx, transfer.Download, dir, a.Path))
	})
	tool(s, srv, "list_transfers", "查看传输", "返回任务 ID、状态、已传字节、总大小和速度（字节/秒）", read, func(_ context.Context, a paging) (any, error) {
		return page(a, s.Queue.Tasks(), func(t transfer.Task) object {
			return object{"id": id(t.ID), "remote": t.Remote, "local": t.Local, "kind": []string{"download", "upload"}[t.Kind], "status": []string{"queued", "running", "paused", "done", "failed"}[t.State], "done": t.Done, "size": t.Size, "speed": t.Speed}
		})
	})
	tool(s, srv, "manage_transfer", "管理传输", "action 为 pause、resume、retry 或 cancel，取消会移除任务与未完成的下载分片", change, func(_ context.Context, a action) (any, error) {
		n, err := strconv.ParseInt(a.ID, 10, 64)
		tasks := s.Queue.Tasks()
		i := slices.IndexFunc(tasks, func(t transfer.Task) bool { return t.ID == n })
		if err != nil || i < 0 {
			return nil, problem("找不到传输任务")
		}
		state := tasks[i].State
		switch {
		case a.Action == "pause" && (state == transfer.Running || state == transfer.Queued):
			s.Queue.Pause(n)
		case (a.Action == "resume" || a.Action == "retry") && (state == transfer.Paused || state == transfer.Failed):
			s.Queue.Resume(n)
		case a.Action == "cancel" && state != transfer.Done:
			s.Queue.Remove(n)
		default:
			return nil, problem("当前任务状态不支持该操作")
		}
		return nil, nil
	})
}
