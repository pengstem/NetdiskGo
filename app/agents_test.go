package app

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/pengstem/NetdiskGo/internal/mcp"
)

func TestAgentConfig(t *testing.T) {
	for _, tc := range []struct{ name, key, input string }{
		{"Claude Code", "mcpServers", `{"theme":"dark","mcpServers":{"other":{"command":"other"}}}`},
		{"Claude Desktop", "mcpServers", `{"preferences":{},"other":42}`},
		{"VS Code", "servers", "{\n// preserve\n\"servers\":{\"other\":{},},\n}"},
		{"Cursor", "mcpServers", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "mcp.json")
			if tc.input != "" {
				if err := os.WriteFile(f, []byte(tc.input), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ag := agentSetup{name: tc.name, key: tc.key, file: f}
			for _, remove := range []bool{false, true} {
				status := ag.inspect()
				if status.installed != remove || status.conflict || status.stale {
					t.Fatal(status)
				}
				if err := status.configure(); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				if tc.name == "VS Code" {
					if !bytes.Contains(data, []byte("// preserve")) {
						t.Fatal("lost comment")
					}
				} else if !json.Valid(data) {
					t.Fatal("invalid JSON")
				}
				if tc.input != "" && !bytes.Contains(data, []byte("other")) {
					t.Fatal("lost another setting")
				}
			}
			if ag.inspect().installed {
				t.Fatal("not removed")
			}
		})
	}
}

func TestAgentConfigConflict(t *testing.T) {
	for _, data := range []string{`{"mcpServers":{"netdiskgo":{"url":"https://example.org"}}}`, `{bad`} {
		f := filepath.Join(t.TempDir(), "mcp.json")
		if err := os.WriteFile(f, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		ag := (agentSetup{file: f, key: "mcpServers"}).inspect()
		if !ag.conflict || ag.configure() == nil {
			t.Fatal(ag)
		}
		if b, _ := os.ReadFile(f); string(b) != data {
			t.Fatal("rewrote config")
		}
	}
}
func TestAgentCodexConfig(t *testing.T) {
	if _, err := exec.LookPath("codex"); err != nil {
		t.Skip("requires Codex CLI")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", home)
	ag := agentTargets()[0]
	if err := os.WriteFile(ag.file, []byte("[mcp_servers.other]\ncommand = 'other'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, remove := range []bool{false, true} {
		state := ag.inspect()
		if state.installed != remove || state.conflict || state.stale {
			t.Fatal(state)
		}
		if err := state.configure(); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(ag.file)
		if !bytes.Contains(b, []byte("mcp_servers.other")) {
			t.Fatal("removed unrelated service")
		}
	}
	if ag.inspect().installed {
		t.Fatal("not removed")
	}
}

func TestAgentSettings(t *testing.T) {
	dir := t.TempDir()
	old, _ := mygo.App.Path(mygo.PathUserData)
	mygo.App.SetPath(mygo.PathUserData, dir)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, old) })
	a, tt, _ := signedIn(t)
	if a.agents.service != nil || loadSettings().MCP || ServeMCP() == nil {
		t.Fatal("service enabled by default")
	}
	tt.Resize(1180, 1600)
	a.router.Push("/settings")
	waitFor(t, tt, "MCP 服务")
	tt.Advance(time.Second)
	waitFor(t, tt, "操作历史")
	if tt.HasText("配置客户端") || tt.HasText("复制配置") {
		t.Fatal("showing disabled controls")
	}
	a.fake = false
	ask := func(button int) {
		t.Helper()
		a.setAgentAccess(true, func(opts mygo.MessageOptions) (mygo.MessageResult, error) {
			if opts.Type != mygo.MessageWarning || opts.DefaultButton != 1 || opts.CancelButton != 1 {
				t.Error("expected warning with safe default")
			}
			return mygo.MessageResult{Button: button}, nil
		})
		waitUntil(t, tt, "MCP authorization", func() bool { return !a.agents.asking })
	}
	ask(1)
	if a.agents.service != nil || loadSettings().MCP {
		t.Fatal("cancelling enabled MCP")
	}
	ask(0)
	if !loadSettings().MCP {
		t.Fatal("confirmation was not saved")
	}
	a.fake = true
	if a.agents.service == nil {
		t.Fatal("no service")
	}
	t.Cleanup(a.stopAgents)
	waitFor(t, tt, "配置客户端")
	if tt.HasText("Claude Desktop") || tt.HasText("复制配置") || len(a.agents.setups) != 0 {
		t.Fatal("client setup should wait for the dialog")
	}
	mustClick(t, tt, "配置客户端")
	waitFor(t, tt, "Claude Desktop")
	if tt.HasText("复制配置") {
		t.Fatal("manual configuration shown by default")
	}
	tt.Advance(time.Second)
	mustClick(t, tt, "其他客户端")
	labels := menuLabels(tt)
	for _, label := range []string{"复制配置", "复制命令", "复制 HTTP 配置"} {
		if !slices.Contains(labels, label) {
			t.Fatalf("missing %s in %v", label, labels)
		}
	}
	if err := chooseMenu(tt, "复制命令"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "完成")
	tt.Advance(time.Second)
	a.agentEvent(mcp.Event{Client: "client", Tool: "list_files", Label: "浏览目录"})
	a.refresh()
	waitFor(t, tt, "浏览目录 · "+a.agents.activity[0].at.Format("15:04"))
	if tt.HasText("client") || tt.HasText("Claude Desktop") {
		t.Fatal("settings leaked client details")
	}
	tt.Advance(300 * time.Millisecond)
	mustClick(t, tt, "查看操作历史")
	waitFor(t, tt, "client")
	a.agentEvent(mcp.Event{Client: "client", Tool: "list_files", Label: "浏览目录", Failed: true})
	a.refresh()
	waitFor(t, tt, "浏览目录 · 失败")
	mustClick(t, tt, "完成")
	tt.Advance(time.Second)
	a.requestAgents(false)
	tt.Advance(time.Second)
	if a.agents.service != nil || tt.HasText("配置客户端") || loadSettings().MCP {
		t.Fatal("failed to disable MCP")
	}
	mustClick(t, tt, "查看操作历史")
	waitFor(t, tt, "浏览目录 · 失败")
	a.stopAgents()
	if len(a.agents.activity) != 0 {
		t.Fatal("history carried across sessions")
	}
}

func TestRepairCodex(t *testing.T) {
	if _, err := exec.LookPath("codex"); err != nil {
		t.Skip("requires Codex CLI")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", home)
	ag := agentTargets()[0]
	exe, _ := json.Marshal(mcp.Executable())
	original := `# user comment
[mcp_servers.netdiskgo]
command = ` + string(exe) + `
args = ["mcp"]
env_vars = ["CUSTOM"]
[mcp_servers.other]
command = "preserve"
`
	if err := os.WriteFile(ag.file, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	ag = ag.inspect()
	if !ag.installed || !ag.needsRepair || ag.conflict {
		t.Fatal(ag)
	}
	ag.repair = true
	if err := ag.configure(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(ag.file)
	if err != nil {
		t.Fatal(err)
	}
	cmd, err := ag.command(data)
	if err != nil || cmd == nil || cmd.Timeout == nil || *cmd.Timeout != 210 || !slices.Contains(cmd.EnvVars, "CUSTOM") || !bytes.Contains(data, []byte("user comment")) || !bytes.Contains(data, []byte("preserve")) {
		t.Fatal(err, string(data))
	}
	if runtime.GOOS == "linux" {
		for _, name := range desktopEnv {
			if !slices.Contains(cmd.EnvVars, name) {
				t.Fatal(name)
			}
		}
	}
	if edits := codexEdits(cmd); len(edits) != 0 {
		t.Fatal(edits)
	}
}

func TestCodexPreservesCustomTimeout(t *testing.T) {
	cmd, err := (agentSetup{name: "Codex"}).command([]byte(`[mcp_servers.netdiskgo]
command = "netdiskgo"
args = ["mcp"]
tool_timeout_sec = 300
`))
	if err != nil || cmd == nil || cmd.Timeout == nil || *cmd.Timeout != 300 {
		t.Fatal(cmd, err)
	}
	for _, edit := range codexEdits(cmd) {
		if edit.Key != "mcp_servers.netdiskgo.env_vars" {
			t.Fatalf("unexpected edit: %+v", edit)
		}
	}
}
