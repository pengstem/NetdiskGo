package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/quark"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

// Each account has its own client and directory, independent of the
// browser's listing and thumbnail caches (IDs can collide across disks).
type relayDisk struct {
	uk                  int64
	name, provider, dir string
	client              diskClient
	verified, loading   bool
	problem             string
	items               []baidu.File
}

type relayState struct {
	disks    []*relayDisk
	src, dst *relayDisk
	selected *ui.Set[string]
	ctx      context.Context
	close    context.CancelFunc
	demo     *fakepan.Server
	cancel   context.CancelFunc
	queue    []*relayTask
	history  []*relayTask
	files    []baidu.File
	from, to string
	picking  *relayDisk
	speeds   []float64
	sampled  time.Time
	progress relayProgress
}

func (a *App) newRelay() *relayState {
	r := &relayState{selected: ui.NewSet[string]()}
	r.ctx, r.close = context.WithCancel(context.Background())
	s := a.sess
	dir := a.lastDir
	if dir == "" {
		dir = "/"
	}
	r.src = &relayDisk{uk: s.user.UK, provider: s.provider, name: s.user.Name, client: s.client, dir: dir, verified: true}
	r.disks = []*relayDisk{r.src}
	if a.fake {
		r.demo = fakepan.New()
		provider := quark.Provider
		if s.provider == provider {
			provider = ""
		}
		r.disks = append(r.disks, &relayDisk{uk: 43, provider: provider, name: "演示账号二", dir: "/", client: baidu.OpenAt(baidu.Credentials{BDUSS: "fake", UID: 2}, r.demo.URL), verified: true})
	} else {
		for _, acc := range a.accountList() {
			if acc.UK == 0 || acc.UK == s.user.UK {
				continue
			}
			d := &relayDisk{uk: acc.UK, name: acc.Name, provider: acc.Provider, dir: "/", client: openDisk(acc.Credentials)}
			r.disks = append(r.disks, d)
		}
	}
	a.relay = r
	for _, d := range r.disks {
		if d.provider == r.src.provider {
			continue
		}
		r.dst = d
		break
	}
	return r
}

func (a *App) stopRelay() {
	if r := a.relay; r != nil {
		r.close()
		if r.demo != nil {
			r.demo.Close()
		}
		a.relay = nil
	}
}

// Preserve rotated cookies without promoting the other account or
// writing back after the active session has changed.
func (a *App) persistRelay(active diskClient, d *relayDisk) {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if a.store == nil || active != a.saving {
		return
	}
	for i, acc := range a.accounts {
		if i > 0 && acc.UK == d.uk {
			cr := d.client.Credentials()
			if cr != acc.Credentials {
				a.accounts[i].Credentials = cr
				if err := a.writeAccounts(); err != nil {
					log.Printf("session: save: %v", err)
				}
			}
			return
		}
	}
}

func (a *App) readRelay(r *relayState, d *relayDisk, dir string) {
	if d.loading {
		return
	}
	if d == r.picking {
		r.selected.Clear()
	}
	d.dir, d.items, d.problem, d.loading = dir, nil, "", true
	active := a.sess.client
	a.refresh()
	go func() {
		var err error
		if !d.verified {
			var user *baidu.User
			user, err = d.client.User(r.ctx)
			if err == nil && user.UK != d.uk {
				err = errors.New("账号与保存的登录不一致，请重新登录")
			}
			if errors.Is(err, baidu.ErrNotLoggedIn) {
				err = errors.New("登录已过期，请重新添加此账号")
			}
			if err == nil {
				d.client.OnChange(func() { a.persistRelay(active, d) })
				a.persistRelay(active, d)
			}
		}
		verified := err == nil
		var files []baidu.File
		if verified {
			files, err = d.client.List(r.ctx, dir, baidu.Order{By: "name"})
		}
		a.updateFor(active, func() {
			if a.relay != r {
				return
			}
			d.loading, d.verified = false, verified
			if err != nil {
				d.problem = err.Error()
				return
			}
			sortFiles(files, baidu.Order{By: "name"})
			d.items = files
		})
	}()
}

type relayTask struct {
	src, dst *relayDisk
	from, to string
	files    []baidu.File
	status   string
	failed   bool
}

func (a *App) enqueueRelay(r *relayState) {
	if len(r.files) == 0 || r.to == "" || r.dst == nil || r.src.provider == r.dst.provider || r.src.uk == r.dst.uk || !r.src.verified || !r.dst.verified {
		return
	}
	r.queue = append(r.queue, &relayTask{src: r.src, dst: r.dst, from: r.from, to: r.to, files: r.files})
	r.files, r.from, r.to = nil, "", ""
	a.startRelay(r)
	a.refresh()
}

func (a *App) startRelay(r *relayState) {
	if r.cancel != nil || len(r.queue) == 0 {
		return
	}
	task := r.queue[0]
	src, dst, files := task.src, task.dst, task.files
	ctx, cancel := context.WithCancel(r.ctx)
	r.cancel = cancel
	r.speeds = nil
	r.sampled = time.Time{}
	r.progress = relayProgress{name: files[0].Name, size: files[0].Size}
	a.refresh()
	active := a.sess.client
	go func() {
		job := relayJob{src: src.client, dst: dst.client}
		// Sample both sides on one clock, including when a request stalls.
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case now := <-ticker.C:
					m := job.meter.Load()
					if m == nil {
						continue
					}
					snapshot := m.sample(now)
					a.updateFor(active, func() {
						if a.relay == r {
							r.progress = snapshot
							if now.Sub(r.sampled) >= time.Second {
								r.sampled = now
								r.speeds = append(r.speeds, snapshot.up)
								if len(r.speeds) > speedHistory {
									r.speeds = r.speeds[1:]
								}
							}
						}
					})
				}
			}
		}()
		err := job.copy(ctx, files, task.from, task.to)
		if err != nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		cancel()
		<-stopped
		a.updateFor(active, func() {
			if a.relay != r {
				return
			}
			r.cancel = nil
			switch {
			case errors.Is(err, context.Canceled):
				task.status = fmt.Sprintf("已取消，已保留 %d 个传输完成的文件", job.copied)
				if job.copied == 0 {
					task.status = "已取消分享"
				}
			case err != nil:
				task.status, task.failed = err.Error(), true
			default:
				task.status = "已完成"
			}
			if dst.client == active {
				a.reload(task.to)
			}
			r.queue[0] = nil
			r.queue = r.queue[1:]
			r.history = append([]*relayTask{task}, r.history[:min(len(r.history), 49)]...)
			a.startRelay(r)
		})
	}()
}

type relayJob struct {
	src, dst diskClient
	copied   int
	meter    atomic.Pointer[relayMeter]
}

// Resolve collisions in the destination account. Each folder is copied
// into a new directory, including empty folders.
func (j *relayJob) copy(ctx context.Context, files []baidu.File, from, to string) error {
	existing, err := j.dst.List(ctx, to, baidu.Order{})
	if err != nil {
		return fmt.Errorf("读取目标目录失败：%w", err)
	}
	taken := make(map[string]bool, len(existing))
	for _, f := range existing {
		taken[strings.ToLower(f.Name)] = true
	}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := f.Name
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") || f.Path != path.Join(from, name) || f.Size < 0 && !f.IsDir {
			return errors.New("源文件信息无效，请刷新后重试")
		}
		if taken[strings.ToLower(name)] {
			name = freeName(name, taken)
		}
		taken[strings.ToLower(name)] = true
		target := path.Join(to, name)

		if f.IsDir {
			children, err := j.src.List(ctx, f.Path, baidu.Order{})
			if err != nil {
				return fmt.Errorf("读取「%s」失败：%w", name, err)
			}
			if err = j.dst.Mkdir(ctx, target); err != nil {
				return fmt.Errorf("创建「%s」失败：%w", name, err)
			}
			if err = j.copy(ctx, children, f.Path, target); err != nil {
				return err
			}
			continue
		}
		m := &relayMeter{name: name, size: f.Size, start: time.Now(), completed: j.copied}
		j.meter.Store(m)
		stream := remote.Relay{Source: j.src, Expired: baidu.Expired, Path: f.Path, Size: f.Size, MD5: f.MD5, Read: m.read.Store, Progress: m.sent.Store}
		if err := j.dst.Receive(ctx, target, stream); err != nil {
			return fmt.Errorf("分享「%s」失败：%w", name, err)
		}
		j.copied++
	}
	return nil
}

type relayMeter struct {
	name       string
	size       int64
	start      time.Time
	completed  int
	read, sent atomic.Int64
}

type relayProgress struct {
	name             string
	size, read, sent int64
	completed        int
	down, up         float64
}

// Show the rate since the start of the file. The upload counter advances
// in complete, confirmed parts, which can be several seconds apart.
func (m *relayMeter) sample(now time.Time) relayProgress {
	v := relayProgress{name: m.name, size: m.size, completed: m.completed}
	v.sent, v.read = m.sent.Load(), m.read.Load()
	if sec := now.Sub(m.start).Seconds(); sec > 0 {
		v.down = float64(v.read) / sec
		v.up = float64(v.sent) / sec
	}
	return v
}
