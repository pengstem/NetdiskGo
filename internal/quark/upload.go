package quark

import (
	"bytes"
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
	"github.com/pengstem/NetdiskGo/internal/remote"
)

const uploadAPI = "https://drive.quark.cn/1/clouddrive"

// Upload follows Quark's preflight, whole-file deduplication and multipart
// upload protocol. Resume IDs are opaque local handles, never bearer tokens.
func (c *Client) Upload(ctx context.Context, local, remote string, parallel int, progress func(int64, int64), from *baidu.UploadState, note func(baidu.UploadState)) error {
	if !validPath(remote) || remote == "/" {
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
			state = uploadSnapshot(*from)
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
		s, err = c.beginUpload(ctx, remote, parent, state.Size, info.ModTime(), state.MD5, hex.EncodeToString(sha.Sum(nil)))
		if err != nil {
			return err
		}
		if s.Finish {
			c.expectFile(remote)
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
	if err = c.finishUpload(ctx, s); err != nil {
		return err
	}
	completed = true
	c.expectFile(remote)
	progress(state.Size, state.Size)
	return nil
}

func (c *Client) finishUpload(ctx context.Context, s *uploadSession) error {
	var result response[struct{ Finish *bool }]
	if err := c.api(ctx, uploadAPI+"/file/upload/finish", nil, map[string]string{"task_id": s.Task, "obj_key": s.Object}, &result); err != nil {
		return fmt.Errorf("夸克确认上传失败：%w", err)
	}
	if result.Data.Finish != nil && !*result.Data.Finish {
		return errors.New("夸克尚未确认上传完成")
	}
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

func (c *Client) beginUpload(ctx context.Context, remote, parent string, size int64, mtime time.Time, md5sum, sha1sum string) (*uploadSession, error) {
	typ, _, _ := mime.ParseMediaType(mime.TypeByExtension(path.Ext(remote)))
	if typ == "" {
		typ = "application/octet-stream"
	}
	request := map[string]any{
		"pdir_fid": parent, "file_name": path.Base(remote), "size": size, "dir_name": "",
		"l_created_at": mtime.UnixMilli(), "l_updated_at": mtime.UnixMilli(),
		"format_type": typ, "ccp_hash_update": md5sum != "", "same_path_reuse": false,
	}
	var pre struct {
		apiStatus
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
	if md5sum != "" {
		var hashes response[struct{ Finish bool }]
		if err := c.api(ctx, uploadAPI+"/file/update/hash", nil, map[string]string{"md5": md5sum, "sha1": sha1sum, "task_id": s.Task}, &hashes); err != nil {
			return nil, fmt.Errorf("夸克校验文件失败：%w", err)
		}
		if hashes.Data.Finish {
			s.Finish = true
			return s, nil
		}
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
	if s.partSize <= 0 || s.parts(size) > 10000 {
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
	size := state.Size
	var done int64
	for i, tag := range state.Parts {
		if tag != "" {
			done += min(s.partSize, size-int64(i)*s.partSize)
		}
	}
	progress(done, size)
	if s.workers > 0 {
		parallel = min(parallel, s.workers)
	}
	var mu sync.Mutex
	return remote.ForEach(ctx, len(state.Parts), parallel, func(ctx context.Context, i int) error {
		if state.Parts[i] != "" {
			return nil
		}
		off := int64(i) * s.partSize
		length := min(size-off, s.partSize)
		// Verify the ETag without reading the file twice.
		sum := md5.New()
		body := &uploadReader{ctx: ctx, src: io.NewSectionReader(f, off, length), report: func(data []byte) {
			mu.Lock()
			defer mu.Unlock()
			if ctx.Err() == nil {
				sum.Write(data)
				done += int64(len(data))
				progress(done, size)
			}
		}}
		tag, err := c.oss(ctx, s, i+1, body, length, "")
		if err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		if !strings.EqualFold(strings.Trim(tag, "\""), hex.EncodeToString(sum.Sum(nil))) {
			return errors.New("夸克上传分片校验失败")
		}
		state.Parts[i] = tag
		note(uploadSnapshot(*state))
		return nil
	})
}

// Receive requests an ordinary multipart upload without the optional
// whole-file deduplication pass, so the source is read only once.
func (c *Client) Receive(ctx context.Context, target string, src remote.Relay) error {
	if !validPath(target) || target == "/" || src.Size < 0 {
		return errors.New("夸克上传路径或大小无效")
	}
	parent, err := c.resolve(ctx, path.Dir(target))
	if err != nil {
		return err
	}
	s, err := c.beginUpload(ctx, target, parent, src.Size, time.Now(), "", "")
	if err != nil {
		return err
	}
	if s.Finish {
		return nil
	}
	tags, err := src.Parts(ctx, s.partSize, func(ctx context.Context, i int, _ int64, data []byte) (string, error) {
		return c.oss(ctx, s, i+1, bytes.NewReader(data), int64(len(data)), "")
	})
	if err != nil {
		return err
	}
	if err = c.joinParts(ctx, s, tags); err != nil {
		return err
	}
	return c.finishUpload(ctx, s)
}
