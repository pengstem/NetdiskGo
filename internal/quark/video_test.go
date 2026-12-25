package quark

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

func TestQuarkVideoFormatsAndQuality(t *testing.T) {
	c := Open(baidu.Credentials{})
	c.ids["/movie"] = "video"
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		var req struct{ Resolutions string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Resolutions != "4k,2k,super,high,normal,low" {
			t.Fatal("quality request", req, err)
		}
		return reply(200, `{"data":{"video_list":[
			{"resolution":"low","accessable":true,"video_info":{"url":"https://play.quark.cn/low","format":"m3u8"}},
			{"resolution":"high","accessable":true,"video_info":{"url":"https://play.quark.cn/high","format":"mov,mp4,m4a,3gp,3g2,mj2","size":969201}},
			{"resolution":"super","accessable":true,"video_info":{"url":"https://play.quark.cn/bad","format":"fmp4","size":1}},
			{"resolution":"4k","accessable":false,"video_info":{"url":"https://play.quark.cn/4k","format":"mp4","size":900}},
			{"resolution":"4k","accessable":true,"video_info":{"url":"https://outside.invalid/4k","format":"mp4","size":900}},
			{"resolution":"2k","accessable":true,"video_info":{"url":"https://play.quark.cn/playlist","format":"m3u8"}},
			{"resolution":"2K","accessable":true,"video_info":{"url":"https://play.quark.cn/2k","format":"mp4","size":800}}
		]}}`)
	})
	v, err := c.Video(t.Context(), "/movie", "")
	if err != nil || v.Quality != "2k" || v.Format != "mp4" || v.URL != "https://play.quark.cn/2k" {
		t.Fatal("best rendition", v, err)
	}
	if link, err := remote.RenewVideo(t.Context(), c, "/movie", "high", 969201); err != nil || link != "https://play.quark.cn/high" {
		t.Fatal("renewal changed quality", link, err)
	}
	for _, q := range []string{"super", "high", "4k"} {
		if _, err := remote.RenewVideo(t.Context(), c, "/movie", q, 1); err == nil {
			t.Fatalf("accepted a different rendition for %s", q)
		}
	}
}
