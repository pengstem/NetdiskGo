package transfer

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// EnqueueTree resolves the entire selection before submitting it. Callers
// that need an acknowledgement receive IDs for exactly the tasks they added.
func (m *Manager) EnqueueTree(ctx context.Context, kind Kind, local, remote string) ([]int64, error) {
	var tasks []*Task
	switch kind {
	case Upload:
		err := filepath.WalkDir(local, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			st, err := d.Info()
			if err != nil {
				return err
			}
			if !st.Mode().IsRegular() {
				return errors.New("不能上传链接或特殊文件")
			}
			rel, err := filepath.Rel(filepath.Dir(local), p)
			if err != nil {
				return err
			}
			tasks = append(tasks, &Task{Kind: Upload, Name: d.Name(), Local: p, Remote: path.Join(remote, filepath.ToSlash(rel)), Size: st.Size()})
			return nil
		})
		if err != nil {
			return nil, err
		}
	case Download:
		var walk func(string, int) error
		walk = func(dir string, depth int) error {
			if depth > 256 {
				return errors.New("目录层级过深")
			}
			fs, err := m.nd.List(ctx, dir, baidu.Order{})
			if err != nil {
				return err
			}
			for _, f := range fs {
				if depth == 0 && f.Path != remote {
					continue
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if !filepath.IsLocal(f.Name) || f.Name == "." || strings.ContainsAny(f.Name, "/\\\x00") || path.Join(dir, f.Name) != f.Path {
					return errors.New("无效的下载路径")
				}
				if f.IsDir {
					if err := walk(f.Path, depth+1); err != nil {
						return err
					}
				} else {
					tasks = append(tasks, &Task{Kind: Download, Name: f.Name, Remote: f.Path, Size: f.Size, MD5: f.MD5})
				}
			}
			return nil
		}
		if err := walk(path.Dir(remote), 0); err != nil {
			return nil, err
		}
	}
	if len(tasks) == 0 {
		return nil, os.ErrNotExist
	}
	m.mu.Lock()
	defer func() { m.mu.Unlock(); m.schedule() }()
	if m.closed || ctx.Err() != nil {
		return nil, context.Canceled
	}
	if kind == Download {
		taken := map[string]bool{}
		for _, t := range m.tasks {
			taken[t.Local] = true
		}
		root := filepath.Join(local, path.Base(remote))
		ext := filepath.Ext(root)
		stem := strings.TrimSuffix(root, ext)
		for i := 0; ; i++ {
			if i > 0 {
				root = stem + " (" + strconv.Itoa(i) + ")" + ext
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			_, err := os.Lstat(root)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
			if err == nil || taken[root] {
				continue
			}
			_, err = os.Lstat(root + partExt)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
			if err != nil {
				break
			}
		}
		for _, t := range tasks {
			t.Local = filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(strings.TrimPrefix(t.Remote, remote), "/")))
			if taken[t.Local] {
				return nil, os.ErrExist
			}
			taken[t.Local] = true
		}
	}
	ids := make([]int64, len(tasks))
	for i, t := range tasks {
		m.add(t)
		ids[i] = t.ID
	}
	m.save()
	return ids, nil
}
