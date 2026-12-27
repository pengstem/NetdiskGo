package app

import (
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/mcp"
)

func (a *App) agentSettings(t *ui.Theme, p *palette) {
	g := &a.agents
	type view struct {
		srv              *mcp.Service
		rev              uint64
		asking, expanded bool
	}
	ui.DynamicOn(func() view {
		a.revision.Get()
		return view{g.service, g.revision, g.asking, g.expanded}
	}, func(v view) {
		section(t, p, "AI 智能体", func() {
			settingRow(t, p, "MCP 服务", "", a.agentStatus(), func() {
				on := ui.NewSignal(v.srv != nil)
				ui.Switch(on, "").Label("MCP 服务").Disabled(v.asking).OnChange(func() {
					requested := on.Peek()
					if requested {
						on.Set(false)
					}
					a.requestAgents(requested)
				})
			})
			if v.srv == nil {
				return
			}
			for _, ag := range g.setups {
				label, detail := "安装", ""
				switch {
				case ag.conflict:
					label, detail = "不可用", "已有同名服务或配置无法读取"
				case ag.installed:
					label, detail = "移除", "已安装"
					if ag.needsRepair {
						detail = "可补全启动环境或工具超时设置"
					}
					if ag.stale {
						detail = "应用路径已变化，请移除后重新安装"
					}
				}
				if g.busy == ag.name {
					label = "处理中…"
				}
				settingRow(t, p, ag.name, "", detail, func() {
					if ag.needsRepair {
						pill(t, p, "", "修复", false).Label("修复 Codex 配置").Disabled(g.busy != "").OnClick(func() {
							fix := ag
							fix.repair = true
							a.configureAgent(fix)
						})
					}
					pill(t, p, "", label, false).Label(ag.name + " " + label).Disabled(g.busy != "" || ag.conflict).OnClick(func() { a.configureAgent(ag) })
				})
			}
			settingRow(t, p, "其他客户端", "", "标准输入输出（stdio）", func() {
				pill(t, p, "", "复制配置", false).OnClick(func() { a.copy(agentJSON(localCommand()), "已复制 MCP 配置") })
				pill(t, p, "", "复制命令", false).OnClick(func() { a.copy(agentShell(), "已复制 MCP 命令") })
			})
			settingRow(t, p, "Streamable HTTP", "", "仅本机 · 重启服务或切换账号后需重新复制", func() {
				pill(t, p, "", "复制 HTTP 配置", false).OnClick(func() {
					if g.service == v.srv {
						a.copy(agentJSON(v.srv.HTTPConfig()), "配置含访问令牌，请勿外传")
					}
				})
			})
			if n := len(g.activity); n > 0 {
				label := "展开"
				if v.expanded {
					label = "收起"
				}
				latest := g.activity[0]
				settingRow(t, p, "最近活动", "", latest.Client+" · "+latest.Label, func() {
					pill(t, p, "", label, false).OnClick(func() { g.expanded = !g.expanded; a.refresh() })
				})
				if v.expanded {
					for _, act := range g.activity {
						text := act.Label
						if act.Failed {
							text += " · 失败"
						}
						settingRow(t, p, text, "", act.Client+" · "+act.at.Format("15:04:05"), func() {})
					}
				}
			}
		})
	})
}
