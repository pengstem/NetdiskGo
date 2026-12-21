package remote

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// CookieHeader accepts either the copied header or just its value.
func CookieHeader(s string) string {
	s = strings.TrimSpace(s)
	if name, value, ok := strings.Cut(s, ":"); ok && strings.EqualFold(name, "Cookie") {
		return strings.TrimSpace(value)
	}
	return s
}

func SetRange(req *http.Request, off, n int64) {
	if n > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+n-1))
	}
}

// Wait interrupts backoff as soon as the operation is cancelled.
func Wait(ctx context.Context, delay time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}
