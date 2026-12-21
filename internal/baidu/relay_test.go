package baidu_test

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

type relayTransport func(*http.Request) (*http.Response, error)

func (rt relayTransport) RoundTrip(r *http.Request) (*http.Response, error) { return rt(r) }

// Exercise the real PCS request builder and multipart encoder without
// sending requests to an account.
func TestRelayPCS(t *testing.T) {
	srv := fakepan.New()
	defer srv.Close()
	data := bytes.Repeat([]byte("abcdefghij"), 1<<20)
	srv.Add(fakepan.Node{Path: "/source", Data: data})
	src := baidu.OpenAt(baidu.Credentials{BDUSS: "source"}, srv.URL)
	dst := baidu.Open(baidu.Credentials{BDUSS: "target", UID: 9})
	var tags []string
	var done int
	var joined bool
	dst.HTTP().Transport = relayTransport(func(r *http.Request) (*http.Response, error) {
		response := func(body string) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
		}
		q := r.URL.Query()
		switch {
		case q.Get("method") == "meta":
			return response(`{"error_code":31066,"error_msg":"not found"}`)
		case r.URL.Path == "/api/precreate":
			if r.FormValue("rtype") != "2" || r.FormValue("path") != "/copy" {
				t.Error("unsafe target")
			}
			return response(`{"errno":0,"uploadid":"relay-test","return_type":1}`)
		case q.Get("method") == "upload":
			if q.Get("partseq") != strconv.Itoa(len(tags)) || q.Get("partoffset") != strconv.Itoa(done) || q.Get("uploadid") != "relay-test" {
				t.Error("incorrect part parameters")
			}
			m, err := r.MultipartReader()
			if err != nil {
				return nil, err
			}
			part, err := m.NextPart()
			if err != nil {
				return nil, err
			}
			buf, err := io.ReadAll(part)
			if err != nil {
				return nil, err
			}
			if !bytes.Equal(buf, data[done:min(done+4<<20, len(data))]) {
				t.Error("bad payload")
			}
			done += len(buf)
			tag := fmt.Sprintf("%x", md5.Sum(buf))
			tags = append(tags, tag)
			return response(fmt.Sprintf(`{"md5":%q}`, tag))
		case r.URL.Path == "/api/create":
			var list []string
			if json.Unmarshal([]byte(r.FormValue("block_list")), &list) != nil || !slices.Equal(list, tags) || r.FormValue("rtype") != "2" || r.FormValue("size") != strconv.Itoa(len(data)) {
				t.Error("incorrect merge")
			}
			joined = true
			return response(`{"errno":0}`)
		}
		return nil, fmt.Errorf("unexpected request %s", r.URL.Path)
	})
	err := dst.Receive(t.Context(), "/copy", remote.Relay{Source: src, Path: "/source", Size: int64(len(data))})
	if err != nil || !joined || done != len(data) {
		t.Fatal(err, joined, done)
	}
}
