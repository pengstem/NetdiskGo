package quark

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Quark signs one OSS request at a time. Neither cookies nor the opaque
// upload authorization belong in the local transfer queue.
type uploadSession struct {
	Task     string `json:"task_id"`
	Upload   string `json:"upload_id"`
	Object   string `json:"obj_key"`
	Endpoint string `json:"upload_url"`
	Bucket   string
	Type     string          `json:"format_type"`
	Auth     json.RawMessage `json:"auth_info"`
	Callback json.RawMessage
	Finish   bool

	parent, remote string
	partSize       int64
	workers        int
	expires        time.Time
	joined         bool
}

func (s *uploadSession) address() (*url.URL, error) {
	u, err := url.Parse(s.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Port() != "" || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("夸克上传地址无效")
	}
	host := strings.ToLower(u.Hostname())
	if !strings.HasSuffix(host, ".aliyuncs.com") && !strings.HasSuffix(host, ".quark.cn") && !strings.HasSuffix(host, ".uc.cn") {
		return nil, errors.New("夸克上传服务器不可用")
	}
	if s.Bucket == "" || strings.ContainsAny(s.Bucket, "./?#@:\\ \r\n") || s.Object == "" || s.Upload == "" || len(s.Auth) == 0 || len(s.Callback) == 0 {
		return nil, errors.New("夸克未返回完整的上传凭据")
	}
	u.Scheme = "https"
	if !strings.HasPrefix(host, s.Bucket+".") {
		host = s.Bucket + "." + host
	}
	u.Host = host
	u.Path = "/" + s.Object
	return u, nil
}

// oss sends a part (PUT), or commits their ordered ETags (POST). Build
// the exact same headers and canonical resource for Quark and for OSS.
func (c *Client) oss(ctx context.Context, s *uploadSession, part int, body io.Reader, size int64, digest string) (string, error) {
	u, err := s.address()
	if err != nil {
		return "", err
	}
	q := url.Values{"uploadId": {s.Upload}}
	method, typ := http.MethodPut, s.Type
	date := time.Now().UTC().Format(http.TimeFormat)
	const agent = "aliyun-sdk-js/6.6.1"
	headers := http.Header{}
	var signed strings.Builder
	add := func(name, value string) {
		headers.Set(name, value)
		signed.WriteString(name + ":" + value + "\n")
	}
	if part == 0 {
		method, typ = http.MethodPost, "application/xml"
		headers.Set("Content-MD5", digest)
		add("x-oss-callback", base64.StdEncoding.EncodeToString(s.Callback))
	} else {
		q.Set("partNumber", strconv.Itoa(part))
	}
	add("x-oss-date", date)
	add("x-oss-user-agent", agent)
	u.RawQuery = q.Encode()
	canonical := "/" + s.Bucket + u.Path + "?" + u.RawQuery
	meta := strings.Join([]string{method, digest, typ, date, signed.String() + canonical}, "\n")
	var auth struct {
		Data struct {
			Key string `json:"auth_key"`
		}
	}
	if err = c.api(ctx, uploadAPI+"/file/upload/auth", nil, map[string]any{"task_id": s.Task, "auth_info": s.Auth, "auth_meta": meta}, &auth); err != nil {
		return "", fmt.Errorf("夸克上传授权失败：%w", err)
	}
	if auth.Data.Key == "" {
		return "", errors.New("夸克未提供上传授权")
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return "", errors.New("无法创建夸克上传请求")
	}
	req.ContentLength = size
	if size == 0 {
		req.Body = http.NoBody
	}
	req.Header = headers
	req.Header.Set("Content-Type", typ)
	req.Header.Set("Authorization", auth.Data.Key)
	req.Header.Set("Origin", pan)
	req.Header.Set("Referer", pan+"/")
	resp, err := c.do(req)
	if err != nil {
		return "", fmt.Errorf("夸克上传失败：%w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", errors.New("无法读取夸克上传结果")
	}
	// OSS can report an error in a 200 response after accepting a merge.
	var failure struct {
		XMLName xml.Name `xml:"Error"`
		Code    string
	}
	if xml.Unmarshal(data, &failure) == nil {
		return "", errors.New("夸克存储服务未完成上传")
	}
	tag := resp.Header.Get("ETag")
	if part != 0 && tag == "" {
		return "", errors.New("夸克未确认已上传的分片")
	}
	return tag, nil
}

func (c *Client) joinParts(ctx context.Context, s *uploadSession, tags []string) error {
	type part struct {
		Number int    `xml:"PartNumber"`
		Tag    string `xml:"ETag"`
	}
	var doc struct {
		XMLName xml.Name `xml:"CompleteMultipartUpload"`
		Parts   []part   `xml:"Part"`
	}
	for i, tag := range tags {
		if tag == "" {
			return errors.New("夸克上传分片不完整")
		}
		doc.Parts = append(doc.Parts, part{i + 1, tag})
	}
	data, err := xml.Marshal(doc)
	if err != nil {
		return err
	}
	sum := md5.Sum(data)
	_, err = c.oss(ctx, s, 0, bytes.NewReader(data), int64(len(data)), base64.StdEncoding.EncodeToString(sum[:]))
	return err
}
