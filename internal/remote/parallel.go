package remote

import (
	"context"
	"sync"
	"sync/atomic"
)

type Work = func(context.Context, int) error

// ForEach processes indices [0, count) at most once, using the caller as one
// worker. On failure, cancel other requests and wait for all workers to exit.
func ForEach(ctx context.Context, count, parallel int, work Work) error {
	return ForEachWorker(ctx, count, max(1, parallel), func() Work { return work })
}

// ForEachWorker gives each worker its own scratch space for the whole batch.
func ForEachWorker(ctx context.Context, count, parallel int, initWork func() Work) error {
	if count == 0 || parallel == 0 {
		return context.Cause(ctx)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var next atomic.Int64
	worker := func() {
		work := initWork()
		for ctx.Err() == nil {
			i := int(next.Add(1)) - 1
			if i >= count {
				return
			}
			if err := work(ctx, i); err != nil {
				cancel(err)
				return
			}
		}
	}
	var wg sync.WaitGroup
	for range min(count, parallel) - 1 {
		wg.Go(worker)
	}
	worker()
	wg.Wait()
	return context.Cause(ctx)
}
