// Package quark implements access to Quark Drive. Paths are resolved
// inside each session because the service addresses items by opaque FID.
package quark

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

const (
	Provider = "quark"
	pan      = "https://pan.quark.cn"
	drive    = "https://drive-pc.quark.cn/1/clouddrive"
	version  = "3.24.0"
)

type Client struct {
	dirMu        sync.Mutex       // serialize folder creation across parallel uploads
	shareIDs     map[int64]string // opaque IDs of this account’s outgoing shares
	http         *http.Client
	mu           sync.Mutex
	cookies      map[string]string
	changed      func()
	ids          map[string]string
	initialQuota *baidu.Quota
	sends        map[string]*selfSend
	uploads      map[string]*uploadSession
}

func Open(cr baidu.Credentials) *Client {
	c := &Client{http: &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || req.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		req.Header.Del("Cookie")
		return nil
	}}, cookies: map[string]string{}, ids: map[string]string{"/": "0"}}
	items, _ := http.ParseCookie(cr.Cookies)
	c.merge(items)
	return c
}

func ParseCredentials(s string) (baidu.Credentials, error) {
	s = strings.TrimSpace(s)
	if len(s) >= 7 && strings.EqualFold(s[:7], "cookie:") {
		s = strings.TrimSpace(s[7:])
	}
	items, err := http.ParseCookie(s)
	if err == nil {
		for _, item := range items {
			switch item.Name {
			case "__pus", "__puus", "__uid", "__kps", "__kp":
				if item.Value != "" {
					return baidu.Credentials{Provider: Provider, Cookies: s}, nil
				}
			}
		}
	}
	return baidu.Credentials{}, errors.New("请粘贴 pan.quark.cn 的完整 Cookie")
}

func (c *Client) OnChange(fn func()) { c.mu.Lock(); c.changed = fn; c.mu.Unlock() }

func (c *Client) merge(items []*http.Cookie) {
	c.mu.Lock()
	dirty := false
	for _, x := range items {
		if x.MaxAge < 0 || x.Value == "" {
			if _, ok := c.cookies[x.Name]; ok {
				delete(c.cookies, x.Name)
				dirty = true
			}
		} else if c.cookies[x.Name] != x.Value {
			c.cookies[x.Name] = x.Value
			dirty = true
		}
	}
	fn := c.changed
	c.mu.Unlock()
	if dirty && fn != nil {
		fn()
	}
}

func (c *Client) Credentials() baidu.Credentials {
	c.mu.Lock()
	defer c.mu.Unlock()
	var pairs []string
	for k, v := range c.cookies {
		pairs = append(pairs, (&http.Cookie{Name: k, Value: v}).String())
	}
	slices.Sort(pairs)
	return baidu.Credentials{Provider: Provider, Cookies: strings.Join(pairs, "; ")}
}

func (c *Client) request(ctx context.Context, endpoint string, body io.Reader) (*http.Request, error) {
	method := "GET"
	if body != nil {
		method = "POST"
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil || req.URL.Scheme != "https" || req.URL.Hostname() == "" {
		return nil, errors.New("夸克返回了无效链接")
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) quark-cloud-drive/"+version+" Chrome/112.0.5615.165 Electron/24.1.3.8 Safari/537.36")
	req.Header.Set("Origin", pan)
	req.Header.Set("Referer", pan)
	if strings.HasSuffix(req.URL.Hostname(), ".quark.cn") {
		req.Header.Set("Cookie", c.Credentials().Cookies)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// Keep service tickets and signed download URLs out of errors.
func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return nil, errors.New("连接夸克网盘失败，请检查网络")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		// Share errors such as "needs a passcode" may also be HTTP 4xx.
		if req.Header.Get("Accept") == "application/json" {
			var result struct{ Code json.RawMessage }
			if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result) == nil {
				if err := serviceError(req.URL.String(), strings.Trim(string(result.Code), "\"")); err != nil {
					return nil, err
				}
			}
		}
		return nil, &baidu.HTTPError{Status: resp.StatusCode}
	}
	return resp, nil
}

func (c *Client) api(ctx context.Context, endpoint string, q url.Values, payload any, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if q == nil {
		q = url.Values{}
	}
	q.Set("pr", "ucpro")
	q.Set("fr", "pc")
	q.Set("sys", runtime.GOOS)
	q.Set("ve", version)
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := c.request(ctx, endpoint+"?"+q.Encode(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.do(req)
	if baidu.Expired(err) {
		return baidu.ErrNotLoggedIn
	}
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	c.merge(resp.Cookies())
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var result struct {
		Code    json.RawMessage
		Status  json.RawMessage
		Success *bool
	}
	if json.Unmarshal(data, &result) != nil {
		return errors.New("夸克响应格式错误")
	}
	code := strings.Trim(string(result.Code), "\"")
	status := strings.Trim(string(result.Status), "\"")
	if err := serviceError(endpoint, code); err != nil {
		return err
	}
	if strings.Contains(code, "AUTH") || code == "31001" || code == "31004" || status == "401" || status == "403" {
		return baidu.ErrNotLoggedIn
	}
	if (code != "" && code != "0" && code != "200" && code != "null" && code != "OK" && code != "SUCCESS") || (result.Success != nil && !*result.Success) {
		return fmt.Errorf("夸克请求失败（%s）", cmp.Or(code, status, "未知错误"))
	}
	return json.Unmarshal(data, out)
}

func serviceError(endpoint, code string) error {
	if code == "32003" {
		return fmt.Errorf("夸克%w，请检查可用容量", baidu.ErrNoSpace)
	}
	if strings.HasPrefix(endpoint, sharePage) {
		return shareError(code)
	}
	return nil
}

type profile struct {
	UID                    json.RawMessage
	UserID                 json.RawMessage `json:"user_id"`
	UIDU                   json.RawMessage
	OriginUID              json.RawMessage
	Nickname, Name, Avatar string
	AvatarURI              string
	AvatarURL              string `json:"avatar_url"`
}

// Quark account keys are negative, disjoint from Baidu's positive UKs.
// File keys must stay positive because the UI reserves negative IDs.
func key(s string) int64 {
	sum := sha256.Sum256([]byte(s))
	return max(1, int64(binary.BigEndian.Uint64(sum[:8])&math.MaxInt64))
}

// Quark sends avatarUri and some thumbnails over HTTP. Only fetch TLS links.
func imageURL(raw string) string {
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	if rest, ok := strings.CutPrefix(raw, "http://"); ok {
		return "https://" + rest
	}
	return raw
}

func (c *Client) User(ctx context.Context) (*baidu.User, error) {
	var r struct {
		profile
		Data *profile
	}
	if err := c.api(ctx, pan+"/desktop/account/userinfo", nil, nil, &r); err != nil {
		return nil, err
	}
	p := r.Data
	if p == nil {
		p = &r.profile
	}
	for _, raw := range []json.RawMessage{p.UID, p.UserID, p.UIDU, p.OriginUID} {
		id := strings.Trim(string(raw), "\"")
		if id != "" && id != "null" && id != "0" {
			// Failure to read membership must not block login or imply a free account.
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			q, vip, err := c.member(ctx)
			if err == nil {
				c.mu.Lock()
				c.initialQuota = &q
				c.mu.Unlock()
			}
			return &baidu.User{VIP: vip, UK: -key(id), Name: cmp.Or(p.Nickname, p.Name, "夸克用户"), Avatar: imageURL(cmp.Or(p.AvatarURI, p.AvatarURL, p.Avatar))}, nil
		}
	}
	return nil, baidu.ErrNotLoggedIn
}

func (c *Client) Quota(ctx context.Context) (baidu.Quota, error) {
	c.mu.Lock()
	cached := c.initialQuota
	c.initialQuota = nil
	c.mu.Unlock()
	if cached != nil {
		return *cached, nil
	}
	q, _, err := c.member(ctx)
	return q, err
}

func (c *Client) member(ctx context.Context) (baidu.Quota, int, error) {
	var r struct {
		Data struct {
			Type  string `json:"member_type"`
			Total int64  `json:"total_capacity"`
			Used  int64  `json:"use_capacity"`
		}
	}
	err := c.api(ctx, drive+"/member", url.Values{"fetch_identity": {"true"}, "fetch_subscribe": {"true"}}, nil, &r)
	level := -1
	if err == nil {
		switch strings.ToUpper(r.Data.Type) {
		case "NORMAL":
			level = 0
		case "VIP", "Z_VIP":
			level = 1
		case "SUPER_VIP", "SVIP":
			level = 2
		}
	}
	return baidu.Quota{Total: r.Data.Total, Used: r.Data.Used}, level, err
}

type entry struct {
	FID     string
	Name    string `json:"file_name"`
	Type    *int   `json:"file_type"`
	Dir     json.RawMessage
	Size    int64
	Created int64 `json:"created_at"`
	Updated int64 `json:"updated_at"`
	MD5     string
	Thumb   string `json:"thumbnail"`
}

func (e entry) file(dir string) (baidu.File, error) {
	if e.FID == "" || e.Name == "" || e.Name == "." || e.Name == ".." || strings.ContainsAny(e.Name, "/\\\x00") {
		return baidu.File{}, errors.New("夸克文件名或标识无效")
	}
	isDir := string(e.Dir) == "true" || string(e.Dir) == "1" || (e.Type != nil && *e.Type == 0)
	return baidu.File{FsID: key(e.FID), Name: e.Name, Path: path.Join(dir, e.Name), IsDir: isDir, Size: e.Size, Ctime: e.Created / 1000, Mtime: e.Updated / 1000, MD5: e.MD5, Thumb: imageURL(e.Thumb), ThumbSmall: imageURL(e.Thumb)}, nil
}

func (c *Client) resolve(ctx context.Context, p string) (string, error) {
	c.mu.Lock()
	id := c.ids[p]
	c.mu.Unlock()
	if id != "" {
		return id, nil
	}
	if !path.IsAbs(p) || path.Clean(p) != p {
		return "", errors.New("无效的网盘路径")
	}
	if _, err := c.List(ctx, path.Dir(p), baidu.Order{}); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if id = c.ids[p]; id == "" {
		return "", errors.New("夸克文件不存在，请刷新目录")
	}
	return id, nil
}

func (c *Client) List(ctx context.Context, dir string, _ baidu.Order) ([]baidu.File, error) {
	parent, err := c.resolve(ctx, dir)
	if err != nil {
		return nil, err
	}
	const size = 100
	var files []baidu.File
	ids := map[string]string{}
	for page := 1; ; page++ {
		var r struct {
			Data     struct{ List []entry }
			Metadata struct {
				Total int `json:"_total"`
			}
		}
		q := url.Values{"pdir_fid": {parent}, "_page": {strconv.Itoa(page)}, "_size": {strconv.Itoa(size)}, "_fetch_total": {"1"}, "_sort": {"file_type:asc,updated_at:desc"}}
		if err := c.api(ctx, drive+"/file/sort", q, nil, &r); err != nil {
			return nil, err
		}
		if r.Data.List == nil {
			return nil, errors.New("夸克未返回文件列表")
		}
		before := len(files)
		for _, e := range r.Data.List {
			f, err := e.file(dir)
			if err != nil {
				return nil, err
			}
			if ids[f.Path] != "" {
				continue
			}
			ids[f.Path] = e.FID
			files = append(files, f)
		}
		if len(r.Data.List) == 0 || (r.Metadata.Total > 0 && len(files) >= r.Metadata.Total) || (r.Metadata.Total == 0 && len(r.Data.List) < size) {
			break
		}
		if before == len(files) {
			return nil, errors.New("夸克重复返回同一页，请刷新目录")
		}
	}
	c.mu.Lock()
	for p, id := range c.ids {
		if p != "/" && path.Dir(p) == dir && ids[p] != id {
			delete(c.ids, p)
			for sub := range c.ids {
				if strings.HasPrefix(sub, p+"/") {
					delete(c.ids, sub)
				}
			}
		}
	}
	for p, id := range ids {
		c.ids[p] = id
	}
	c.mu.Unlock()
	return files, nil
}

func (c *Client) DownloadURL(ctx context.Context, p string) (string, error) {
	id, err := c.resolve(ctx, p)
	if err != nil {
		return "", err
	}
	return c.fileURL(ctx, id, "")
}

func (c *Client) fileURL(ctx context.Context, id, token string) (string, error) {
	body := map[string]any{"fids": []string{id}}
	if token != "" {
		body["token"] = token
		body["speedup_session"] = ""
	}
	type link struct {
		URL string `json:"download_url"`
	}
	var r struct{ Data json.RawMessage }
	if err := c.api(ctx, drive+"/file/download", nil, body, &r); err != nil {
		return "", err
	}
	var d struct {
		link
		List []link
	}
	if json.Unmarshal(r.Data, &d.List) != nil {
		if err := json.Unmarshal(r.Data, &d); err != nil {
			return "", errors.New("夸克下载响应格式错误")
		}
	}
	if len(d.List) > 0 {
		d.link = d.List[0]
	}
	if d.URL == "" {
		return "", errors.New("夸克未提供下载链接")
	}
	return d.URL, nil
}

func (c *Client) Fetch(ctx context.Context, u string, off, n int64) (*http.Response, error) {
	req, err := c.request(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
	}
	return c.do(req)
}
