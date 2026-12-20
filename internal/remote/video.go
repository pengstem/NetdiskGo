package remote

import (
	"context"
	"errors"
)

// Rendition describes a playable version. URL is temporary and never persisted.
type Rendition struct {
	URL, Format, Quality string
	Size                 int64
}

// VideoSource selects a rendition, or renews a specific quality after expiry.
type VideoSource interface {
	Video(context.Context, string, string) (Rendition, error)
}

// RenewVideo only resumes the same representation at the same byte offsets.
func RenewVideo(ctx context.Context, src Source, p, quality string, size int64) (string, error) {
	if source, ok := src.(VideoSource); ok {
		v, err := source.Video(ctx, p, quality)
		if err != nil {
			return "", err
		}
		if v.Format == "mp4" && v.Quality == quality && v.Size == size && v.URL != "" {
			return v.URL, nil
		}
	}
	return "", errors.New("视频版本已变化，请重新打开")
}
