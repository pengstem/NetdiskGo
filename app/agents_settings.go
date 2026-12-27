package app

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/mcp"
)

func (a *App) agentSettings(t *ui.Theme, p *palette) {
	g := &a.agents
	type view struct {
		srv    *mcp.Service
		rev    uint64
		asking bool
	}
	section(t, p, "AI 智能体", func() {
		ui.DynamicOn(func() view {
			a.revision.Get()
			return view{g.service, g.revision, g.asking}
		}, func(v view) {
			settingRow(t, p, "MCP 服务", "", a.agentStatus(), func() {
				if v.srv != nil {
					iconButton(t, p, "settings", "配置客户端").OnClick(func() {
						a.scanAgents()
						a.ask(dlgAgentClients, "", nil)
					})
				}
				on := ui.NewSignal(v.srv != nil)
				ui.Switch(on, "").Label("MCP 服务").Disabled(v.asking).OnChange(func() {
					requested := on.Peek()
					if requested {
						on.Set(false)
					}
					a.requestAgents(requested)
				})
			})
			detail := "暂无记录"
			if len(g.activity) > 0 {
				last := g.activity[0]
				detail = last.title() + " · " + last.at.Format("15:04")
			}
			settingRow(t, p, "操作历史", "", detail, func() {
				pill(t, p, "", "查看", false).Label("查看操作历史").Disabled(len(g.activity) == 0).OnClick(func() {
					a.ask(dlgAgentHistory, "", nil)
				})
			})
		})
	})
}

func (act agentActivity) title() string {
	if act.Failed {
		return act.Label + " · 失败"
	}
	return act.Label
}

func (a *App) agentDialog(t *ui.Theme, p *palette) {
	g := &a.agents
	history := a.dlg.kind == dlgAgentHistory
	if history {
		dialogTitle(t, "操作历史", "")
	} else {
		dialogTitle(t, "配置客户端", "")
	}
	ui.DynamicOn(func() uint64 { a.revision.Get(); return g.revision }, func(uint64) {
		if !history && g.service != nil {
			if clients := g.service.Clients(); len(clients) > 0 {
				names := "已连接 " + strings.Join(clients, "、")
				wholeOnHover(ui.Text(names).Style(style.SingleLine(true), style.TextColor(t.TextMuted)), names)
			}
		}
		group(p).Style(style.Padding(0, 12)).Dividers(style.Rule{Width: 1, Color: p.Hairline}).Children(func() {
			if history {
				for _, act := range g.activity {
					settingRow(t, p, act.title(), "", act.Client, func() {
						figure(act.at.Format("01-02 15:04:05")).Style(style.FontSize(12), style.TextColor(t.TextMuted))
					})
				}
				return
			}
			if len(g.setups) == 0 && g.busy == "scan" {
				ui.Spinner().Label("正在读取客户端配置")
			}
			for _, ag := range g.setups {
				a.agentClientRow(t, p, ag)
			}
		})
	})
	ui.Row().Style(style.Align(style.Center)).Children(func() {
		if !history {
			srv := g.service
			menuButton(pill(t, p, "chevron-down", "其他客户端", false), func(m *ui.Menu) {
				m.Item("复制配置").OnClick(func() { a.copy(agentJSON(localCommand()), "已复制 MCP 配置") })
				m.Item("复制命令").OnClick(func() { a.copy(agentShell(), "已复制 MCP 命令") })
				m.Separator()
				m.Item("复制 HTTP 配置").OnClick(func() {
					if srv != nil && g.service == srv {
						a.copy(agentJSON(srv.HTTPConfig()), "配置含访问令牌，请勿外传。重启服务或切换账号后需重新复制")
					}
				})
			})
		}
		ui.Box().Style(style.Grow(1))
		pill(t, p, "", "完成", true).AutoFocus().OnClick(a.cancelDialog)
	})
}

func (a *App) agentClientRow(t *ui.Theme, p *palette, ag agentSetup) {
	busy := a.agents.busy
	label, detail := "添加", ""
	switch {
	case ag.conflict:
		label, detail = "不可用", "已有同名服务或无法读取配置"
	case ag.installed:
		label = "移除"
		if ag.stale {
			detail = "应用位置已变，请移除后重新添加"
		}
	}
	if busy == ag.name {
		label = "处理中…"
	}
	settingRow(t, p, ag.name, "", detail, func() {
		if ag.needsRepair {
			pill(t, p, "", "修复", false).Label("修复 Codex 配置").Disabled(busy != "").OnClick(func() {
				fix := ag
				fix.repair = true
				a.configureAgent(fix)
			})
		}
		pill(t, p, "", label, false).Label(ag.name + " " + label).Disabled(busy != "" || ag.conflict).OnClick(func() { a.configureAgent(ag) })
	})
}
