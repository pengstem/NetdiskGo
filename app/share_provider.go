package app

import (
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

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
