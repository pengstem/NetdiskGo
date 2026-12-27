package mcp

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/quark"
)

type selectableDrive struct{ Drive }

func (d selectableDrive) InspectOffline(context.Context, string) ([]quark.OfflineFile, error) {
	return []quark.OfflineFile{{Name: "[1].txt", Size: 123, Count: 2}}, nil
}

func (d selectableDrive) AddSelectedOffline(_ context.Context, src, dir string, names []string) (int64, error) {
	if src != "https://example.org/file" || dir != "/文档" || !slices.Equal(names, []string{"[1].txt"}) {
		return 0, problem("wrong selection")
	}
	return 42, nil
}

func (d selectableDrive) Offlines(context.Context) ([]baidu.Offline, error) {
	return []baidu.Offline{{ID: 42, Status: 1, Permille: 425}}, nil
}

func (d selectableDrive) DeleteOffline(_ context.Context, id int64) error {
	if id != 42 {
		return problem("wrong task")
	}
	return nil
}

func TestSelectableOfflineTools(t *testing.T) {
	s, _ := setup(t)
	opts := s.Options
	s.Close()
	opts.Drive = selectableDrive{opts.Drive}
	opts.Provider = "夸克网盘"
	s, err := Start(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, b := sdk.NewInMemoryTransports()
	proxy := &Service{Options: Options{Version: "test", Provider: s.Provider}, bridge: &bridge{dir: s.Dir}}
	go proxy.catalog().Run(t.Context(), a)
	c := client(t, b)
	const src = "https://example.org/file"
	res := call(t, c, "inspect_offline", object{"url": src})
	file := res["items"].([]any)[0].(object)
	added := call(t, c, "add_offline", object{"url": src, "dir": "/文档", "names": []string{file["name"].(string)}})
	res = call(t, c, "list_offline", object{})
	task := res["items"].([]any)[0].(object)
	if added["id"] != "42" || task["id"] != added["id"] || task["percent"] != json.Number("42.5") {
		t.Fatal(added, task)
	}
	call(t, c, "manage_offline", object{"id": task["id"], "action": "delete"})
}
