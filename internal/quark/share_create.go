package quark

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"path"
	"strconv"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// Quark takes a duration code, not the number of days.
var shareExpiry = map[int]int{0: 1, 1: 2, 7: 3, 30: 4}

type ownShare struct {
	ID       string `json:"share_id"`
	URL      string `json:"share_url"`
	LinkID   string `json:"pwd_id"`
	Title    string
	Passcode string
	URLType  int   `json:"url_type"`
	Expiry   int   `json:"expired_type"`
	Expires  int64 `json:"expired_at"`
	Created  int64 `json:"created_at"`
	Views    int   `json:"click_pv"`
	Count    int   `json:"file_num"`
	First    struct {
		Name string `json:"file_name"`
	} `json:"first_file"`
}

// A private link's URL can already include its password. Keep the two
// separate so the code is not shown on the shares page.
func (s ownShare) link() (string, string) {
	raw := s.URL
	if raw == "" && s.LinkID != "" {
		raw = pan + "/s/" + s.LinkID
	}
	link, pwd, _ := ParseShareLink(raw)
	return link, cmp.Or(s.Passcode, pwd)
}

func (c *Client) CreateShare(ctx context.Context, paths []string, pwd string, days int) (string, error) {
	expiry, ok := shareExpiry[days]
	if !ok || len(paths) == 0 || !validCode.MatchString(pwd) {
		return "", errors.New("请选择要分享的文件、有效期和 4 位字母或数字提取码")
	}
	var fids []string
	for _, p := range paths {
		if p == "/" {
			return "", errors.New("无法分享网盘根目录")
		}
		id, err := c.resolve(ctx, p)
		if err != nil {
			return "", err
		}
		fids = append(fids, id)
	}
	title := path.Base(paths[0])
	if len(paths) > 1 {
		title += " 等 " + strconv.Itoa(len(paths)) + " 项"
	}
	body := map[string]any{"fid_list": fids, "title": title, "expired_type": expiry, "url_type": 2, "passcode": pwd}
	var r struct {
		Data struct {
			Task string `json:"task_id"`
			ID   string `json:"share_id"`
		}
	}
	if err := c.api(ctx, drive+"/share", nil, body, &r); err != nil {
		return "", err
	}
	id := r.Data.ID
	if id == "" {
		var err error
		id, err = c.waitShare(ctx, r.Data.Task)
		if err != nil {
			return "", err
		}
	}
	s, err := c.shareInfo(ctx, id)
	if err != nil {
		return "", errors.New("分享已创建，未能获取链接，请在「我的分享」中查看")
	}
	link, code := s.link()
	if link == "" || code != pwd || s.URLType == 1 || (s.Expiry != 0 && s.Expiry != expiry) {
		return "", errors.New("分享已创建，但链接、提取码或有效期未能确认，请在「我的分享」中检查")
	}
	return link, nil
}

// Poll only the task. Repeating the initial POST could create another link.
func (c *Client) waitShare(ctx context.Context, task string) (string, error) {
	if task == "" {
		return "", errors.New("夸克未返回分享任务，请先检查「我的分享」")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for retry := 0; ; retry++ {
		var r struct {
			Data struct {
				Status *int
				ID     string `json:"share_id"`
			}
		}
		q := url.Values{"task_id": {task}, "retry_index": {strconv.Itoa(retry)}}
		if err := c.api(ctx, drive+"/task", q, nil, &r); err != nil || r.Data.Status == nil {
			return "", errors.New("分享任务已提交，请稍后刷新「我的分享」确认结果")
		}
		switch *r.Data.Status {
		case 2:
			if r.Data.ID == "" {
				return "", errors.New("夸克未返回分享编号，请检查「我的分享」")
			}
			return r.Data.ID, nil
		case 0, 1:
			select {
			case <-ctx.Done():
				return "", errors.New("分享仍在处理中，请稍后刷新「我的分享」")
			case <-time.After(min(300*time.Millisecond*time.Duration(1+retry), 2*time.Second)):
			}
		default:
			return "", errors.New("夸克未能创建分享，请检查所选文件和分享权限")
		}
	}
}

func (c *Client) shareInfo(ctx context.Context, id string) (ownShare, error) {
	var r struct{ Data ownShare }
	if err := c.api(ctx, drive+"/share/password", nil, map[string]string{"share_id": id}, &r); err != nil {
		return ownShare{}, err
	}
	if r.Data.ID != "" && r.Data.ID != id {
		return ownShare{}, errors.New("分享编号不匹配，请刷新后重试")
	}
	return r.Data, nil
}

func (c *Client) Shares(ctx context.Context) ([]baidu.Share, error) {
	const size = 100
	var shares []baidu.Share
	ids := map[int64]string{}
	for page := 1; ; page++ {
		q := url.Values{"_page": {strconv.Itoa(page)}, "_size": {strconv.Itoa(size)}, "_fetch_total": {"1"}, "_order_field": {"created_at"}, "_order_type": {"desc"}}
		var r struct {
			Data     struct{ List []ownShare }
			Metadata struct {
				Total int `json:"_total"`
			}
		}
		if err := c.api(ctx, drive+"/share/mypage/detail", q, nil, &r); err != nil {
			return nil, err
		}
		if r.Data.List == nil && r.Metadata.Total > 0 {
			return nil, errors.New("夸克未返回分享列表")
		}
		before := len(shares)
		for _, s := range r.Data.List {
			if s.ID == "" {
				return nil, errors.New("夸克未返回分享编号")
			}
			k := key(s.ID)
			if old, ok := ids[k]; ok {
				if old != s.ID {
					return nil, errors.New("分享编号冲突，请刷新后重试")
				}
				continue
			}
			ids[k] = s.ID
			name := cmp.Or(s.Title, s.First.Name, "分享文件")
			if s.Title == "" && s.Count > 1 {
				name += " 等 " + strconv.Itoa(s.Count) + " 项"
			}
			link, _ := s.link()
			item := baidu.Share{ID: k, Path: "/" + name, Link: link, Views: s.Views, Created: s.Created / 1000}
			if s.Expiry != 1 && s.Expires > 0 {
				item.Expires = s.Expires / 1000
			}
			if link == "" {
				item.Status = 1
			}
			shares = append(shares, item)
		}
		if (r.Metadata.Total > 0 && len(shares) >= r.Metadata.Total) || (r.Metadata.Total == 0 && len(r.Data.List) < size) {
			break
		}
		if len(shares) == before {
			return nil, errors.New("分享列表已变化，请重新加载")
		}
	}
	c.mu.Lock()
	c.shareIDs = ids
	c.mu.Unlock()
	return shares, nil
}

func (c *Client) ownShareID(key int64) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if id := c.shareIDs[key]; id != "" {
		return id, nil
	}
	return "", errors.New("分享列表已变化，请刷新后重试")
}

func (c *Client) SharePassword(ctx context.Context, key int64) (string, error) {
	id, err := c.ownShareID(key)
	if err != nil {
		return "", err
	}
	s, err := c.shareInfo(ctx, id)
	if err != nil {
		return "", err
	}
	_, pwd := s.link()
	if s.URLType == 1 && pwd == "" {
		return "", nil
	}
	if !validCode.MatchString(pwd) {
		return "", errors.New("夸克未返回有效的提取码")
	}
	return pwd, nil
}

func (c *Client) CancelShares(ctx context.Context, keys []int64) error {
	if len(keys) == 0 {
		return errors.New("请选择要取消的分享")
	}
	ids := make([]string, 0, len(keys))
	for _, k := range keys {
		id, err := c.ownShareID(k)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := c.api(ctx, drive+"/share/delete", nil, map[string][]string{"share_ids": ids}, &struct{}{}); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range keys {
		delete(c.shareIDs, k)
	}
	return nil
}
