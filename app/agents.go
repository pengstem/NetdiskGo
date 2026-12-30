package app

import (
	"errors"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/pengstem/NetdiskGo/internal/mcp"
)

type agentActivity struct {
	mcp.Event
	at time.Time
}

type agentState struct {
	service  *mcp.Service
	dir      *atomic.Value
	asking   bool
	activity []agentActivity
	setups   []agentSetup
	busy     string
	revision uint64
}

// ServeMCP runs before the single-instance lock and never opens a session
// store. Account credentials remain in the GUI process.
func ServeMCP() error {
	prefs := loadSettings()
	if !prefs.MCP {
		return errors.New("请先在 NetdiskGo 设置中开启 MCP 服务")
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	return mcp.Stdio(dir, version(), providerName(prefs.MCPProvider))
}

func (a *App) stopAgents() {
	if srv := a.agents.service; srv != nil {
		srv.Close()
	}
	a.agents = agentState{}
}

func (a *App) startAgents() {
	if a.isWebDAV() || !a.settings.MCP || a.sess == nil || a.agents.service != nil {
		return
	}
	if a.fake {
		a.settings.MCP = false
		return
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err == nil && dir == "" {
		err = errors.New("找不到用户数据目录")
	}
	session := a.sess
	var srv *mcp.Service
	downloads := new(atomic.Value)
	downloads.Store(a.settings.downloadDir())
	if err == nil {
		srv, err = mcp.Start(mcp.Options{
			Dir: dir, Version: version(), Provider: providerName(session.provider),
			Drive: session.client, User: *session.user, Queue: a.xfer,
			DownloadDir: func() string { return downloads.Load().(string) },
			Changed: func(event mcp.Event) {
				a.update(func() {
					if a.sess != session || a.agents.service != srv {
						return
					}
					a.agentEvent(event)
				})
			},
		})
	}
	if err != nil {
		a.settings.MCP = false
		a.settings.MCPProvider = ""
		a.settings.save()
		a.toast("无法开启 MCP 服务："+err.Error(), "error")
		return
	}
	a.agents.service = srv
	a.agents.dir = downloads
	if a.settings.MCPProvider != session.provider {
		a.settings.MCPProvider = session.provider
		if err := a.settings.save(); err != nil {
			a.stopAgents()
			a.settings.MCP = false
			a.toast("无法保存 MCP 设置："+err.Error(), "error")
			return
		}
	}
}

func (a *App) agentEvent(e mcp.Event) {
	g := &a.agents
	g.revision++
	if e.Tool == "" {
		return
	}
	g.activity = append([]agentActivity{{e, time.Now()}}, g.activity...)
	g.activity = g.activity[:min(len(g.activity), 5)]
	switch e.Tool {
	case "create_share", "cancel_share":
		a.sharesDirty = true
		if a.router.Path() == "/shares" {
			a.loadShares()
		}
	case "add_offline", "manage_offline":
		if a.router.Path() == "/offline" {
			a.loadOffline()
		} else {
			a.offline.loaded = false
			a.offline.version++
		}
		if e.Tool == "add_offline" && !e.Failed {
			for _, l := range a.listings {
				l.read = time.Time{}
			}
			a.reload(a.currentDir())
		}
	case "delete_files", "restore_files", "purge_files", "empty_recycle", "write_text":
		a.recycleDirty = true
		if a.router.Path() == "/recycle" {
			a.loadRecycle()
		}
		fallthrough
	case "save_share", "create_folder", "move_files", "copy_files", "rename_file":
		for _, l := range a.listings {
			l.read = time.Time{}
		}
		a.reload(a.currentDir())
		a.found.query = ""
		go a.loadQuota(a.sess.client)
	}
}

func (a *App) requestAgents(on bool) {
	a.setAgentAccess(on, mygo.Dialog.Message)
}

func (a *App) setAgentAccess(on bool, ask func(mygo.MessageOptions) (mygo.MessageResult, error)) {
	if a.agents.asking || a.sess == nil {
		return
	}
	if !on {
		// Keep recent operations until the account changes or the app exits.
		activity := a.agents.activity
		a.stopAgents()
		a.agents.activity = activity
		a.settings.MCP = false
		a.settings.MCPProvider = ""
		a.applySettings()
		return
	}
	if a.fake {
		a.toast("演示账号不开放 MCP 服务", "info")
		return
	}
	if a.readOnly() {
		a.toast("只读连接不开放 MCP 服务", "info")
		return
	}
	a.agents.asking = true
	a.refresh()
	session, win := a.sess, a.win
	go func() {
		answer, err := ask(mygo.MessageOptions{
			Parent: win, Type: mygo.MessageWarning,
			Message: "允许 AI 智能体完全访问网盘？",
			Detail:  "同一系统用户下的本机程序可读取、修改、分享和永久删除当前网盘的全部文件，也可上传本机文件、下载到本机。NetdiskGo 不会逐次确认。\n\n文件内容可能发送给第三方 AI 服务，错误指令可能造成数据丢失。切换账号后，新连接可访问新账号。\n\n此设置在重启后仍然生效，可随时在设置中关闭。请只连接你信任的客户端。",
			Buttons: []string{"确认开启", "取消"}, DefaultButton: 1, CancelButton: 1, DestructiveButtons: []int{0},
		})
		a.update(func() {
			if a.sess != session || !a.agents.asking {
				return
			}
			a.agents.asking = false
			if err != nil {
				a.toast("无法打开授权提示", "error")
				return
			}
			if answer.Button != 0 {
				return
			}
			a.settings.MCP = true
			a.settings.MCPProvider = session.provider
			if err := a.settings.save(); err != nil {
				a.settings.MCP = false
				a.toast("无法保存 MCP 设置："+err.Error(), "error")
				return
			}
			a.startAgents()
		})
	}()
}

func (a *App) agentStatus() string {
	if a.agents.asking {
		return "等待确认授权"
	}
	if a.agents.service == nil {
		return "允许本机 AI 客户端管理网盘文件"
	}
	clients := a.agents.service.Clients()
	if len(clients) == 0 {
		return "暂无客户端连接"
	}
	return "当前有 " + itoa(len(clients)) + " 个连接"
}
