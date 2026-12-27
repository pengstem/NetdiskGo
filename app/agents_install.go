package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pengstem/NetdiskGo/internal/mcp"
	"github.com/tailscale/hujson"
)

type agentSetup struct {
	name, file, key, commandPath string
	installed, stale, conflict   bool
	needsRepair, repair          bool
}

func agentTargets() []agentSetup {
	home, e := os.UserHomeDir()
	config, err := os.UserConfigDir()
	if e != nil || err != nil {
		return nil
	}
	codex := cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex"))
	claude := cmp.Or(os.Getenv("CLAUDE_CONFIG_DIR"), home)
	return []agentSetup{
		{name: "Codex", file: filepath.Join(codex, "config.toml")},
		{name: "Claude Code", file: filepath.Join(claude, ".claude.json"), key: "mcpServers"},
		{name: "Cursor", file: filepath.Join(home, ".cursor", "mcp.json"), key: "mcpServers"},
		{name: "VS Code", file: filepath.Join(config, "Code", "User", "mcp.json"), key: "servers"},
		{name: "Claude Desktop", file: filepath.Join(config, "Claude", "claude_desktop_config.json"), key: "mcpServers"},
	}
}

type agentCommand struct {
	Command string   `json:"command" toml:"command"`
	Args    []string `json:"args" toml:"args"`
	EnvVars []string `json:"-" toml:"env_vars"`
	Timeout *float64 `json:"-" toml:"tool_timeout_sec"`
}

func localCommand() agentCommand {
	return agentCommand{Command: mcp.Executable(), Args: []string{"mcp"}}
}

func agentJSON(server any) string {
	b, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"netdiskgo": server}}, "", "  ")
	return string(b)
}

func agentShell() string {
	exe := mcp.Executable()
	if runtime.GOOS == "windows" {
		return "& '" + strings.ReplaceAll(exe, "'", "''") + "' mcp"
	}
	return "'" + strings.ReplaceAll(exe, "'", "'\\''") + "' mcp"
}

func (ag agentSetup) command(data []byte) (*agentCommand, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	if ag.name == "Codex" {
		var config struct {
			Servers map[string]*agentCommand `toml:"mcp_servers"`
		}
		err := toml.Unmarshal(data, &config)
		return config.Servers["netdiskgo"], err
	}
	root, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	ptr := "/" + ag.key
	if v := root.Find(ptr); v != nil && v.Value.Kind() != '{' {
		return nil, errors.New("MCP 配置格式有误")
	}
	entry := root.Find(ptr + "/netdiskgo")
	if entry == nil {
		return nil, nil
	}
	entry.Standardize()
	var cmd agentCommand
	err = json.Unmarshal(entry.Pack(), &cmd)
	return &cmd, err
}

func (ag agentSetup) inspect() agentSetup {
	data, err := os.ReadFile(ag.file)
	if errors.Is(err, os.ErrNotExist) {
		return ag
	}
	cmd, parseErr := ag.command(data)
	if err != nil || parseErr != nil {
		ag.conflict = true
		return ag
	}
	if cmd != nil {
		ag.installed = true
		ag.commandPath = cmd.Command
		ag.conflict = !slices.Equal(cmd.Args, []string{"mcp"}) || cmd.Command == ""
		ag.stale = cmd.Command != mcp.Executable()
		if ag.name == "Codex" && !ag.conflict && !ag.stale {
			ag.needsRepair = len(codexEdits(cmd)) != 0
		}
	}
	return ag
}

func (a *App) scanAgents() {
	g := &a.agents
	if g.service == nil || g.busy != "" {
		return
	}
	srv := g.service
	g.busy = "scan"
	go func() {
		targets := agentTargets()
		for i, ag := range targets {
			targets[i] = ag.inspect()
		}
		a.update(func() {
			if g.service != srv {
				return
			}
			g.setups = targets
			g.busy = ""
			g.revision++
		})
	}()
}

func (a *App) configureAgent(ag agentSetup) {
	g := &a.agents
	if g.service == nil || g.busy != "" {
		return
	}
	srv := g.service
	g.busy = ag.name
	g.revision++
	a.refresh()
	go func() {
		err := ag.configure()
		a.update(func() {
			if g.service != srv {
				return
			}
			g.busy = ""
			if err != nil {
				a.toast(ag.name+" 配置失败："+err.Error(), "error")
			} else {
				a.toast("已更新 "+ag.name+" 配置，请重启该客户端", "success")
			}
			a.scanAgents()
		})
	}()
}

// Only change the entry displayed to the user. Never replace malformed
// configuration or a service using a different command with the same name.
func (ag agentSetup) configure() error {
	original, err := os.ReadFile(ag.file)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return errors.New("无法读取客户端配置")
	}
	cmd, err := ag.command(original)
	if err != nil || ag.conflict || ag.installed != (cmd != nil) || cmd != nil && (!slices.Equal(cmd.Args, []string{"mcp"}) || ag.commandPath != cmd.Command) {
		return errors.New("配置已变化，请刷新后重试")
	}
	if ag.name == "Codex" {
		if ag.repair && (cmd == nil || cmd.Command != mcp.Executable()) {
			return errors.New("仅能修复当前应用的 Codex 配置")
		}
		return configureCodex(ag.installed && !ag.repair, cmd)
	}
	data := original
	if missing || len(bytes.TrimSpace(original)) == 0 {
		data = []byte("{}")
	}
	root, err := hujson.Parse(data)
	if err != nil || root.Value.Kind() != '{' {
		return errors.New("客户端配置格式有误")
	}
	strict := root.IsStandard()
	key := "/" + ag.key
	var edits []map[string]any
	if root.Find(key) == nil {
		edits = append(edits, map[string]any{"op": "add", "path": key, "value": map[string]any{}})
	}
	op := map[string]any{"op": "remove", "path": key + "/netdiskgo"}
	if !ag.installed {
		op["op"] = "add"
		op["value"] = localCommand()
	}
	patch, _ := json.Marshal(append(edits, op))
	if err := root.Patch(patch); err != nil {
		return errors.New("无法合并客户端配置")
	}
	root.Format()
	if strict {
		root.Standardize()
	}
	dir := filepath.Dir(ag.file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".netdiskgo-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(root.Pack())
	closed := tmp.Close()
	if err != nil || closed != nil {
		return errors.New("无法写入客户端配置")
	}
	current, err := os.ReadFile(ag.file)
	if missing && !errors.Is(err, os.ErrNotExist) || !missing && (err != nil || !bytes.Equal(current, original)) {
		return errors.New("客户端配置已变化，请重新操作")
	}
	if st, err := os.Lstat(ag.file); err == nil && !st.Mode().IsRegular() {
		return errors.New("配置文件为链接，请复制配置手动添加")
	}
	return os.Rename(tmp.Name(), ag.file)
}

func configureCodex(remove bool, existing *agentCommand) error {
	// Let Codex edit its own TOML, including profiles and comments.
	exe, err := exec.LookPath("codex")
	if err != nil {
		home, _ := os.UserHomeDir()
		for _, dir := range []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, ".npm-global", "bin"), "/opt/homebrew/bin", "/usr/local/bin"} {
			exe, err = exec.LookPath(filepath.Join(dir, "codex"))
			if err == nil {
				break
			}
		}
	}
	if err != nil {
		return errors.New("未找到 Codex CLI，请安装后重试")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if !remove {
		return writeCodex(ctx, exe, codexEdits(existing))
	}
	cmd := exec.CommandContext(ctx, exe, "mcp", "remove", "netdiskgo")
	cmd.Dir, _ = os.UserHomeDir()
	if err := cmd.Run(); err != nil {
		return errors.New("Codex CLI 未能移除配置")
	}
	return nil
}
