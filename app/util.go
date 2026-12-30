package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// readAll reads r to its end, failing past limit bytes.
func readAll(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("too large")
	}
	return data, nil
}

// humanSize writes a size in bytes as people read it.
func humanSize(n int64) string {
	if n < 0 {
		return "大小未知"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	f := float64(n)
	for _, u := range []string{"KB", "MB", "GB", "TB"} {
		f /= unit
		if f < unit {
			if f < 10 {
				return fmt.Sprintf("%.1f %s", f, u)
			}
			return fmt.Sprintf("%.0f %s", f, u)
		}
	}
	return fmt.Sprintf("%.0f PB", f/unit)
}

// humanTime writes a moment relative to now when recent.
func humanTime(unix int64, now time.Time) string {
	t := time.Unix(unix, 0)
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour && t.Day() == now.Day():
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	case t.Year() == now.Year():
		return t.Format("1 月 2 日 15:04")
	}
	return t.Format("2006/01/02")
}

// stampTime writes when a file changed, as a list column shows it: the
// time today or yesterday, the day this year, the date before.
func stampTime(unix int64, now time.Time) string {
	t := time.Unix(unix, 0)
	y := now.AddDate(0, 0, -1)
	switch {
	case t.Year() == now.Year() && t.YearDay() == now.YearDay():
		return "今天 " + t.Format("15:04")
	case t.Year() == y.Year() && t.YearDay() == y.YearDay():
		return "昨天 " + t.Format("15:04")
	case t.Year() == now.Year():
		return t.Format("1 月 2 日 15:04")
	}
	return t.Format("2006/1/2")
}

// tildePath writes a local path with the home folder as ~.
func tildePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}

// humanSpeed writes bytes per second.
func humanSpeed(bps float64) string {
	if bps <= 0 {
		return "—"
	}
	return humanSize(int64(bps)) + "/s"
}

func itoa(n int) string { return strconv.Itoa(n) }

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func clamp(x, lo, hi float32) float32 { return max(lo, min(x, hi)) }
