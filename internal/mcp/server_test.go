package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

func setup(t *testing.T) (*Service, *fakepan.Server) {
	t.Helper()
	pan := fakepan.New()
	t.Cleanup(pan.Close)
	drive := baidu.OpenAt(baidu.Credentials{BDUSS: "not-for-model"}, pan.URL)
	q := transfer.New(drive, baidu.Expired, "")
	t.Cleanup(q.Close)
	dir := t.TempDir()
	svc, err := Start(Options{Dir: dir, Provider: "百度网盘", Drive: drive, Queue: q, Version: "test", DownloadDir: func() string { return dir }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	return svc, pan
}

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func client(t *testing.T, tr sdk.Transport) *sdk.ClientSession {
	t.Helper()
	c, err := sdk.NewClient(&sdk.Implementation{Name: "tester", Version: "1"}, nil).Connect(t.Context(), tr, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}
func call(t *testing.T, c *sdk.ClientSession, name string, args object) object {
	t.Helper()
	res, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(name, err)
	}
	if res.IsError {
		t.Fatal(name, res.Content[0].(*sdk.TextContent).Text)
	}
	data, _ := json.Marshal(res)
	if strings.Contains(string(data), "not-for-model") || strings.Contains(string(data), "locatedownload") {
		t.Fatal("leaked credentials")
	}
	v, _ := res.StructuredContent.(map[string]any)
	return v
}
func TestBridge(t *testing.T) {
	s, pan := setup(t)
	a, b := sdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	proxy := &Service{Options: Options{Version: "test", Provider: s.Provider}, bridge: &bridge{dir: s.Dir}}
	go proxy.catalog().Run(ctx, a)
	c := client(t, b)
	tools, err := c.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 30 {
		t.Fatal(tools, err)
	}
	call(t, c, "get_account", object{})
	res := call(t, c, "list_files", object{"limit": 1})
	if len(res["items"].([]any)) != 1 {
		t.Fatal(res)
	}
	res = call(t, c, "search_files", object{"query": "读我", "dir": "/文档"})
	if len(res["items"].([]any)) != 1 {
		t.Fatal(res)
	}
	call(t, c, "create_folder", object{"path": "/mcp"})
	call(t, c, "write_text", object{"path": "/mcp/a", "text": "中a文"})
	res = call(t, c, "read_text", object{"path": "/mcp/a", "length": 5})
	if res["text"] != "中a" || res["truncated"] != true {
		t.Fatal(res)
	}
	call(t, c, "write_text", object{"path": "/mcp/a", "mode": "append", "text": "!"})
	if string(pan.Data("/mcp/a")) != "中a文!" {
		t.Fatal("append")
	}
	call(t, c, "rename_file", object{"path": "/mcp/a", "name": "b"})
	call(t, c, "copy_files", object{"paths": []string{"/mcp/b"}, "dir": "/"})
	call(t, c, "move_files", object{"paths": []string{"/b"}, "dir": "/文档"})
	call(t, c, "get_file_info", object{"path": "/文档/b"})
	call(t, c, "delete_files", object{"paths": []string{"/文档/b"}})
	res = call(t, c, "list_recycle", object{})
	ids := []any{res["items"].([]any)[0].(object)["id"]}
	call(t, c, "restore_files", object{"ids": ids})
	if !pan.Exists("/文档/b") {
		t.Fatal("restore")
	}
	call(t, c, "delete_files", object{"paths": []string{"/文档/b"}})
	call(t, c, "purge_files", object{"ids": ids})
	call(t, c, "empty_recycle", object{})
	res = call(t, c, "create_share", object{"paths": []string{"/mcp/b"}})
	if res["link"] == "" {
		t.Fatal(res)
	}
	res = call(t, c, "list_shares", object{})
	call(t, c, "cancel_share", object{"ids": []any{res["items"].([]any)[0].(object)["id"]}})
	share := object{"link": fakepan.DemoShare, "password": fakepan.DemoSharePwd, "dir": "/分享的旅行照片"}
	res = call(t, c, "open_share", share)
	share["ids"] = []any{res["items"].([]any)[0].(object)["id"]}
	share["destination"] = "/mcp"
	call(t, c, "save_share", share)
	call(t, c, "add_offline", object{"url": "https://example.org/file", "dir": "/"})
	res = call(t, c, "list_offline", object{})
	call(t, c, "manage_offline", object{"id": res["items"].([]any)[0].(object)["id"], "action": "cancel"})
	res = call(t, c, "read_document", object{"path": "/文档/预算.xlsx"})
	if res["text"] == nil {
		t.Fatal(res)
	}
	call(t, c, "read_document", object{"path": "/文档/年度报告.pdf"})
	call(t, c, "read_image", object{"path": "/照片/IMG_2310.jpg"})
	s.Queue.Hold()
	local := filepath.Join(t.TempDir(), "example.txt")
	if err := os.WriteFile(local, []byte("example"), 0600); err != nil {
		t.Fatal(err)
	}
	call(t, c, "upload", object{"local": local, "dir": "/mcp"})
	call(t, c, "download", object{"path": "/mcp/b"})
	res = call(t, c, "list_transfers", object{})
	if len(res["items"].([]any)) != 2 {
		t.Fatal(res)
	}
	call(t, c, "manage_transfer", object{"action": "pause", "id": "2"})
	call(t, c, "manage_transfer", object{"action": "resume", "id": "2"})
	s.Queue.Unhold()
	for attempt := 0; attempt < 300; attempt++ {
		if pan.Exists("/mcp/example.txt") {
			if data, _ := os.ReadFile(filepath.Join(s.Dir, "b")); string(data) == "中a文!" {
				break
			}
		}
		if attempt == 299 {
			t.Fatal(s.Queue.Tasks())
		}
		time.Sleep(time.Millisecond * 10)
	}
	s.Close()
	r, err := c.CallTool(ctx, &sdk.CallToolParams{Name: "get_account"})
	if err == nil && !r.IsError {
		t.Fatal("stale stdio client")
	}
}

func TestHTTP(t *testing.T) {
	s, _ := setup(t)
	for _, test := range []struct {
		host, origin, token string
		status              int
	}{
		{"", "", "", 401}, {"", "https://example.org", s.token, 403}, {"example.org", "", s.token, 403},
	} {
		req, _ := http.NewRequest("GET", s.endpoint, nil)
		req.Host = test.host
		if test.origin != "" {
			req.Header.Set("Origin", test.origin)
		}
		req.Header.Set("Authorization", "Bearer "+test.token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != test.status {
			t.Fatal(res.Status)
		}
	}
	c := client(t, &sdk.StreamableClientTransport{Endpoint: s.endpoint, HTTPClient: &http.Client{Transport: bearer{s.token}}, MaxRetries: -1})
	call(t, c, "list_files", object{})
	bad, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: "delete_files", Arguments: object{"paths": []string{"/"}}})
	if err != nil || !bad.IsError {
		t.Fatal("deleted root")
	}
	req := httptest.NewRequest("GET", s.endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+s.token)
	w := httptest.NewRecorder()
	s.authorize(req.Host, nil).ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("non-local request accepted")
	}
}

func TestStdio(t *testing.T) {
	if dir := os.Getenv("NETDISKGO_TEST_STDIO"); dir != "" {
		if Stdio(dir, "test", "夸克网盘") != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	s, _ := setup(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestStdio$")
	cmd.Env = append(os.Environ(), "NETDISKGO_TEST_STDIO="+s.Dir)
	c := client(t, &sdk.CommandTransport{Command: cmd})
	tools, err := c.ListTools(t.Context(), nil)
	if err != nil || len(tools.Tools) != 30 {
		t.Fatal(tools, err)
	}
	r := call(t, c, "list_files", object{"dir": "/文档"})
	if r["items"] == nil {
		t.Fatal(r)
	}
}

func TestSessionReplacement(t *testing.T) {
	s, _ := setup(t)
	conn, err := dial(t.Context(), s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	old := client(t, transport(conn))
	call(t, old, "get_account", object{})
	s.Close()
	if conn, err := dial(t.Context(), s.Dir); err == nil {
		conn.Close()
		t.Fatal("socket still listening")
	}
	opts := s.Options
	opts.Provider = "夸克网盘"
	opts.Drive = struct{ Drive }{opts.Drive}
	opts.User.Name = "another"
	next, err := Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if s.token == next.token {
		t.Fatal("did not rotate HTTP token")
	}
	stale, err := old.CallTool(t.Context(), &sdk.CallToolParams{Name: "get_account"})
	if err == nil && !stale.IsError {
		t.Fatal("old connection survived")
	}
	req, err := http.NewRequest("GET", next.endpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 401 {
		t.Fatal("old token accepted")
	}
	conn, err = dial(t.Context(), s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	c := client(t, transport(conn))
	list, err := c.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 30 {
		t.Fatal("unexpected Quark tool catalog", err)
	}
	if call(t, c, "get_account", object{})["name"] != "another" {
		t.Fatal("wrong account")
	}
	call(t, c, "write_text", object{"path": "/README.md", "text": "更新", "mode": "overwrite"})
	if call(t, c, "read_text", object{"path": "/README.md"})["text"] != "更新" {
		t.Fatal("failed to replace")
	}
}

func TestBoundaries(t *testing.T) {
	s, pan := setup(t)
	conn, err := dial(t.Context(), s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	c := client(t, transport(conn))
	pan.Add(fakepan.Node{Path: "/big.txt", Data: []byte(strings.Repeat("网", 30000))})
	r := call(t, c, "read_text", object{"path": "/big.txt", "length": 1000000})
	if len(r["text"].(string)) != 65535 || r["truncated"] != true {
		t.Fatal("bad UTF-8 truncation")
	}
	r = call(t, c, "read_text", object{"path": "/big.txt", "offset": r["next_offset"]})
	if len(r["text"].(string)) != 90000-65535 || r["truncated"] != false {
		t.Fatal("bad continuation")
	}
	r = call(t, c, "read_document", object{"path": "/文档/年度报告.pdf", "page": 2})
	if !strings.Contains(r["text"].(string), "Page 2") {
		t.Fatal(r)
	}
	for name, args := range map[string]object{
		"read_text":     {"path": "/big.txt", "offset": 1},
		"write_text":    {"path": "/big.txt", "text": "unexpected"},
		"upload":        {"local": s.Dir, "dir": "/"},
		"rename_file":   {"path": "/big.txt", "name": "../other"},
		"move_files":    {"paths": []string{"/文档"}, "dir": "/文档/child"},
		"create_folder": {"path": "/../escape"},
	} {
		result, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
		if err != nil || !result.IsError {
			t.Fatal(name, err)
		}
	}
}

func TestSMSVerification(t *testing.T) {
	s, pan := setup(t)
	a, b := sdk.NewInMemoryTransports()
	go s.catalog().Run(t.Context(), a)
	cli := client(t, b)
	c := s.Drive.(*baidu.Client)
	pan.RequireSMS()
	started, finish := make(chan struct{}), make(chan struct{})
	c.OnVerification(func(ctx context.Context, v *baidu.Verification) error {
		if !v.MCP {
			t.Error("missing MCP source")
		}
		close(started)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-finish:
		}
		if err := v.Send(ctx); err != nil {
			return err
		}
		return v.Confirm(ctx, "123456")
	})
	done := make(chan bool, 1)
	go func() {
		res, err := cli.CallTool(t.Context(), &sdk.CallToolParams{Name: "purge_files", Arguments: object{"ids": []string{"123"}}})
		done <- err == nil && !res.IsError
	}()
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("verification not requested")
	}
	status := call(t, cli, "get_verification_status", object{})
	close(finish)
	if len(status) != 1 || status["pending"] != true || !<-done {
		t.Fatal(status)
	}
	if call(t, cli, "get_verification_status", object{})["pending"] != false {
		t.Fatal("still verifying")
	}
}
