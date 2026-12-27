package app

import (
	"context"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// accountList holds a server snapshot for shares, the recycle bin or
// offline tasks. Only replace the list when the current account still owns it.
type accountList[T any] struct {
	items           []T
	loaded, loading bool
	reloadPending   bool
	err             string
	version         uint64
	busy            map[int64]bool
	polled          time.Time
}

func (l *accountList[T]) load(a *App, fetch func(context.Context) ([]T, error), beforeReplace func([]T)) {
	if l.loading {
		l.reloadPending = true
		return
	}
	l.loading, l.err = true, ""
	c, version := a.sess.client, l.version
	go func() {
		items, err := fetch(context.Background())
		a.updateFor(c, func() {
			l.loading = false
			if l.reloadPending {
				l.reloadPending = false
				l.load(a, fetch, beforeReplace)
				return
			}
			if version != l.version {
				return // a successful removal supersedes an in-flight refresh
			}
			l.version++
			l.polled = time.Now()
			if err != nil {
				l.err = err.Error()
				if l.loaded {
					a.toast(l.err, "error")
				}
				return
			}
			if beforeReplace != nil {
				beforeReplace(items)
			}
			l.items, l.loaded = items, true
		})
	}()
}

type listLabels struct{ failure, icon, empty, detail string }

func (l *accountList[T]) view(a *App, t *ui.Theme, p *palette, labels listLabels, retry func(), key func(T) int64, row func(T, ui.ListRow)) {
	ui.Column().Style(s.Grow(1)).Children(func() {
		ui.DynamicOn(func() uint64 { a.revision.Get(); return l.version }, func(_ uint64) {
			switch {
			case !l.loaded && l.err != "":
				emptyState(t, p, "triangle-alert", labels.failure, l.err, retry)
			case !l.loaded:
				skeletonRows(t, p)
			case len(l.items) == 0:
				emptyState(t, p, labels.icon, labels.empty, labels.detail, nil)
			default:
				ui.List(l.items, key, row).Style(s.Grow(1), s.Padding(4, 10, 20))
			}
		})
	})
}

func (l *accountList[T]) act(a *App, id int64, run func(context.Context) error, success func()) {
	if l.busy == nil {
		l.busy = make(map[int64]bool)
	}
	l.busy[id] = true
	a.refresh()
	c := a.sess.client
	go func() {
		err := run(context.Background())
		a.updateFor(c, func() {
			delete(l.busy, id)
			if err != nil {
				a.toast(err.Error(), "error")
				return
			}
			success()
		})
	}()
}
