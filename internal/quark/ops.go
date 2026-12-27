package quark

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

type operationResult struct {
	FID     string `json:"fid"`
	ShareID string `json:"share_id"`
	Task    string `json:"task_id"`
	Finish  bool   `json:"finish"`
	Status  *int   `json:"status"`
	Result  struct {
		Code json.Number `json:"code"`
		List []struct {
			Status int         `json:"status"`
			Code   json.Number `json:"code"`
		} `json:"list"`
	} `json:"task_resp"`
}

// Batch tasks can report a per-item failure inside a successful response.
func (r operationResult) checked(op, endpoint string) (operationResult, error) {
	check := func(status int, code string) error {
		if err := serviceError(endpoint, code); err != nil {
			return err
		}
		if (status != 0 && status != 200) || (code != "" && code != "0" && code != "200") {
			return fmt.Errorf("夸克%s未全部完成，请刷新后检查", op)
		}
		return nil
	}
	if err := check(0, r.Result.Code.String()); err != nil {
		return operationResult{}, err
	}
	for _, item := range r.Result.List {
		if err := check(item.Status, item.Code.String()); err != nil {
			return operationResult{}, err
		}
	}
	return r, nil
}

// Quark completes some requests inline and others in a background task.
func (c *Client) mutate(ctx context.Context, op, endpoint string, body any) (operationResult, error) {
	var r response[operationResult]
	if err := c.api(ctx, drive+endpoint, nil, body, &r); err != nil {
		return operationResult{}, err
	}
	if r.Data.Task == "" || r.Data.Finish {
		return r.Data.checked(op, endpoint)
	}
	result, err := c.waitTask(ctx, r.Data.Task, 2*time.Minute)
	switch err {
	case nil:
		return result.checked(op, endpoint)
	case errNoStatus:
		return operationResult{}, fmt.Errorf("未取得%s任务状态，请刷新后确认结果", op)
	case errTaskFailed:
		return operationResult{}, fmt.Errorf("夸克%s任务失败，请刷新后重试", op)
	default:
		return operationResult{}, fmt.Errorf("%s任务已提交，请刷新后确认结果：%w", op, err)
	}
}

var (
	errNoStatus   = errors.New("未取得任务状态")
	errTaskFailed = errors.New("任务失败")
)

// Never repeat a write after a lost response. Poll only its task ID.
func (c *Client) waitTask(ctx context.Context, task string, timeout time.Duration) (operationResult, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for retry := 0; ; retry++ {
		var state response[operationResult]
		q := url.Values{"task_id": {task}, "retry_index": {strconv.Itoa(retry)}}
		if err := c.api(ctx, drive+"/task", q, nil, &state); err != nil {
			return operationResult{}, err
		}
		if state.Data.Status == nil {
			return operationResult{}, errNoStatus
		}
		switch *state.Data.Status {
		case 2:
			return state.Data, nil
		case 0, 1:
			if err := remote.Wait(ctx, min(time.Duration(retry+1)*300*time.Millisecond, 2*time.Second)); err != nil {
				return operationResult{}, err
			}
		default:
			return operationResult{}, errTaskFailed
		}
	}
}

func validPath(p string) bool {
	return path.IsAbs(p) && path.Clean(p) == p && !strings.ContainsAny(p, "\\\x00")
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

func (c *Client) Mkdir(ctx context.Context, p string) error {
	if !validPath(p) || p == "/" {
		return errors.New("无效的文件夹路径")
	}
	c.dirMu.Lock()
	defer c.dirMu.Unlock()
	parent, err := c.resolve(ctx, path.Dir(p))
	if err != nil {
		return err
	}
	_, err = c.createDir(ctx, parent, p)
	return err
}

func (c *Client) createDir(ctx context.Context, parent, p string) (string, error) {
	body := map[string]any{"pdir_fid": parent, "file_name": path.Base(p), "dir_path": "", "dir_init_lock": false}
	r, err := c.mutate(ctx, "新建文件夹", "/file", body)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.expectLocked(p, r.FID, false)
	if r.FID == "" {
		c.mu.Unlock()
		return c.resolve(ctx, p)
	}
	c.ids[p] = r.FID
	c.mu.Unlock()
	return r.FID, nil
}

// ensureDir is used by folder uploads. Only create a missing directory
// after its parent was listed successfully.
func (c *Client) ensureDir(ctx context.Context, dir string) (string, error) {
	if !validPath(dir) {
		return "", errors.New("无效的上传目录")
	}
	if id := c.cachedID(dir); id != "" {
		return id, nil
	}
	c.dirMu.Lock()
	defer c.dirMu.Unlock()
	parent, p := "0", "/"
	for name := range strings.SplitSeq(dir[1:], "/") {
		child := path.Join(p, name)
		id := c.cachedID(child)
		if id == "" {
			files, err := c.List(ctx, p, baidu.Order{})
			if err != nil {
				return "", err
			}
			i := slices.IndexFunc(files, func(f baidu.File) bool { return f.Name == name })
			switch {
			case i < 0:
				id, err = c.createDir(ctx, parent, child)
			case !files[i].IsDir:
				return "", fmt.Errorf("上传目录与文件「%s」同名", name)
			default:
				id, err = c.resolve(ctx, child)
			}
			if err != nil {
				return "", err
			}
		}
		parent, p = id, child
	}
	return parent, nil
}

// A moved folder invalidates its whole subtree, including outstanding writes.
// Walk ancestors once per cached path, even if a whole folder was cleared.
func (c *Client) forgetLocked(paths []string) {
	stale := make(map[string]bool, len(paths))
	for _, p := range paths {
		stale[p] = true
	}
	invalid := func(p string) bool {
		for ancestor := p; len(ancestor) > 1; ancestor = path.Dir(ancestor) {
			if stale[ancestor] {
				return true
			}
		}
		return false
	}
	for p := range c.ids {
		if invalid(p) {
			delete(c.ids, p)
		}
	}
	for dir := range c.pending {
		if invalid(dir) {
			delete(c.pending, dir)
		}
	}
}

func (c *Client) Rename(ctx context.Context, p, name string) error {
	if !validPath(p) || p == "/" || !validName(name) {
		return errors.New("无效的文件名或路径")
	}
	if name == path.Base(p) {
		return nil
	}
	id, err := c.resolve(ctx, p)
	if err != nil {
		return err
	}
	if err = c.renameID(ctx, id, name); err != nil {
		return err
	}
	c.mu.Lock()
	c.forgetLocked([]string{p})
	dest := path.Join(path.Dir(p), name)
	c.expectLocked(p, id, true)
	c.expectLocked(dest, id, false)
	c.ids[dest] = id
	c.mu.Unlock()
	return nil
}

func (c *Client) renameID(ctx context.Context, id, name string) error {
	_, err := c.mutate(ctx, "重命名", "/file/rename", map[string]string{"fid": id, "file_name": name})
	return err
}

func (c *Client) fileIDs(ctx context.Context, paths []string) ([]string, error) {
	ids := make([]string, len(paths))
	for i, p := range paths {
		if !validPath(p) || p == "/" {
			return nil, errors.New("无效的网盘路径")
		}
		id, err := c.resolve(ctx, p)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

func (c *Client) Delete(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	ids, err := c.fileIDs(ctx, paths)
	if err != nil {
		return err
	}
	_, err = c.mutate(ctx, "删除", "/file/delete", map[string]any{"action_type": 2, "filelist": ids, "exclude_fids": []string{}})
	if err == nil {
		c.mu.Lock()
		c.forgetLocked(paths)
		for i, p := range paths {
			c.expectLocked(p, ids[i], true)
		}
		c.mu.Unlock()
	}
	return err
}

func (c *Client) Relocate(ctx context.Context, action remote.Relocation, paths, names []string, dir string) error {
	if len(paths) == 0 {
		return nil
	}
	if !validPath(dir) || names != nil && len(paths) != len(names) {
		return errors.New("无效的目标文件夹或文件名")
	}
	for i, p := range paths {
		if !action.Allows(p, dir) {
			return errors.New("请选择其他目标文件夹")
		}
		if names != nil && !validName(names[i]) {
			return errors.New("无效的目标文件名")
		}
	}
	ids, err := c.fileIDs(ctx, paths)
	if err != nil {
		return err
	}
	dest, err := c.resolve(ctx, dir)
	if err != nil {
		return err
	}
	endpoint := "/file/" + action.Method()
	run := func(selected []string) (operationResult, error) {
		return c.mutate(ctx, action.Label(), endpoint, map[string]any{"action_type": 1, "filelist": selected, "to_pdir_fid": dest, "exclude_fids": []string{}})
	}
	var batch, original []string
	for i, p := range paths {
		if names == nil || names[i] == path.Base(p) {
			batch = append(batch, ids[i])
			original = append(original, p)
			continue
		}
		// There is no per-file destination name in the batch API.
		// Rename only the item just moved or a verified new copy.
		id := ids[i]
		var before []baidu.File
		if action == remote.Copy {
			before, err = c.List(ctx, dir, baidu.Order{})
			if err != nil {
				return err
			}
		}
		result, err := run(ids[i : i+1])
		if err != nil {
			return err
		}
		if action == remote.Copy {
			copied, err := c.findCopy(ctx, before, dir, p, id, result.FID, names[i])
			if err != nil {
				return err
			}
			if copied.Name == names[i] {
				continue
			}
			id, p = c.cachedID(copied.Path), copied.Path
			if id == "" || key(id) != copied.FsID {
				return errors.New("副本位置已变化，请刷新目标目录")
			}
		} else {
			c.mu.Lock()
			c.forgetLocked([]string{p})
			c.expectLocked(p, id, true)
			c.mu.Unlock()
		}
		if err := c.renameID(ctx, id, names[i]); err != nil {
			return fmt.Errorf("已%s，重命名失败：%w", action.Label(), err)
		}
		c.mu.Lock()
		if action == remote.Copy {
			c.forgetLocked([]string{p})
			c.expectLocked(p, id, true)
		}
		c.expectLocked(path.Join(dir, names[i]), id, false)
		c.mu.Unlock()
	}
	if len(batch) == 0 {
		return nil
	}
	_, err = run(batch)
	if err == nil {
		c.mu.Lock()
		if action == remote.Move {
			c.forgetLocked(original)
		}
		for i, src := range original {
			id := ""
			if action == remote.Move {
				id = batch[i]
				c.expectLocked(src, id, true)
			}
			c.expectLocked(path.Join(dir, path.Base(src)), id, false)
		}
		c.mu.Unlock()
	}
	return err
}

// Some copy responses contain only a task ID. In that case the destination
// must contain exactly one new matching item before it is safe to rename.
func (c *Client) findCopy(ctx context.Context, before []baidu.File, dir, source, sourceID, resultID, want string) (baidu.File, error) {
	known := map[int64]bool{key(sourceID): true}
	for _, file := range before {
		known[file.FsID] = true
	}
	// The original name can already exist, especially when copying in
	// place. Wait for a new ID before trying to identify the copy.
	byID := resultID != "" && resultID != sourceID
	found, err := retryListing(ctx, func() (baidu.File, error) {
		files, err := c.List(ctx, dir, baidu.Order{})
		if err != nil {
			return baidu.File{}, err
		}
		var candidate baidu.File
		for _, f := range files {
			if known[f.FsID] || byID && f.FsID != key(resultID) {
				continue
			}
			if candidate.FsID != 0 {
				return baidu.File{}, errors.New("目标目录中有多个新文件，请刷新后确认")
			}
			candidate = f
		}
		if candidate.FsID == 0 {
			return baidu.File{}, ErrSyncing
		}
		return candidate, nil
	})
	if err != nil {
		return baidu.File{}, fmt.Errorf("已复制，无法确认副本名称：%w", err)
	}
	if byID {
		return found, nil
	}
	name := path.Base(source)
	// Quark may add its own numeric suffix to resolve a collision.
	stem, ext := name, ""
	if !found.IsDir {
		ext = path.Ext(name)
		stem = strings.TrimSuffix(name, ext)
	}
	suffix := strings.TrimSuffix(strings.TrimPrefix(found.Name, stem), ext)
	number := strings.Trim(suffix, " _-()（）")
	_, err = strconv.ParseUint(number, 10, 32)
	if found.Name == want || found.Name == name || (stem != "" && strings.HasPrefix(found.Name, stem) && strings.HasSuffix(found.Name, ext) && suffix != number && err == nil) {
		return found, nil
	}
	return baidu.File{}, errors.New("已复制，未能确认副本名称，请刷新目标目录")
}
