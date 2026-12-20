package quark

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

// Video selects the best available MP4 or HLS rendition for playback.
// The original file remains available through DownloadURL.
func (c *Client) Video(ctx context.Context, p, requested string) (remote.Rendition, error) {
	id, err := c.resolve(ctx, p)
	if err != nil {
		return remote.Rendition{}, err
	}
	var r struct {
		Data struct {
			Videos []struct {
				Available  bool `json:"accessable"`
				Resolution string
				Info       struct {
					URL, Format string
					Size        int64
				} `json:"video_info"`
			} `json:"video_list"`
		}
	}
	const qualities = "super,high,normal,low"
	if err := c.api(ctx, drive+"/file/v2/play", nil, map[string]string{"fid": id, "resolutions": qualities, "supports": "fmp4"}, &r); err != nil {
		return remote.Rendition{}, err
	}
	for _, quality := range strings.Split(qualities, ",") {
		if requested != "" && requested != quality {
			continue
		}
		for _, v := range r.Data.Videos {
			if v.Available && v.Resolution == quality && (v.Info.Format == "m3u8" || (v.Info.Format == "mp4" && v.Info.Size > 0)) && mediaURL(v.Info.URL) {
				return remote.Rendition{URL: v.Info.URL, Format: v.Info.Format, Size: v.Info.Size, Quality: quality}, nil
			}
		}
	}
	return remote.Rendition{}, errors.New("夸克暂无可播放的转码版本")
}

func mediaURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && strings.HasSuffix(u.Hostname(), ".quark.cn") && u.User == nil
}
