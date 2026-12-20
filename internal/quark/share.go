package quark

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

const sharePage = drive + "/share/sharepage/"

var (
	shareLinkRE = regexp.MustCompile(`(?i)(?:^|[^a-z0-9./_@-])(?:https?://)?pan\.quark\.cn/s/([a-z0-9_-]{1,64})(?:\?([a-z0-9%_.~=&+-]*))?`)
	shareCodeRE = regexp.MustCompile(`(?i)(?:提取码|访问码|密码|passcode)\s*[:：=]?\s*([a-z0-9]{4})\b`)
	validCode   = regexp.MustCompile(`^[a-zA-Z0-9]{4}$`)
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
			if v := query.Get(k); validCode.MatchString(v) {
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

// Shared keeps the share's FIDs and per-file save tokens separate from the
// account's own directory index. Several folder reads may be in flight.
type Shared struct {
	baidu.Shared
	id, token string
	mu        sync.Mutex
	dirs      map[string]string
	items     map[int64]shareItem
}

type shareItem struct {
	fid, token, parent, path string
}

func (c *Client) OpenShare(ctx context.Context, link, pwd string) (*Shared, error) {
	link, parsed, ok := ParseShareLink(link)
	if !ok {
		return nil, errors.New("没有找到夸克网盘分享链接")
	}
	if pwd == "" {
		pwd = parsed
	}
	id := path.Base(link)
	var r struct {
		Data struct {
			Stoken string
			Author struct {
				Name   string `json:"nick_name"`
				Avatar string `json:"avatar_url"`
			}
		}
	}
	if err := c.api(ctx, sharePage+"token", nil, map[string]string{"pwd_id": id, "passcode": pwd}, &r); err != nil {
		return nil, err
	}
	if r.Data.Stoken == "" {
		return nil, errors.New("夸克未返回分享凭据，请重新打开链接")
	}
	s := &Shared{
		Shared: baidu.Shared{Link: link, Owner: r.Data.Author.Name, Avatar: imageURL(r.Data.Author.Avatar)},
		id:     id, token: r.Data.Stoken, dirs: map[string]string{"/": "0"}, items: map[int64]shareItem{},
	}
	fs, err := c.SharedDir(ctx, s, "/")
	if err != nil {
		return nil, err
	}
	s.Files = fs
	return s, nil
}

func (c *Client) SharedDir(ctx context.Context, s *Shared, dir string) ([]baidu.File, error) {
	s.mu.Lock()
	parent := s.dirs[dir]
	s.mu.Unlock()
	if parent == "" {
		return nil, errors.New("请重新打开分享目录")
	}
	const size = 100
	var files []baidu.File
	items := map[int64]shareItem{}
	dirs := map[string]string{}
	for page := 1; ; page++ {
		var r struct {
			Data struct {
				Owner json.RawMessage `json:"is_owner"`
				Share struct {
					Created    int64 `json:"created_at"`
					Expires    int64 `json:"expired_at"`
					ExpiryType int   `json:"expired_type"`
				}
				List []struct {
					entry
					Token string `json:"share_fid_token"`
				}
			}
			Metadata struct {
				Total int `json:"_total"`
			}
		}
		q := url.Values{"pwd_id": {s.id}, "stoken": {s.token}, "pdir_fid": {parent},
			"_page": {strconv.Itoa(page)}, "_size": {strconv.Itoa(size)}, "_fetch_total": {"1"}, "force": {"0"}}
		if parent == "0" && page == 1 {
			q.Set("_fetch_share", "1")
		}
		if err := c.api(ctx, sharePage+"detail", q, nil, &r); err != nil {
			return nil, err
		}
		if r.Data.List == nil {
			return nil, errors.New("夸克未返回分享文件列表")
		}
		if parent == "0" && page == 1 {
			s.Mine = string(r.Data.Owner) == "1" || string(r.Data.Owner) == "true"
			s.Created = r.Data.Share.Created / 1000
			if r.Data.Share.ExpiryType != 1 {
				s.Expires = r.Data.Share.Expires / 1000
			}
		}
		before := len(files)
		for _, e := range r.Data.List {
			f, err := e.file(dir)
			if err != nil {
				return nil, err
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
		if r.Metadata.Total > 0 && len(files) >= r.Metadata.Total || r.Metadata.Total == 0 && len(r.Data.List) < size {
			break
		}
		if before == len(files) {
			return nil, errors.New("分享内容已变化，请重新打开链接")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, item := range items {
		s.items[id] = item
	}
	for dir, fid := range dirs {
		s.dirs[dir] = fid
	}
	return files, nil
}

func (s *Shared) selection(ids []int64) ([]shareItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(ids) == 0 {
		for _, f := range s.Files {
			ids = append(ids, f.FsID)
		}
	}
	chosen := map[string]bool{}
	for _, id := range ids {
		item, ok := s.items[id]
		if !ok {
			return nil, errors.New("分享内容已变化，请重新打开链接")
		}
		chosen[item.path] = true
	}
	var selected []shareItem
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

func (c *Client) SaveShared(ctx context.Context, s *Shared, ids []int64, dir string) error {
	items, err := s.selection(ids)
	if err != nil {
		return err
	}
	to, err := c.resolve(ctx, dir)
	if err != nil {
		return err
	}
	parent := items[0].parent
	var fids, tokens []string
	for _, item := range items {
		fids = append(fids, item.fid)
		tokens = append(tokens, item.token)
		if item.parent != parent {
			parent = "0"
		}
	}
	body := map[string]any{
		"pwd_id": s.id, "stoken": s.token, "scene": "link",
		"pdir_fid": parent, "to_pdir_fid": to, "fid_list": fids, "fid_token_list": tokens,
	}
	var r struct {
		Data struct {
			Task string `json:"task_id"`
		}
	}
	if err := c.api(ctx, sharePage+"save", nil, body, &r); err != nil {
		return err
	}
	if r.Data.Task == "" {
		return errors.New("夸克未返回转存任务，请先检查目标目录")
	}
	return c.waitSave(ctx, r.Data.Task)
}

func (c *Client) waitSave(ctx context.Context, task string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for retry := 0; ; retry++ {
		q := url.Values{"task_id": {task}, "retry_index": {strconv.Itoa(retry)}}
		var r struct{ Data struct{ Status *int } }
		if err := c.api(ctx, drive+"/task", q, nil, &r); err != nil {
			return errors.New("转存任务已提交，未能确认结果，请稍后刷新目标目录")
		}
		if r.Data.Status == nil {
			return errors.New("夸克未返回转存状态，请检查目标目录")
		}
		switch *r.Data.Status {
		case 2:
			return nil
		case 0, 1:
			select {
			case <-ctx.Done():
				return errors.New("转存仍在处理中，请稍后刷新目标目录")
			case <-time.After(min(time.Duration(retry+1)*300*time.Millisecond, 2*time.Second)):
			}
		default:
			return errors.New("夸克转存失败，请检查剩余空间或减少所选文件")
		}
	}
}
