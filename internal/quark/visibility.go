package quark

import (
	"context"
	"errors"
	"path"
	"time"

	"github.com/pengstem/NetdiskGo/internal/remote"
)

// Quark can acknowledge a mutation before file/sort reflects it. Remember
// only recent writes, never synthesize file metadata or repeat a mutation.
type expectedEntry struct {
	id     string // blank when Quark did not return the new FID
	absent bool
	until  time.Time
}

var ErrSyncing = errors.New("夸克正在同步刚写入的目录，请稍后刷新，勿重复提交写操作")

const visibilityWindow = 4 * time.Second

func retryListing[T any](ctx context.Context, list func() (T, error)) (T, error) {
	files, err := list()
	for delay := 100 * time.Millisecond; err == ErrSyncing && delay <= 1600*time.Millisecond; delay *= 2 {
		if err := remote.Wait(ctx, delay); err != nil {
			var zero T
			return zero, err
		}
		files, err = list()
	}
	return files, err
}

// Called with c.mu held. Supersede an older expectation for the same path.
func (c *Client) expectLocked(p, id string, absent bool) {
	now := time.Now()
	if c.pending == nil {
		c.pending = make(map[string]map[string]expectedEntry)
	}
	if now.After(c.nextSweep) {
		for dir, entries := range c.pending {
			for name, e := range entries {
				if now.After(e.until) {
					delete(entries, name)
				}
			}
			if len(entries) == 0 {
				delete(c.pending, dir)
			}
		}
		c.nextSweep = now.Add(visibilityWindow)
	}
	dir := path.Dir(p)
	if c.pending[dir] == nil {
		c.pending[dir] = map[string]expectedEntry{}
	}
	c.pending[dir][p] = expectedEntry{id, absent, now.Add(visibilityWindow)}
}

func (c *Client) expectFile(p string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expectLocked(p, "", false)
}

// An out-of-date page must not evict a known FID or put a deleted FID back.
// Only the current reader may acknowledge a change.
func (c *Client) staleLocked(dir string, ids map[string]string, current bool) bool {
	pending := c.pending[dir]
	if len(pending) == 0 {
		return false
	}
	now := time.Now()
	for p, e := range pending {
		id := ids[p]
		if now.Before(e.until) && (e.absent && id == e.id || !e.absent && (id == "" || e.id != "" && e.id != id)) {
			return true
		}
	}
	if current {
		delete(c.pending, dir)
	}
	return false
}
