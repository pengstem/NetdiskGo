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
	"unicode/utf8"
)

const propfindBody = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n" +
	"<d:propfind xmlns:d=\"DAV:\">\n" +
	"  <d:prop>\n" +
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
	Size        int64 // -1 for a file without getcontentlength
	ModTime     time.Time
	ETag        string
	ContentType string
}

type multistatus struct {
	XMLName   xml.Name      `xml:"multistatus"`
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
	// Bound the body read too: a stalled directory must not block sign-in.
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	header := make(http.Header)
	header.Set("Depth", depth)
	header.Set("Content-Type", "application/xml; charset=utf-8")
	header.Set("Accept", "application/xml, text/xml")
	resp, err := c.do(ctx, "PROPFIND", c.urlFor(virtual, collection || virtual == "/"), header, []byte(propfindBody))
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
	seen := make(map[string]bool)
	for _, mr := range ms.Responses {
		vp, ok := responsePath(mr.Href, resp.Request.URL, virtual, collection)
		if !ok || seen[vp] {
			continue
		}
		// DAV properties may be split across several successful propstats.
		// Only the href identifies a filename. displayname is a free-form label.
		e := Entry{Path: vp, Name: path.Base(vp), Size: -1}
		found := false
		for _, stat := range mr.Propstats {
			if !propstatOK(stat.Status) {
				continue
			}
			found = true
			prop := stat.Prop
			e.IsDir = e.IsDir || len(prop.ResourceType.Collections) > 0
			if length := strings.TrimSpace(prop.Length); length != "" {
				size, valid := parseDigits(length)
				if !valid {
					return nil, fmt.Errorf("webdav: %s 的文件大小无效", vp)
				}
				e.Size = size
			}
			if prop.LastModified != "" {
				e.ModTime = parseHTTPTime(prop.LastModified)
			}
			if prop.ETag != "" {
				e.ETag = strings.TrimSpace(prop.ETag)
			}
			if prop.ContentType != "" {
				e.ContentType = strings.TrimSpace(prop.ContentType)
			}
		}
		if !found {
			continue
		}
		if e.IsDir {
			e.Size = 0
		}
		seen[vp] = true
		entries = append(entries, e)
	}
	return entries, nil
}

// Map the final request URL (after redirects) back to the requested virtual
// path. A Depth 1 response may only name the collection and direct children.
func responsePath(href string, target *url.URL, virtual string, collection bool) (string, bool) {
	href = strings.TrimSpace(href)
	ref, err := url.Parse(href)
	if err != nil || href == "" || ref.User != nil || !utf8.ValidString(ref.Path) ||
		strings.Contains(ref.Path, "\\") || validatePath(ref.Path, "href") != nil {
		return "", false
	}
	base := *target
	if collection && !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
		base.RawPath = ""
	}
	abs := base.ResolveReference(ref)
	if !strings.EqualFold(abs.Scheme, base.Scheme) || !strings.EqualFold(abs.Host, base.Host) {
		return "", false
	}
	dir, p := path.Clean(base.Path), path.Clean(abs.Path)
	if p == dir {
		return virtual, true
	}
	if !collection || path.Dir(p) != dir || p == "/" {
		return "", false
	}
	return path.Join(virtual, path.Base(p)), true
}
