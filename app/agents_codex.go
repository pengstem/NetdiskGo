package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"

	"github.com/pengstem/NetdiskGo/internal/mcp"
)

// Pass names, never values. Wayland displays, Xauthority and the session
// bus can all change between logins. Do not pin them in config.toml.
var desktopEnv = []string{"DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR", "DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY", "XDG_SESSION_TYPE", "XDG_CURRENT_DESKTOP", "LANG", "LC_ALL", "XDG_CONFIG_HOME"}

type codexEdit struct {
	Key      string `json:"keyPath"`
	Value    any    `json:"value"`
	Strategy string `json:"mergeStrategy"`
}

func codexEdits(cmd *agentCommand) []codexEdit {
	var edits []codexEdit
	set := func(key string, v any) {
		edits = append(edits, codexEdit{"mcp_servers.netdiskgo." + key, v, "replace"})
	}
	if cmd == nil {
		set("command", mcp.Executable())
		set("args", []string{"mcp"})
		cmd = &agentCommand{}
	}
	// Leave an explicit user timeout alone.
	if cmd.Timeout == nil {
		set("tool_timeout_sec", 210)
	}
	if runtime.GOOS == "linux" {
		env := slices.Clone(cmd.EnvVars)
		for _, name := range desktopEnv {
			if !slices.Contains(env, name) {
				env = append(env, name)
			}
		}
		if len(env) != len(cmd.EnvVars) {
			set("env_vars", env)
		}
	}
	return edits
}

// The mcp add CLI only supports literal --env values. Let Codex update
// the individual keys atomically, retaining comments and other servers.
func writeCodex(ctx context.Context, exe string, edits []codexEdit) error {
	if len(edits) == 0 {
		return nil
	}
	fail := errors.New("Codex 未能更新 MCP 配置，请检查 Codex CLI 版本和配置文件")
	cmd := exec.CommandContext(ctx, exe, "app-server")
	cmd.Dir, _ = os.UserHomeDir()
	in, err := cmd.StdinPipe()
	if err != nil {
		return fail
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fail
	}
	if cmd.Start() != nil {
		return fail
	}
	defer func() { in.Close(); cmd.Wait() }()
	enc, dec := json.NewEncoder(in), json.NewDecoder(out)
	call := func(id int, method string, params any) bool {
		req := map[string]any{"method": method, "params": params}
		if id != 0 {
			req["id"] = id
		}
		if enc.Encode(req) != nil {
			return false
		}
		for id != 0 {
			var reply struct {
				ID     int
				Result json.RawMessage
				Error  json.RawMessage
			}
			if dec.Decode(&reply) != nil {
				return false
			}
			if reply.ID == id {
				return len(reply.Error) == 0 && len(reply.Result) > 0
			}
		}
		return true
	}
	if !call(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "netdiskgo", "version": version()}}) ||
		!call(0, "initialized", struct{}{}) || !call(2, "config/batchWrite", map[string]any{"edits": edits}) {
		return fail
	}
	return nil
}
