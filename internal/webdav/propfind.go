package webdav

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

const propfindBody = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n" +
	"<d:propfind xmlns:d=\"DAV:\">\n" +
	"  <d:prop>\n" +
	"    <d:displayname/>\n" +
	"    <d:resourcetype/>\n" +
	"    <d:getcontentlength/>\n" +
	"    <d:getlastmodified/>\n" +
	"    <d:getetag/>\n" +
	"    <d:getcontenttype/>\n" +
	"  </d:prop>\n" +
	"</d:propfind>"

const maxMultistatus = 32 << 20

// Entry describes a file or folder in the WebDAV tree. Path is relative to
// the client's Root, begins with "/" and has no trailing slash (root is "/").
type Entry struct {
	Path        string
	Name        string
	IsDir       bool
	Size        int64
	ModTime     time.Time
	ETag        string
	ContentType string
}

type multistatus struct {
	Responses []davResponse `xml:"response"`
}

type davResponse struct {
	Href      string        `xml:"href"`
	Propstats []davPropstat `xml:"propstat"`
}

type davPropstat struct {
	Status string  `xml:"status"`
	Prop   davProp `xml:"prop"`
}

type davProp struct {
	DisplayName  string     `xml:"displayname"`
	ResourceType davResType `xml:"resourcetype"`
	Length       string     `xml:"getcontentlength"`
	LastModified string     `xml:"getlastmodified"`
	ETag         string     `xml:"getetag"`
	ContentType  string     `xml:"getcontenttype"`
}

type davResType struct {
	Collections []struct{} `xml:"collection"`
}

func propstatOK(status string) bool {
	fields := strings.Fields(status)
	if len(fields) < 2 {
		return false
	}
	code, err := strconv.Atoi(fields[1])
	return err == nil && code >= 200 && code < 300
}

// Stat reads metadata for one path with PROPFIND Depth: 0.
func (c *Client) Stat(ctx context.Context, p string) (Entry, error) {
	virtual, err := cleanVirtual(p)
	if err != nil {
		return Entry{}, err
	}
	entries, err := c.propfind(ctx, virtual, "0", false)
	if err != nil {
		return Entry{}, err
	}
	for _, e := range entries {
		if e.Path == virtual {
			return e, nil
		}
	}
	if len(entries) == 1 {
		e := entries[0]
		e.Path = virtual
		if e.Name == "" {
			if virtual == "/" {
				e.Name = "/"
			} else {
				e.Name = path.Base(virtual)
			}
		}
		return e, nil
	}
	return Entry{}, fmt.Errorf("%w: %s", ErrNotFound, virtual)
}

// ReadDir lists one directory with PROPFIND Depth: 1. The directory itself is
// omitted and results are sorted by name.
func (c *Client) ReadDir(ctx context.Context, dir string) ([]Entry, error) {
	virtual, err := cleanVirtual(dir)
	if err != nil {
		return nil, err
	}
	entries, err := c.propfind(ctx, virtual, "1", true)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.Path == virtual {
			continue
		}
		if path.Dir(e.Path) != virtual {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

func (c *Client) propfind(ctx context.Context, virtual, depth string, collection bool) ([]Entry, error) {
	reqURL, err := c.objectURL(virtual, collection)
	if err != nil {
		return nil, fmt.Errorf("webdav: 构造地址失败：%w", err)
	}
	header := make(http.Header)
	header.Set("Depth", depth)
	header.Set("Content-Type", "application/xml; charset=utf-8")
	header.Set("Accept", "application/xml, text/xml")
	resp, err := c.do(ctx, "PROPFIND", reqURL.String(), header, []byte(propfindBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus {
		return nil, statusError("PROPFIND", virtual, resp)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMultistatus+1))
	if err != nil {
		return nil, fmt.Errorf("webdav: 读取目录响应失败：%w", err)
	}
	if len(data) > maxMultistatus {
		return nil, errors.New("webdav: 目录响应过大")
	}
	var ms multistatus
	if err := xml.Unmarshal(data, &ms); err != nil {
		return nil, fmt.Errorf("webdav: 解析目录响应失败：%w", err)
	}
	entries := make([]Entry, 0, len(ms.Responses))
	for _, mr := range ms.Responses {
		vp, ok := c.virtualForHref(mr.Href, reqURL)
		if !ok {
			continue
		}
		var prop *davProp
		for i := range mr.Propstats {
			if propstatOK(mr.Propstats[i].Status) {
				prop = &mr.Propstats[i].Prop
				break
			}
		}
		if prop == nil {
			continue
		}
		size, _ := strconv.ParseInt(strings.TrimSpace(prop.Length), 10, 64)
		modTime, _ := http.ParseTime(strings.TrimSpace(prop.LastModified))
		name := strings.TrimSpace(prop.DisplayName)
		if name == "" {
			name = path.Base(vp)
		}
		entries = append(entries, Entry{
			Path:        vp,
			Name:        name,
			IsDir:       len(prop.ResourceType.Collections) > 0,
			Size:        size,
			ModTime:     modTime,
			ETag:        strings.TrimSpace(prop.ETag),
			ContentType: strings.TrimSpace(prop.ContentType),
		})
	}
	return entries, nil
}

// virtualForHref maps an href returned by the server to a path relative to
// Root. Absolute URLs, absolute paths and percent-encoded names are accepted;
// hrefs on another host, outside Root or containing ".." are ignored.
func (c *Client) virtualForHref(href string, reqURL *url.URL) (string, bool) {
	href = strings.TrimSpace(href)
	if href == "" {
		return "", false
	}
	ref, err := url.Parse(href)
	if err != nil {
		return "", false
	}
	abs := reqURL.ResolveReference(ref)
	if !strings.EqualFold(abs.Scheme, reqURL.Scheme) || !strings.EqualFold(abs.Host, reqURL.Host) {
		return "", false
	}
	p := abs.Path
	if p == "" || !strings.HasPrefix(p, "/") {
		return "", false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", false
		}
	}
	p = path.Clean(p)
	var virtual string
	if c.mount == "/" {
		virtual = p
	} else if p == c.mount {
		virtual = "/"
	} else if strings.HasPrefix(p, c.mount+"/") {
		virtual = strings.TrimPrefix(p, c.mount)
	} else {
		return "", false
	}
	if virtual == "" {
		virtual = "/"
	}
	return virtual, true
}
