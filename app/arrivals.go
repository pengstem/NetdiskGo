package app

import (
	"hash/fnv"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

// uploadRow represents one file or subfolder still missing from a listing.
type uploadRow struct {
	size, sent  int64
	dir, active bool
	latest      time.Time
}

// Refresh placeholders on transfer or directory changes, never per frame.
func (a *App) arrivals(l *listing) {
	seen := [2]int{a.transfers.gen, l.loads}
	if !l.loaded || l.uploadsSeen == seen {
		return
	}
	l.uploadsSeen = seen
	prefix := strings.TrimSuffix(l.dir, "/") + "/"
	rows := make(map[string]*uploadRow)
	for _, t := range a.transfers.tasks {
		if t.Kind != transfer.Upload {
			continue
		}
		rel, ok := strings.CutPrefix(t.Remote, prefix)
		if !ok || rel == "" {
			continue
		}
		switch t.State {
		case transfer.Queued, transfer.Running, transfer.Paused:
		case transfer.Done:
			// Count completed parts of a folder upload until the listing catches up.
			if time.Since(t.Finished) >= 20*time.Second {
				continue
			}
		default:
			continue
		}
		name, _, nested := strings.Cut(rel, "/")
		r := rows[name]
		if r == nil {
			r = &uploadRow{}
			rows[name] = r
		}
		r.dir = r.dir || nested
		r.size += t.Size
		if t.State == transfer.Done {
			r.sent += t.Size
			if t.Finished.After(r.latest) {
				r.latest = t.Finished
			}
		} else {
			r.active = true
			r.sent += t.Done
		}
	}
	for i := range l.files {
		if len(rows) == 0 {
			break
		}
		if f := &l.files[i]; f.FsID >= 0 {
			delete(rows, f.Name)
		}
	}
	// Once a read covers the last upload, trust it even if the user has
	// already deleted or moved the file. A nested upload only refreshes
	// its immediate parent on completion, so refresh this folder too.
	for name, r := range rows {
		if !r.active {
			if !r.latest.After(l.read) && !l.loading {
				delete(rows, name)
			} else if r.dir && r.latest.After(l.read) {
				a.reload(l.dir)
			}
		}
	}
	want := slices.Sorted(maps.Keys(rows))
	changed := !slices.Equal(want, l.ghosts)
	if !changed {
		for name, r := range rows {
			old := l.uploadRows[name]
			if old == nil || old.dir != r.dir || old.size != r.size {
				changed = true
				break
			}
		}
	}
	l.uploadRows = rows
	if !changed {
		return
	}
	l.ghosts = want
	l.files = slices.DeleteFunc(l.files, func(f baidu.File) bool { return f.FsID < 0 && f.FsID != draftID })
	for _, name := range want {
		p := path.Join(l.dir, name)
		h := fnv.New32a()
		h.Write([]byte(p))
		r := rows[name]
		l.files = append(l.files, baidu.File{FsID: -int64(h.Sum32()) - 1, Path: p, Name: name, Size: r.size, IsDir: r.dir, Mtime: time.Now().Unix()})
	}
	l.sorted = baidu.Order{}
	l.dirty = true
}

func uploadLabel(r *uploadRow) string {
	if !r.active {
		return "已上传"
	}
	if r.sent <= 0 || r.size <= 0 {
		return "等待上传"
	}
	return "上传中 " + itoa(int(100*float64(r.sent)/float64(r.size))) + "%"
}
