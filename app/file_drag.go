package app

import (
	"context"
	"io"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
)

// Drag from the download button so dragging across rows still selects them.
func (a *App) dragDownload(button ui.Element, chosen func() []baidu.File) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		return
	}
	var start ui.Point
	var armed bool
	button.Tooltip("点击下载，或拖到本地文件夹保存文件").DragAxis().OnPointer(func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			start, armed = e.Window, e.Button == 0
		case ui.PointerMove:
			dx, dy := e.Window.X-start.X, e.Window.Y-start.Y
			if armed && dx*dx+dy*dy >= 36 {
				armed = false
				a.startFileDrag(chosen())
			}
		default:
			armed = false
		}
	})
}

func (a *App) startFileDrag(files []baidu.File) {
	m, x := a.xfer, &a.transfers
	if m == nil || len(files) == 0 || a.win == nil {
		return
	}
	for _, f := range files {
		if f.IsDir || f.Size < 0 || !filepath.IsLocal(f.Name) || filepath.Base(f.Name) != f.Name {
			a.toast("只能拖出普通文件，请点击下载保存所选项目", "")
			return
		}
	}
	// The OS can request several files at once, even after the pointer
	// is released. Keep the session alive until OnRelease, not just Done.
	if x.dragContext == nil {
		x.dragContext, x.cancelDrags = context.WithCancel(context.Background())
	}
	err := mygo.StartFileDrag(x.dragContext, a.win, a.filePromises(files), mygo.FileDragOptions{
		Done: func(result mygo.DragResult) {
			if result.Err != nil && a.xfer == m {
				a.toast("无法拖出文件，请点击下载重试", "error")
			}
		},
		OnRelease: func() {
			if a.xfer == m {
				x.dragFiles -= len(files)
			}
		},
	})
	if err != nil {
		a.toast("无法拖出文件，请点击下载重试", "error")
		return
	}
	x.dragFiles += len(files)
}

func (a *App) filePromises(files []baidu.File) []transfer.FilePromise {
	m := a.xfer
	slots := make(chan struct{}, 3)
	promises := make([]transfer.FilePromise, len(files))
	for i, f := range files {
		promises[i] = transfer.FilePromise{
			Name: f.Name, Size: f.Size,
			Write: func(ctx context.Context, w io.Writer) error {
				select {
				case slots <- struct{}{}:
					defer func() { <-slots }()
				case <-ctx.Done():
					return ctx.Err()
				}
				err := m.DownloadTo(ctx, w, f.Path, f.Size, f.ETag)
				// Finder can request data after Done has reported a successful drop.
				if err != nil && ctx.Err() == nil {
					a.update(func() {
						if a.xfer == m {
							a.toast("无法保存「"+f.Name+"」，请点击下载重试", "error")
						}
					})
				}
				return err
			},
		}
	}
	return promises
}
