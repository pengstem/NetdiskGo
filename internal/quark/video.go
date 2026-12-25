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
	var r response[struct {
		Videos []struct {
			Available  bool `json:"accessable"`
			Resolution string
			Info       struct {
				URL, Format string
				Size        int64
			} `json:"video_info"`
		} `json:"video_list"`
	}]
	const qualities = "4k,2k,super,high,normal,low"
	if err := c.api(ctx, drive+"/file/v2/play", nil, map[string]string{"fid": id, "resolutions": qualities, "supports": "fmp4"}, &r); err != nil {
		return remote.Rendition{}, err
	}
	var best remote.Rendition
	for quality := range strings.SplitSeq(qualities, ",") {
		if requested != "" && !strings.EqualFold(requested, quality) {
			continue
		}
		for _, v := range r.Data.Videos {
			if !v.Available || !strings.EqualFold(v.Resolution, quality) || !mediaURL(v.Info.URL) {
				continue
			}
			// Original MP4s can carry FFmpeg's complete demuxer name
			// ("mov,mp4,m4a,3gp,3g2,mj2"). Prefer byte-seekable MP4
			// over HLS at the same quality, including on link renewal.
			for format := range strings.SplitSeq(v.Info.Format, ",") {
				switch strings.ToLower(strings.TrimSpace(format)) {
				case "mp4":
					if v.Info.Size > 0 {
						return remote.Rendition{URL: v.Info.URL, Format: "mp4", Size: v.Info.Size, Quality: quality}, nil
					}
				case "m3u8":
					best = remote.Rendition{URL: v.Info.URL, Format: "m3u8", Size: v.Info.Size, Quality: quality}
				}
			}
		}
		if best.URL != "" {
			return best, nil
		}
	}
	return remote.Rendition{}, errors.New("夸克暂无可播放的转码版本")
}

func mediaURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && strings.HasSuffix(u.Hostname(), ".quark.cn") && u.User == nil
}
