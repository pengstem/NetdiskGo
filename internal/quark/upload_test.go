package quark

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

func TestUpload(t *testing.T) {
	for _, scenario := range []string{"relay", "dedup", "bad-md5", "parallel", "resume", "restarted", "empty", "incomplete", "rejected", "malformed"} {
		t.Run(scenario, func(t *testing.T) {
			c := Open(baidu.Credentials{Cookies: "__puus=only-on-quark"})
			local := filepath.Join(t.TempDir(), "local")
			data := []byte("0123456789Z")
			if scenario == "empty" {
				data = nil
			}
			if err := os.WriteFile(local, data, 0600); err != nil {
				t.Fatal(err)
			}
			const size = 4
			num := max(1, (len(data)+size-1)/size)
			var mu sync.Mutex
			var pre, finish int
			parts := make([]int, num)
			c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					return nil, err
				}
				mu.Lock()
				defer mu.Unlock()
				if r.URL.Host == "drive.quark.cn" {
					if !strings.Contains(r.Header.Get("Cookie"), "only-on-quark") {
						t.Error("missing Quark cookie")
					}
					var req map[string]any
					if err := json.Unmarshal(body, &req); err != nil {
						t.Error(err)
					}
					switch r.URL.Path {
					case "/1/clouddrive/file/upload/pre":
						pre++
						if req["ccp_hash_update"] != (scenario != "relay") {
							t.Error("unexpected hash mode")
						}
						if req["pdir_fid"] != "0" || req["file_name"] != "test.txt" || int(req["size"].(float64)) != len(data) {
							t.Error("wrong upload destination")
						}
						return reply(200, `{"data":{"task_id":"task","upload_id":"oss-id","obj_key":"dir/file","bucket":"test","auth_info":"protected","callback":{"test":"ok"},"upload_url":"http://oss-cn-hangzhou.aliyuncs.com"},"metadata":{"part_size":4,"part_thread":2}}`)
					case "/1/clouddrive/file/update/hash":
						if scenario == "relay" {
							t.Error("unexpected whole-file hash pass")
						}
						if req["md5"] != fmt.Sprintf("%x", md5.Sum(data)) || req["sha1"] != fmt.Sprintf("%x", sha1.Sum(data)) {
							t.Error("bad digest")
						}
						return reply(200, fmt.Sprintf(`{"data":{"finish":%v}}`, scenario == "dedup"))
					case "/1/clouddrive/file/upload/auth":
						meta, _ := req["auth_meta"].(string)
						if req["task_id"] != "task" || req["auth_info"] != "protected" || !strings.Contains(meta, "/test/dir/file?") || !strings.HasSuffix(meta, "uploadId=oss-id") {
							t.Error("bad signing request")
						}
						if scenario == "malformed" {
							return reply(200, `{"data":{}}`)
						}
						return reply(200, `{"data":{"auth_key":"part-key"}}`)
					case "/1/clouddrive/file/upload/finish":
						finish++
						if req["obj_key"] != "dir/file" || req["task_id"] != "task" {
							t.Error("bad finish")
						}
						return reply(200, fmt.Sprintf(`{"data":{"finish":%v}}`, scenario != "incomplete"))
					}
					return reply(404, "")
				}
				if r.URL.Scheme != "https" || r.URL.Host != "test.oss-cn-hangzhou.aliyuncs.com" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "part-key" || r.URL.Query().Get("uploadId") != "oss-id" {
					t.Error("invalid OSS request")
				}
				if r.Method == "PUT" {
					i, _ := strconv.Atoi(r.URL.Query().Get("partNumber"))
					from := (i - 1) * size
					if !bytes.Equal(body, data[from:min(len(data), from+size)]) || int64(len(body)) != r.ContentLength {
						t.Errorf("part %d differs", i)
					}
					parts[i-1]++
					if scenario == "rejected" {
						return reply(403, "protected")
					}
					resp, _ := reply(200, "")
					hash := md5.Sum(body)
					if scenario == "bad-md5" {
						hash[1]++
					}
					resp.Header.Set("ETag", `"`+hex.EncodeToString(hash[:])+`"`)
					return resp, nil
				}
				sum := md5.Sum(body)
				if r.Method != "POST" || r.Header.Get("Content-MD5") != base64.StdEncoding.EncodeToString(sum[:]) || r.Header.Get("x-oss-callback") == "" {
					t.Error("invalid OSS completion")
				}
				var doc struct {
					Parts []struct {
						Index int `xml:"PartNumber"`
						ETag  string
					} `xml:"Part"`
				}
				if err := xml.Unmarshal(body, &doc); err != nil || len(doc.Parts) != num {
					t.Errorf("bad XML %v", err)
				}
				for i, p := range doc.Parts {
					if p.Index != i+1 || p.ETag != fmt.Sprintf(`"%x"`, md5.Sum(data[i*size:min((i+1)*size, len(data))])) {
						t.Error("incorrect ordered ETag list")
					}
				}
				return reply(200, "")
			})
			var last int64
			progress := func(n, total int64) {
				if n < last || total != int64(len(data)) || n > total {
					t.Error("incorrect progress")
				}
				last = n
			}
			var resume *baidu.UploadState
			if scenario == "resume" || scenario == "restarted" {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				err := c.Upload(ctx, local, "/test.txt", 1, progress, nil, func(state baidu.UploadState) {
					resume = &state
					if state.Parts[0] != "" {
						cancel()
					}
				})
				if !errors.Is(err, context.Canceled) || last != size || resume == nil {
					t.Fatal("unable to pause", err, last)
				}
				b, _ := json.Marshal(resume)
				for _, secret := range []string{"protected", "part-key", "oss-id", "only-on-quark"} {
					if bytes.Contains(b, []byte(secret)) {
						t.Error("upload secret in queue")
					}
				}
				if scenario == "restarted" {
					c.uploads = nil
					last = 0
				}
			}
			var err error
			if scenario == "relay" {
				srv := fakepan.New()
				defer srv.Close()
				srv.Add(fakepan.Node{Path: "/source", Data: data})
				src := baidu.OpenAt(baidu.Credentials{BDUSS: "fake"}, srv.URL)
				err = c.Receive(t.Context(), "/test.txt", remote.Relay{Source: src, Path: "/source", Size: int64(len(data)), Progress: func(n int64) { progress(n, int64(len(data))) }})
			} else {
				err = c.Upload(t.Context(), local, "/test.txt", 3, progress, resume, nil)
			}
			if scenario == "rejected" || scenario == "bad-md5" || scenario == "malformed" || scenario == "incomplete" {
				if err == nil || strings.Contains(err.Error(), "protected") {
					t.Error("failed upload reported as success or leaked reply")
				}
				return
			}
			if err != nil || last != int64(len(data)) {
				t.Fatal(err, last)
			}
			if scenario == "dedup" {
				if finish != 0 || parts[0] != 0 {
					t.Fatal("dedup unnecessarily uploaded")
				}
				return
			}
			if resume != nil && resume.Parts[1] != "" {
				t.Error("changed previous snapshot")
			}
			want := 1
			if scenario == "restarted" {
				want = 2
			}
			if pre != want || finish != 1 || parts[0] != want {
				t.Fatalf("pre=%d finish=%d parts=%v", pre, finish, parts)
			}
		})
	}
}

func TestUploadCancelDuringPart(t *testing.T) {
	local := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(local, make([]byte, 2<<20), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := Open(baidu.Credentials{})
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "drive.quark.cn" {
			return reply(200, `{"data":{"auth_key":"temp"}}`)
		}
		_, err := io.Copy(io.Discard, r.Body)
		if err == nil {
			t.Error("accepted incomplete part")
		}
		return nil, err
	})
	s := &uploadSession{partSize: 1 << 20, Bucket: "test", Object: "data", Upload: "id", Endpoint: "https://oss-cn-hangzhou.aliyuncs.com", Auth: json.RawMessage(`"temp"`), Callback: json.RawMessage(`{}`)}
	state := baidu.UploadState{Size: 2 << 20, Parts: make([]string, 2)}
	var last int64
	err = c.sendParts(ctx, f, s, &state, 2, func(n, total int64) {
		last = n
		if n > 0 {
			cancel()
		}
	}, func(baidu.UploadState) { t.Error("saved incomplete part") })
	if !errors.Is(err, context.Canceled) || last <= 0 || last >= s.partSize {
		t.Fatal(last, err)
	}
}

func TestUploadAddress(t *testing.T) {
	s := &uploadSession{Bucket: "test", Object: "data", Upload: "id", Auth: json.RawMessage(`"temp"`), Callback: json.RawMessage(`{}`)}
	for _, endpoint := range []string{"https://other.example", "https://user@oss.aliyuncs.com", "https://foo.aliyuncs.com.other.example", "http://foo.aliyuncs.com:80", "https://foo.aliyuncs.com/do"} {
		s.Endpoint = endpoint
		if _, err := s.address(); err == nil {
			t.Errorf("accepted invalid endpoint %s", endpoint)
		}
	}
}
