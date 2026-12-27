//go:build !windows

package mcp

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
)

func socketName(dir string) (string, error) {
	root := filepath.Join(dir, "mcp")
	if len(root) > 88 {
		root = filepath.Join("/tmp", fmt.Sprintf("netdiskgo-%d-%.12x", os.Getuid(), sha256.Sum256([]byte(dir))))
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return "", errors.New("MCP 通信目录必须仅当前用户可访问")
	}
	return filepath.Join(root, "app.sock"), nil
}

func listen(dir string) (net.Listener, error) {
	p, err := socketName(dir)
	if err != nil {
		return nil, err
	}
	if st, err := os.Lstat(p); err == nil && st.Mode()&os.ModeSocket != 0 {
		c, e := net.Dial("unix", p)
		if e == nil {
			c.Close()
			return nil, errors.New("已有 NetdiskGo 实例提供 MCP 服务")
		}
		if errors.Is(e, syscall.ECONNREFUSED) {
			if err := os.Remove(p); err != nil {
				return nil, err
			}
		}
	}
	return net.Listen("unix", p)
}
func dial(ctx context.Context, dir string) (net.Conn, error) {
	p, err := socketName(dir)
	if err != nil {
		return nil, err
	}
	return (&net.Dialer{}).DialContext(ctx, "unix", p)
}
