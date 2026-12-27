package mcp

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func Executable() string {
	if runtime.GOOS == "linux" {
		if p := os.Getenv("APPIMAGE"); filepath.IsAbs(p) {
			return p
		}
	}
	p, _ := os.Executable()
	return p
}

func launch() error {
	exe := Executable()
	cmd := exec.Command(exe)
	if runtime.GOOS == "darwin" {
		if i := strings.LastIndex(exe, ".app/Contents/MacOS/"); i >= 0 {
			cmd = exec.Command("/usr/bin/open", "-g", exe[:i+4])
		}
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func transport(c net.Conn) *sdk.IOTransport {
	return &sdk.IOTransport{Reader: c, Writer: c, MaxLineLength: 8 << 20}
}

// Bind the bridge once. Never retry a write or silently follow a new login.
type bridge struct {
	dir     string
	mu      sync.Mutex
	session *sdk.ClientSession
	bound   bool
	stop    context.CancelFunc
}

func (b *bridge) connect(ctx context.Context, ss *sdk.ServerSession, start bool) (*sdk.ClientSession, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.bound {
		return b.session, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	c, err := dial(ctx, b.dir)
	if err != nil && start && launch() == nil {
		for err != nil {
			select {
			case <-ctx.Done():
				return nil, problem("请打开 NetdiskGo，登录并开启 MCP 服务")
			case <-time.After(250 * time.Millisecond):
			}
			c, err = dial(ctx, b.dir)
		}
	}
	if err != nil {
		return nil, problem("无法连接 NetdiskGo，请检查 MCP 设置")
	}
	b.bound = true
	client := sdk.NewClient(&sdk.Implementation{Name: clientName(ss), Version: "1"}, &sdk.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	b.session, err = client.Connect(ctx, transport(c), nil)
	if err != nil {
		c.Close()
		return nil, problem("连接失败，请重新连接 MCP 服务")
	}
	if b.stop != nil {
		session := b.session
		go func() { session.Wait(); b.stop() }()
	}
	return b.session, nil
}

func (b *bridge) call(ctx context.Context, r *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
	cs, err := b.connect(ctx, r.Session, true)
	if err != nil {
		return nil, err
	}
	if cs != nil {
		res, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: r.Params.Name, Arguments: r.Params.Arguments})
		if err == nil {
			return res, nil
		}
	}
	return nil, problem("连接已结束，请重新连接 NetdiskGo。重试写操作前请先核实结果")
}

// Stdio answers discovery without starting the GUI. The first actual call
// may launch the app, but only if access was already enabled.
func Stdio(dir, version, provider string) error {
	if dir == "" {
		return errors.New("找不到 NetdiskGo 数据目录")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := &bridge{dir: dir, stop: cancel}
	s := &Service{Options: Options{Version: version, Provider: provider}, bridge: b}
	srv := s.catalog()
	defer func() {
		cancel()
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.session != nil {
			b.session.Close()
		}
	}()
	err := srv.Run(ctx, &sdk.StdioTransport{MaxLineLength: 8 << 20})
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}
