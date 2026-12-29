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

const accountRowHeight = 44

type listLabels struct{ failure, icon, empty, detail string }

func (l *accountList[T]) view(a *App, t *ui.Theme, p *palette, labels listLabels, retry func(), height float32, key func(T) int64, row func(T, ui.ListRow)) {
	ui.Column().Style(s.Grow(1)).Children(func() {
		// Keep the list and its scroll position through polling and removals.
		// Only a new snapshot changes its rows, not unrelated app updates.
		version := ui.NewMemo(func() uint64 { a.revision.Get(); return l.version })
		type state struct {
			loaded, empty bool
			err           string
		}
		ui.DynamicOn(func() state {
			a.revision.Get()
			if !l.loaded {
				return state{err: l.err}
			}
			return state{loaded: true, empty: len(l.items) == 0}
		}, func(v state) {
			switch {
			case v.err != "":
				emptyState(t, p, "triangle-alert", labels.failure, v.err, retry)
			case !v.loaded:
				skeletonRows(t, p)
			case v.empty:
				emptyState(t, p, labels.icon, labels.empty, labels.detail, nil)
			default:
				items := func() []T { version.Get(); return l.items }
				ui.List(items, key, row).RowHeight(height).MoveAnimation(motionPanel).Style(s.Grow(1), s.Padding(4, 10, 20))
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
