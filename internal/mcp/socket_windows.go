package mcp

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func pipe(dir string) (string, string, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", "", err
	}
	sid := u.User.Sid.String()
	return fmt.Sprintf(`\\.\pipe\NetdiskGo-%.16x`, sha256.Sum256([]byte(dir+sid))), "D:P(A;;GA;;;" + sid + ")", nil
}
func listen(dir string) (net.Listener, error) {
	p, acl, err := pipe(dir)
	if err != nil {
		return nil, err
	}
	return winio.ListenPipe(p, &winio.PipeConfig{SecurityDescriptor: acl})
}
func dial(ctx context.Context, dir string) (net.Conn, error) {
	p, _, err := pipe(dir)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return winio.DialPipeContext(ctx, p)
}
