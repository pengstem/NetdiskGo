package quark

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

const sharePage = drive + "/share/sharepage/"

var (
	shareLinkRE = regexp.MustCompile(`(?i)(?:^|[^a-z0-9./_@-])(?:https?://)?pan\.quark\.cn/s/([a-z0-9_-]{1,64})(?:\?([a-z0-9%_.~=&+-]*))?`)
	shareCodeRE = regexp.MustCompile(`(?i)(?:提取码|访问码|密码|passcode)\s*[:：=]?\s*([a-z0-9]{4})\b`)
)

// ParseShareLink accepts both a URL and the text copied by Quark. Only the
// share ID is used to construct requests, never a pasted hostname or path.
func ParseShareLink(text string) (link, pwd string, ok bool) {
	m := shareLinkRE.FindStringSubmatchIndex(text)
	if m == nil {
		return "", "", false
	}
	link = pan + "/s/" + text[m[2]:m[3]]
	if m[4] >= 0 {
		query, _ := url.ParseQuery(text[m[4]:m[5]])
		for _, k := range []string{"pwd", "passcode", "code"} {
			if v := query.Get(k); baidu.ValidShareCode(v) {
				return link, v, true
			}
		}
	}
	// Don't use an extraction code belonging to the next link.
	tail := text[m[1]:]
	if i := strings.Index(tail, "://"); i >= 0 {
		tail = tail[:i]
	}
	if code := shareCodeRE.FindStringSubmatch(tail); code != nil {
		pwd = code[1]
	} else if before := text[:m[0]]; !strings.Contains(before, "://") {
		if code := shareCodeRE.FindStringSubmatch(before); code != nil {
			pwd = code[1]
		}
	}
	return link, pwd, true
}

func shareError(code string) error {
	switch code {
	case "41007", "41008", "41009", "24000":
		return baidu.ErrSharePassword
	case "41004", "41006", "41010", "41011", "41012", "24001", "40401":
		return baidu.ErrShareGone
	}
	return nil
}

// sharedLink keeps the share's FIDs and per-file save tokens separate from the
// account's own directory index. Several folder reads may be in flight.
type sharedLink struct {
	baidu.Shared
	client    *Client
	id, token string
	mu        sync.Mutex
	dirs      map[string]string
	items     map[int64]shareItem
}

type shareItem struct {
	fid, token, parent, path string
}

func (c *Client) OpenShare(ctx context.Context, link, pwd string) (*baidu.Shared, error) {
	link, parsed, ok := ParseShareLink(link)
	if !ok {
		return nil, errors.New("没有找到夸克网盘分享链接")
	}
	if pwd == "" {
		pwd = parsed
	}
	id := path.Base(link)
	var r response[struct {
		Stoken string
		Author struct {
			Name   string `json:"nick_name"`
			Avatar string `json:"avatar_url"`
		}
	}]
	if err := c.api(ctx, sharePage+"token", nil, map[string]string{"pwd_id": id, "passcode": pwd}, &r); err != nil {
		return nil, err
	}
	if r.Data.Stoken == "" {
		return nil, errors.New("夸克未返回分享凭据，请重新打开链接")
	}
	s := &sharedLink{client: c,
		Shared: baidu.Shared{Link: link, Owner: r.Data.Author.Name, Avatar: imageURL(r.Data.Author.Avatar)},
		id:     id, token: r.Data.Stoken, dirs: map[string]string{"/": "0"}, items: map[int64]shareItem{},
	}
	s.ShareAccess = s
	fs, err := s.ReadDir(ctx, "/")
	if err != nil {
		return nil, err
	}
	s.Files = fs
	return &s.Shared, nil
}

func (s *sharedLink) ReadDir(ctx context.Context, dir string) ([]baidu.File, error) {
	s.mu.Lock()
	parent := s.dirs[dir]
	s.mu.Unlock()
	if parent == "" {
		return nil, errors.New("请重新打开分享目录")
	}
	type sharedEntry struct {
		entry
		Token string `json:"share_fid_token"`
	}
	req := listRequest{size: 100, query: url.Values{
		"pwd_id": {s.id}, "stoken": {s.token}, "pdir_fid": {parent}, "force": {"0"},
	}}
	var files []baidu.File
	items := map[int64]shareItem{}
	dirs := map[string]string{}
	errChanged := errors.New("分享内容已变化，请重新打开链接")
	_, err := remote.Pages(req.size, 0, errChanged, func(page int) ([]sharedEntry, int, error) {
		var r struct {
			Data struct {
				Owner json.RawMessage `json:"is_owner"`
				Share struct {
					Created    int64 `json:"created_at"`
					Expires    int64 `json:"expired_at"`
					ExpiryType int   `json:"expired_type"`
				}
				List []sharedEntry
			}
			pagination
		}
		q := req.params(page)
		if parent == "0" && page == 1 {
			q.Set("_fetch_share", "1")
			defer q.Del("_fetch_share")
		}
		if err := s.client.api(ctx, sharePage+"detail", q, nil, &r); err != nil {
			return nil, 0, err
		}
		if r.Data.List == nil {
			return nil, 0, errors.New("夸克未返回分享文件列表")
		}
		if parent == "0" && page == 1 {
			s.Mine = string(r.Data.Owner) == "1" || string(r.Data.Owner) == "true"
			s.Created = r.Data.Share.Created / 1000
			if r.Data.Share.ExpiryType != 1 {
				s.Expires = r.Data.Share.Expires / 1000
			}
		}
		return r.Data.List, r.Metadata.Total, nil
	}, func(entries []sharedEntry) (int, error) {
		for _, e := range entries {
			f, err := e.file(dir)
			if err != nil {
				return 0, err
			}
			if _, ok := items[f.FsID]; ok {
				continue
			}
			files = append(files, f)
			items[f.FsID] = shareItem{e.FID, e.Token, parent, f.Path}
			if f.IsDir {
				dirs[f.Path] = e.FID
			}
		}
		return len(files), nil
	})
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.Copy(s.items, items)
	maps.Copy(s.dirs, dirs)
	return files, nil
}

func (s *sharedLink) selection(ids []int64) ([]shareItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	chosen := make(map[string]bool, len(ids))
	for _, id := range ids {
		item, ok := s.items[id]
		if !ok {
			return nil, errors.New("分享内容已变化，请重新打开链接")
		}
		chosen[item.path] = true
	}
	selected := make([]shareItem, 0, len(ids))
	// Selecting both a directory and a child should only save the tree once.
	for _, id := range ids {
		item := s.items[id]
		for p := path.Dir(item.path); p != "/"; p = path.Dir(p) {
			if chosen[p] {
				delete(chosen, item.path)
				break
			}
		}
		if chosen[item.path] {
			if item.token == "" {
				return nil, errors.New("缺少文件转存凭据，请重新打开分享链接")
			}
			selected = append(selected, item)
		}
	}
	if len(selected) == 0 {
		return nil, errors.New("分享中没有可保存的文件")
	}
	return selected, nil
}

func (s *sharedLink) SaveFiles(ctx context.Context, ids []int64, dir string) error {
	c := s.client
	items, err := s.selection(ids)
	if err != nil {
		return err
	}
	to, err := c.resolve(ctx, dir)
	if err != nil {
		return err
	}
	parent := items[0].parent
	fids, tokens := make([]string, len(items)), make([]string, len(items))
	for i, item := range items {
		fids[i], tokens[i] = item.fid, item.token
		if item.parent != parent {
			parent = "0"
		}
	}
	body := map[string]any{
		"pwd_id": s.id, "stoken": s.token, "scene": "link",
		"pdir_fid": parent, "to_pdir_fid": to, "fid_list": fids, "fid_token_list": tokens,
	}
	var r response[operationResult]
	if err := c.api(ctx, sharePage+"save", nil, body, &r); err != nil {
		return err
	}
	if r.Data.Task == "" {
		return errors.New("夸克未返回转存任务，请先检查目标目录")
	}
	_, err = c.waitTask(ctx, r.Data.Task, time.Minute)
	switch err {
	case nil:
		for _, item := range items {
			c.expectFile(path.Join(dir, path.Base(item.path)))
		}
		return nil
	case errTaskFailed:
		return errors.New("夸克转存失败，请检查剩余空间或减少所选文件")
	case errNoStatus:
		return errors.New("夸克未返回转存状态，请检查目标目录")
	case context.DeadlineExceeded, context.Canceled:
		return errors.New("转存仍在处理中，请稍后刷新目标目录")
	default:
		return errors.New("转存任务已提交，未能确认结果，请稍后刷新目标目录")
	}
}
