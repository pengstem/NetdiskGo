package quark

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pengstem/NetdiskGo/internal/baidu"
)

const uploadAPI = "https://drive.quark.cn/1/clouddrive"

// Upload follows Quark's preflight, whole-file deduplication and multipart
// upload protocol. Resume IDs are opaque local handles, never bearer tokens.
func (c *Client) Upload(ctx context.Context, local, remote string, parallel int, progress func(int64, int64), from *baidu.UploadState, note func(baidu.UploadState)) error {
	if !path.IsAbs(remote) || path.Clean(remote) != remote || remote == "/" || strings.ContainsAny(remote, "\\\x00") {
		return errors.New("夸克上传路径无效")
	}
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("请选择普通文件上传")
	}
	if progress == nil {
		progress = func(int64, int64) {}
	}
	if note == nil {
		note = func(baidu.UploadState) {}
	}
	parent, err := c.ensureDir(ctx, path.Dir(remote))
	if err != nil {
		return err
	}
	state := baidu.UploadState{Size: info.Size(), Mtime: info.ModTime().UnixNano()}
	var s *uploadSession
	if from != nil && from.Size == state.Size && from.Mtime == state.Mtime {
		c.mu.Lock()
		s = c.uploads[from.ID]
		delete(c.uploads, from.ID)
		c.mu.Unlock()
		if s != nil && s.parent == parent && s.remote == remote && time.Now().Before(s.expires) && len(from.Parts) == s.parts(state.Size) {
			state = *from
			state.Parts = slices.Clone(from.Parts)
		} else {
			s = nil
		}
	}
	if s == nil {
		sum := md5.New()
		sha := sha1.New()
		r := &uploadReader{ctx: ctx, src: f}
		n, err := io.CopyBuffer(io.MultiWriter(sum, sha), r, make([]byte, 256<<10))
		if err != nil {
			return err
		}
		if n != state.Size || !uploadUnchanged(f, info) {
			return errUploadChanged
		}
		state.MD5 = hex.EncodeToString(sum.Sum(nil))
		s, err = c.beginUpload(ctx, remote, parent, info, state.MD5, hex.EncodeToString(sha.Sum(nil)))
		if err != nil {
			return err
		}
		if s.Finish {
			progress(state.Size, state.Size)
			return nil
		}
		state.ID = uuid.NewString()
		state.Parts = make([]string, s.parts(state.Size))
		note(uploadSnapshot(state))
	}

	// Cache only interrupted sessions. A restart obtains fresh credentials.
	completed := false
	defer func() {
		if completed || baidu.Expired(err) {
			return
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.uploads == nil {
			c.uploads = make(map[string]*uploadSession)
		}
		for id, old := range c.uploads {
			if time.Now().After(old.expires) {
				delete(c.uploads, id)
			}
		}
		c.uploads[state.ID] = s
	}()
	if !s.joined {
		err = c.sendParts(ctx, f, s, &state, parallel, progress, note)
		if err != nil {
			return err
		}
		if !uploadUnchanged(f, info) {
			return errUploadChanged
		}
		if err = c.joinParts(ctx, s, state.Parts); err != nil {
			return err
		}
		s.joined = true
	}
	var result struct{ Data struct{ Finish *bool } }
	if err = c.api(ctx, uploadAPI+"/file/upload/finish", nil, map[string]string{"task_id": s.Task, "obj_key": s.Object}, &result); err != nil {
		return fmt.Errorf("夸克确认上传失败：%w", err)
	}
	if result.Data.Finish != nil && !*result.Data.Finish {
		return errors.New("夸克尚未确认上传完成")
	}
	completed = true
	progress(state.Size, state.Size)
	return nil
}

var errUploadChanged = errors.New("上传期间本地文件发生变化，请重新上传")

func uploadUnchanged(f *os.File, before os.FileInfo) bool {
	after, err := f.Stat()
	return err == nil && before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

func uploadSnapshot(state baidu.UploadState) baidu.UploadState {
	state.Parts = slices.Clone(state.Parts)
	return state
}

func (s *uploadSession) parts(size int64) int { return 1 + int(max(0, size-1)/s.partSize) }

func (c *Client) beginUpload(ctx context.Context, remote, parent string, info os.FileInfo, md5sum, sha1sum string) (*uploadSession, error) {
	typ, _, _ := mime.ParseMediaType(mime.TypeByExtension(path.Ext(remote)))
	if typ == "" {
		typ = "application/octet-stream"
	}
	request := map[string]any{
		"pdir_fid": parent, "file_name": path.Base(remote), "size": info.Size(), "dir_name": "",
		"l_created_at": info.ModTime().UnixMilli(), "l_updated_at": info.ModTime().UnixMilli(),
		"format_type": typ, "ccp_hash_update": true, "same_path_reuse": false,
	}
	var pre struct {
		Data     uploadSession
		Metadata struct {
			Size     int64 `json:"part_size"`
			Parallel int   `json:"part_thread"`
		}
	}
	if err := c.api(ctx, uploadAPI+"/file/upload/pre", nil, request, &pre); err != nil {
		return nil, fmt.Errorf("夸克预上传失败：%w", err)
	}
	s := &pre.Data
	if s.Finish {
		return s, nil
	}
	if s.Task == "" {
		return nil, errors.New("夸克未分配上传任务")
	}
	var hashes struct{ Data struct{ Finish bool } }
	if err := c.api(ctx, uploadAPI+"/file/update/hash", nil, map[string]string{"md5": md5sum, "sha1": sha1sum, "task_id": s.Task}, &hashes); err != nil {
		return nil, fmt.Errorf("夸克校验文件失败：%w", err)
	}
	if hashes.Data.Finish {
		s.Finish = true
		return s, nil
	}
	if _, err := s.address(); err != nil {
		return nil, err
	}
	s.parent, s.remote = parent, remote
	s.expires = time.Now().Add(time.Hour)
	if s.Type == "" {
		s.Type = typ
	}
	s.partSize, s.workers = pre.Metadata.Size, pre.Metadata.Parallel
	if s.partSize <= 0 || s.parts(info.Size()) > 10000 {
		return nil, errors.New("夸克返回的上传分片大小无效")
	}
	return s, nil
}

type uploadReader struct {
	ctx    context.Context
	src    io.Reader
	report func([]byte)
}

func (r *uploadReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.src.Read(p)
	if n > 0 && r.report != nil {
		r.report(p[:n])
	}
	return n, err
}

func (c *Client) sendParts(ctx context.Context, f *os.File, s *uploadSession, state *baidu.UploadState, parallel int, progress func(int64, int64), note func(baidu.UploadState)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	size := state.Size
	var done int64
	jobs := make(chan int, len(state.Parts))
	for i, tag := range state.Parts {
		if tag != "" {
			done += min(s.partSize, size-int64(i)*s.partSize)
		} else {
			jobs <- i
		}
	}
	close(jobs)
	progress(done, size)
	if s.workers > 0 {
		parallel = min(parallel, s.workers)
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range min(max(1, parallel), len(jobs)) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() != nil {
					return
				}
				off := int64(i) * s.partSize
				length := min(size-off, s.partSize)
				// OSS returns the part MD5 as its ETag. Hash the same bytes we
				// stream so the comparison costs no additional disk reads.
				sum := md5.New()
				body := &uploadReader{ctx: ctx, src: io.NewSectionReader(f, off, length), report: func(data []byte) {
					mu.Lock()
					defer mu.Unlock()
					if ctx.Err() != nil {
						return
					}
					sum.Write(data)
					done += int64(len(data))
					progress(done, size)
				}}
				tag, err := c.oss(ctx, s, i+1, body, length, "")
				if err != nil {
					cancel(err)
					return
				}
				mu.Lock()
				if !strings.EqualFold(strings.Trim(tag, "\""), hex.EncodeToString(sum.Sum(nil))) {
					mu.Unlock()
					cancel(errors.New("夸克上传分片校验失败"))
					return
				}
				state.Parts[i] = tag
				note(uploadSnapshot(*state))
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}
