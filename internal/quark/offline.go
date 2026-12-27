package quark

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	qdrive "github.com/yinzhenyu/qrypt/pkg/drive"
	driver "github.com/yinzhenyu/qrypt/pkg/drivers/quark"
)

// OfflineError contains only local messages safe to show to MCP clients.
type OfflineError string

func (e OfflineError) Error() string { return string(e) }

func offlineError(err error) error {
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	if e, ok := qdrive.AsOfflineError(err); ok {
		switch e.Code {
		case qdrive.OfflineErrAuthRequired:
			return baidu.ErrNotLoggedIn
		case qdrive.OfflineErrSpaceInsufficient:
			return baidu.ErrNoSpace
		case qdrive.OfflineErrQuotaExceeded:
			return OfflineError("夸克离线下载额度不足，请检查会员权益")
		case qdrive.OfflineErrSourceInvalid, qdrive.OfflineErrSourceForbidden:
			return OfflineError("夸克无法下载此链接，请检查资源是否可用")
		case qdrive.OfflineErrFileTooLarge:
			return OfflineError("资源超过夸克离线下载大小限制")
		case qdrive.OfflineErrDuplicate:
			return OfflineError("该离线任务已存在")
		case qdrive.OfflineErrProviderTaskMissing:
			return OfflineError("夸克离线任务不存在，请刷新列表")
		}
	}
	return OfflineError("夸克离线下载请求失败，请刷新任务列表后再试")
}

// Keep the driver's cookies scoped to one operation and this login.
func (c *Client) offlineDriver() *driver.Driver {
	return driver.New(c.Credentials().Cookies, driver.Options{})
}

func offlineRequest(src string) (qdrive.OfflineDownloadRequest, error) {
	req := qdrive.OfflineDownloadRequest{Source: src}
	u, err := url.Parse(src)
	const invalid = OfflineError("请输入有效的 HTTP、HTTPS、FTP 或磁力链接")
	if err != nil {
		return req, invalid
	}
	switch {
	case u.Scheme == "magnet" && u.Query().Get("xt") != "":
		req.SourceKind = qdrive.OfflineSourceMagnet
	case u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https"):
		req.SourceKind = qdrive.OfflineSourceHTTP
	case u.Hostname() != "" && u.Scheme == "ftp":
		req.SourceKind = qdrive.OfflineSourceFTP
	default:
		return req, invalid
	}
	return req, nil
}

// The driver selects files by name. Group duplicate names so the preview
// always shows the entire selection that a single check mark represents.
type OfflineFile struct {
	Name  string
	Size  int64
	Count int
}

func (c *Client) InspectOffline(ctx context.Context, src string) ([]OfflineFile, error) {
	req, err := offlineRequest(src)
	if err != nil {
		return nil, err
	}
	return inspectOffline(ctx, c.offlineDriver(), req)
}

func inspectOffline(ctx context.Context, d *driver.Driver, req qdrive.OfflineDownloadRequest) ([]OfflineFile, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for attempt := 0; ; attempt++ {
		preview, err := d.InspectOfflineDownload(ctx, req)
		if errors.Is(err, qdrive.ErrOfflineInspectPending) {
			if attempt >= 4 {
				return nil, OfflineError("夸克仍在解析链接，请稍后重试")
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
				continue
			}
		}
		if err != nil {
			return nil, offlineError(err)
		}
		var files []OfflineFile
		positions := map[string]int{}
		for _, file := range preview.Files {
			if strings.ContainsAny(file.Name, "/\x00") || file.Name == "" {
				return nil, OfflineError("夸克返回了无效的文件名，无法选择")
			}
			i, ok := positions[file.Name]
			if !ok {
				i = len(files)
				positions[file.Name] = i
				files = append(files, OfflineFile{Name: file.Name})
			}
			files[i].Size += max(0, file.Size)
			files[i].Count++
		}
		return files, nil
	}
}

func (c *Client) AddOffline(ctx context.Context, src, dir string) error {
	_, err := c.AddSelectedOffline(ctx, src, dir, nil)
	return err
}

// AddSelectedOffline accepts literal names from InspectOffline. No selection
// means all files. Never forward caller-supplied glob patterns to the driver.
func (c *Client) AddSelectedOffline(ctx context.Context, src, dir string, names []string) (int64, error) {
	req, err := offlineRequest(src)
	if err != nil {
		return 0, err
	}
	if !validPath(dir) {
		return 0, OfflineError("请选择有效的网盘目录")
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	req.DestinationID, err = c.resolve(ctx, dir)
	if err != nil {
		return 0, err
	}
	req.Destination = dir
	d := c.offlineDriver()
	if names != nil && len(names) == 0 {
		return 0, OfflineError("请至少选择一个文件")
	}
	files, err := inspectOffline(ctx, d, req)
	if err != nil {
		return 0, err
	}
	if names != nil {
		want := make(map[string]bool, len(names))
		for _, name := range names {
			want[name] = true
		}
		escape := strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`)
		req.Selection.Mode = qdrive.OfflineSelectionInclude
		for _, f := range files {
			if want[f.Name] {
				req.Selection.Include = append(req.Selection.Include, escape.Replace(f.Name))
			}
		}
		if len(req.Selection.Include) != len(names) {
			return 0, OfflineError("请选择解析列表中的文件，文件名不能重复")
		}
	}
	task, err := d.CreateOfflineDownload(ctx, req)
	if err != nil {
		return 0, offlineError(err)
	}
	id := key(task.ID)
	c.offlineMu.Lock()
	defer c.offlineMu.Unlock()
	if c.offlineTasks == nil {
		c.offlineTasks = make(map[int64]offlineRef)
	}
	c.offlineTasks[id] = offlineRef{raw: task.ID, dir: dir, submitted: time.Now()}
	return id, nil
}
