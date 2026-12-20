package app

import (
	"context"
	"errors"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

// Keep per-share tokens bound to the session that opened the link.
type openedShare struct {
	*baidu.Shared
	read func(context.Context, string) ([]baidu.File, error)
	save func(context.Context, []int64, string) error
}

type quarkShares interface {
	OpenShare(context.Context, string, string) (*quark.Shared, error)
	SharedDir(context.Context, *quark.Shared, string) ([]baidu.File, error)
	SaveShared(context.Context, *quark.Shared, []int64, string) error
}

func openFor(ctx context.Context, c diskClient, link, pwd string) (*openedShare, error) {
	switch client := c.(type) {
	case *baidu.Client:
		s, err := client.OpenShare(ctx, link, pwd)
		if err != nil {
			return nil, err
		}
		return &openedShare{s, func(ctx context.Context, dir string) ([]baidu.File, error) {
			return client.SharedDir(ctx, s, dir)
		}, func(ctx context.Context, ids []int64, dest string) error {
			_, err := client.SaveShared(ctx, s, ids, dest)
			return err
		}}, nil
	case quarkShares:
		s, err := client.OpenShare(ctx, link, pwd)
		if err != nil {
			return nil, err
		}
		return &openedShare{&s.Shared, func(ctx context.Context, dir string) ([]baidu.File, error) {
			return client.SharedDir(ctx, s, dir)
		}, func(ctx context.Context, ids []int64, dest string) error {
			return client.SaveShared(ctx, s, ids, dest)
		}}, nil
	}
	return nil, errors.New("当前账号不支持打开分享链接")
}

func (a *App) parseLink(text string) (string, string, bool) {
	if a.isQuark() {
		return quark.ParseShareLink(text)
	}
	return baidu.ParseShareLink(text)
}

func (a *App) linkHint(text string) string {
	if hint := a.otherShareHint(text); hint != "" {
		return hint
	}
	if a.isQuark() {
		return "没有找到 pan.quark.cn 的分享链接"
	}
	return "没有找到 pan.baidu.com 的分享链接"
}

func (a *App) otherShareHint(text string) string {
	if a.isQuark() {
		if _, _, ok := baidu.ParseShareLink(text); ok {
			return "这是百度网盘链接，请切换到百度网盘账号再转存"
		}
	} else if _, _, ok := quark.ParseShareLink(text); ok {
		return "这是夸克网盘链接，请切换到夸克网盘账号再转存"
	}
	return ""
}
