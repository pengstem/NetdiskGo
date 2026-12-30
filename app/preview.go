package app

import (
	"context"
	"errors"
	"math"
	"net/url"
	"path"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/vorbis"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"golang.org/x/text/encoding/simplifiedchinese"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/document"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

// Preview limits: files larger than these are not loaded into memory.
var (
	imageLimit  int64 = 50 << 20
	textLimit   int64 = 8 << 20
	pdfLimit    int64 = 200 << 20
	officeLimit int64 = 32 << 20
)

// thumbMatch ties a file's thumbnail to its picture in the preview, which
// grows from it and shrinks back to it.
type thumbMatch struct{ id int64 }

// previewState is the file being previewed.
type previewState struct {
	file   baidu.File
	kind   kind
	group  []baidu.File // the pictures beside it, for the arrows
	cancel context.CancelFunc

	loading  bool
	progress float32
	err      string

	thumb   *ui.Bitmap
	image   ui.ImageSource
	video   *ui.VideoPlayer // animated pictures
	data    []byte          // the picture's file, to copy
	zoom    float32
	pan     ui.Point
	dismiss ui.Point
	// follow is set while the fingers pinch or pan the picture, which
	// then follows them at once rather than easing after them.
	follow bool
	view   ui.Rect // the viewer's box in the last frame

	buf         *editor.Buffer
	ed          editor.State
	markdown    string
	anchor      string // initial destination of a relative Markdown link
	linkCancel  context.CancelFunc
	hasOutline  *ui.Signal[bool]
	hideOutline bool
	source      bool // view the original text in the source editor

	doc       *document.Doc
	pages     []pdfPage
	pdfBase   float32 // how wide the pages fit the window
	pdfScroll *ui.ScrollState
	changed   *ui.Signal[int]
	finding   *ui.Signal[bool]
	findBar   *ui.FindBarElement
	drag      *ui.Signal[ui.Point]
	scale     float32

	player *audio.Player
	stream *remote.File
}

func (pv *previewState) close() {
	if pv.cancel != nil {
		pv.cancel()
	}
	if pv.linkCancel != nil {
		pv.linkCancel()
	}
	if pv.player != nil {
		pv.player.Close()
	}
	if pv.video != nil {
		pv.video.Close()
	}
	if pv.doc != nil {
		doc := pv.doc
		go doc.Close()
	}
}

// openPreview shows a file's content: in the overlay for what the app
// shows itself, in the external player for video and audio it does not play.
func (a *App) openPreview(f baidu.File) {
	a.openPreviewAt(f, "")
}

func (a *App) openPreviewAt(f baidu.File, anchor string) {
	k := kindOf(&f)
	switch {
	case k == kindVideo:
		a.playExternal(f)
		return
	case k == kindAudio && !inAppAudio(f.Name):
		a.playExternal(f)
		return
	}
	if a.pv != nil {
		a.pv.close()
	}
	pv := &previewState{file: f, kind: k, anchor: anchor, zoom: 1, pdfScroll: ui.NewScrollState(), changed: ui.NewSignal(0), finding: ui.NewSignal(false), drag: ui.NewSignal(ui.Point{})}
	if k == kindImage {
		if l := a.listings[path.Dir(f.Path)]; l != nil {
			for _, g := range l.files {
				if kindOf(&g) == kindImage {
					pv.group = append(pv.group, g)
				}
			}
		}
		if f.Thumb != "" && a.thumbs != nil {
			for _, small := range []bool{false, true} {
				if e := a.thumbs.entries[thumbKeyOf(&f, small)]; e != nil && e.bmp != nil && pv.thumb == nil {
					pv.thumb = e.bmp
				}
			}
		}
	}
	a.pv = pv
	a.loadPreview(pv)
	a.refresh()
}

func inAppAudio(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp3", ".ogg", ".oga", ".wav":
		return true
	}
	return false
}

// closePreview closes the overlay.
func (a *App) closePreview() {
	if a.pv != nil {
		a.pv.close()
		a.pv = nil
		a.refresh()
	}
}

// loadPreview reads the file into memory and decodes it, on goroutines.
func (a *App) loadPreview(pv *previewState) {
	s := a.sess
	if s == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	pv.cancel = cancel
	var limit int64
	switch pv.kind {
	case kindImage:
		limit = imageLimit
	case kindText, kindCode, kindMarkdown:
		limit = textLimit
	case kindSheet, kindDoc:
		if !document.SupportsOffice(pv.file.Name) {
			return
		}
		limit = officeLimit
	case kindPDF:
		limit = pdfLimit
	case kindAudio:
		if pv.file.Size < 0 {
			pv.err = "无法确定音频大小，请下载后播放"
			return
		}
		a.startAudio(ctx, pv)
		return
	default:
		return // shows what it is, with nothing to load
	}
	pv.loading = true
	f := pv.file
	go func() {
		last := time.Now()
		data, err := remote.ReadAll(ctx, remote.FileSource(s.client, f.Size, f.ETag), baidu.Expired, f.Path, f.Size, limit, func(done int64) {
			if time.Since(last) < 50*time.Millisecond || f.Size <= 0 {
				return
			}
			last = time.Now()
			frac := float32(float64(done) / float64(f.Size))
			a.update(func() { pv.progress = frac })
		})
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			a.update(func() { pv.loading, pv.err = false, previewError(err) })
			return
		}
		switch pv.kind {
		case kindImage:
			img, decoder, err := decodePreviewImage(data)
			a.update(func() {
				if ctx.Err() != nil || a.pv != pv {
					return
				}
				pv.loading, pv.progress = false, 1
				if decoder != nil && err == nil {
					// The player creates reactive UI state on the main thread.
					pv.video, err = ui.NewVideoPlayer(decoder)
				}
				if err != nil {
					pv.err = "这种图片格式无法预览"
					if errors.Is(err, remote.ErrTooLarge) {
						pv.err = previewError(err)
					}
					return
				}
				pv.image, pv.data = img, data
				if pv.video != nil {
					pv.video.SetLoop(true)
				}
			})
		case kindPDF, kindSheet, kindDoc:
			doc, err := document.Open(ctx, pv.file.Name, data)
			if ctx.Err() != nil {
				if doc != nil {
					doc.Close()
				}
				return
			}
			a.update(func() {
				pv.loading = false
				if err != nil {
					pv.err = err.Error()
					return
				}
				if a.pv != pv {
					go doc.Close()
					return
				}
				pv.doc = doc
				pv.pages = make([]pdfPage, len(doc.Pages))
			})
		default:
			text := decodeText(data)
			a.update(func() {
				pv.loading = false
				if pv.kind == kindMarkdown {
					pv.markdown = text
					pv.hasOutline = ui.NewSignal(false)
				}
				pv.buf = editor.NewBuffer(text)
				pv.buf.SetLanguage(editor.LanguageFor(pv.file.Name))
				pv.ed = editor.State{
					Buffer: pv.buf, ReadOnly: true, NoScrollPastEnd: true,
					SoftWrap: pv.kind != kindCode, NoStickyScroll: pv.kind != kindCode,
					BracketColors: pv.kind == kindCode,
				}
				if pv.kind == kindMarkdown {
					pv.ed.LineHeight = 1.8
				}
				if pv.kind == kindText {
					pv.setTextSource(!strings.EqualFold(path.Ext(pv.file.Name), ".txt"))
				}
			})
		}
	}()
}

// Both presentations share one virtualized editor, buffer, search and
// selection. A log or configuration opens with its original line numbers.
func (pv *previewState) setTextSource(source bool) {
	pv.source = source
	ed := &pv.ed
	ed.NoActiveLine, ed.NoIndentGuides, ed.NoFolding = !source, !source, !source
	if source {
		ed.Font, ed.LineHeight = editor.Font{}, 0
		ed.LineNumbers, ed.CursorShape = editor.LineNumbersOn, editor.CursorBar
	} else {
		ed.Font, ed.LineHeight = editor.Font{Family: "system-ui", Size: readingSize}, readingLeading
		ed.LineNumbers, ed.CursorShape = editor.LineNumbersOff, editor.CursorNone
	}
}

func previewError(err error) string {
	if errors.Is(err, remote.ErrTooLarge) {
		return "文件过大，无法直接预览。\n请下载后查看。"
	}
	return err.Error()
}

// decodeText reads text as UTF-8, else as GB18030, as Chinese Windows
// writes it.
func decodeText(data []byte) string {
	data = []byte(strings.TrimPrefix(string(data), "\ufeff"))
	if utf8.Valid(data) {
		return string(data)
	}
	if out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(data); err == nil {
		return string(out)
	}
	return strings.ToValidUTF8(string(data), "�")
}

// startAudio plays an audio file as it streams into memory.
func (a *App) startAudio(ctx context.Context, pv *previewState) {
	s := a.sess
	pv.loading = true
	// Music can buffer further ahead than interface sounds, riding out
	// the pause macOS takes while its appearance changes.
	audio.SetLatency(audio.LatencyPlayback)
	f := pv.file
	go func() {
		stream := remote.Open(ctx, remote.FileSource(s.client, f.Size, f.ETag), baidu.Expired, f.Path, f.Size)
		p, err := audio.OpenStream(stream)
		if ctx.Err() != nil {
			if p != nil {
				p.Close()
			}
			return
		}
		a.update(func() {
			pv.loading = false
			if err != nil {
				pv.err = "无法播放：" + err.Error()
				return
			}
			if a.pv != pv {
				p.Close()
				return
			}
			pv.player, pv.stream = p, stream
			p.Play()
		})
	}()
}

// step shows the picture before (-1) or after (+1) in its folder.
func (a *App) step(d int) {
	pv := a.pv
	if pv == nil || len(pv.group) < 2 {
		return
	}
	i := (pv.groupIndex() + d + len(pv.group)) % len(pv.group)
	a.openPreview(pv.group[i])
}

// previewOverlay shows the file being previewed over the window.
func (a *App) previewOverlay(t *ui.Theme, p *palette) {
	ui.DynamicOn(func() *previewState { a.revision.Get(); return a.pv }, func(pv *previewState) {
		if pv == nil {
			return
		}
		ui.Overlay(func() {
			root := ui.Box().Key("preview").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0), ui.Animate(&ui.Transition{Animation: motionHover, Opacity: true}), style.Enter(style.Opacity(0)), style.Exit(style.Opacity(0))).Modal().Focusable().FocusRing(false).AutoFocus()
			root.Children(func() {
				ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0), style.Background(previewScrim(t)), style.Opacity(func() float32 { return 1 - min(float32(math.Abs(float64(pv.drag.Get().Y)))/420, 0.7) })).OnClick(a.closePreview)
				ui.Column().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0)).Children(func() {
					// Keep the panel mounted while data streams, progress changes and document pages render.
					ui.DynamicOn(func() bool { a.revision.Get(); return pv.loading }, func(bool) {
						a.previewBar(t, p, pv)
						ui.Box().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Padding(0, 24, 24, 24)).Children(func() {
							a.previewBody(t, p, pv)
						})
					})
				})
				root.OnShortcut(0, ui.KeyEscape, func() {
					if pv.finding.Peek() {
						pv.finding.Set(false)
						root.Focus()
					} else {
						a.closePreview()
					}
				})
				if pv.kind != kindAudio {
					root.OnShortcut(0, ui.KeySpace, func() {
						if !pv.finding.Peek() {
							a.closePreview()
						}
					})
				}
				if pv.kind == kindImage {
					for key, d := range map[ui.Key]int{ui.KeyLeft: -1, ui.KeyBack: -1, ui.KeyRight: 1, ui.KeyForward: 1} {
						root.OverlayShortcut(0, key, func() { a.step(d) })
					}
					root.OverlayShortcut(ui.Cmd, ui.KeyC, func() {
						if pv.hasImage() {
							a.copyImage(pv.file, pv.data)
						}
					})
				}
				for key, factor := range map[ui.Key]float32{ui.KeyEqual: 1.5, ui.KeyMinus: 1 / 1.5, ui.Key0: 0} {
					root.OverlayShortcut(ui.Cmd, key, func() {
						if pv.zoomable() {
							pv.zoomStep(factor)
						}
					})
				}
			})
		})
	})
}

func (pv *previewState) invalidate() { pv.changed.Set(pv.changed.Peek() + 1) }

func previewScrim(t *ui.Theme) style.Color {
	if t.Dark {
		return style.RGBA(8, 8, 7, 0.92)
	}
	return style.RGBA(20, 20, 18, 0.86)
}

// previewBar is the file's name and actions above it.
func (a *App) previewBar(t *ui.Theme, p *palette, pv *previewState) {
	c := ui.Current()
	bar := ui.Untrack(c.TitleBar().Get)
	white := style.Hex("#ecece8")
	ui.Row().Style(style.Height(barHeight()), style.PaddingStart(max(bar.Left, 0)+20), style.PaddingEnd(bar.Right+8), style.Gap(12), style.Align(style.Center), style.TextColor(white)).DragWindow().
		Style(previewEnter(-12)).Children(func() {
		lk := pv.kind.look(p)
		ui.Icon(icon(lk.icon)).Style(style.FontSize(18), style.TextColor(style.RGBA(236, 236, 232, 0.6)))
		ui.Column().Style(style.Gap(1), style.Shrink(1)).Children(func() {
			ui.Text(pv.file.Name).Style(style.FontWeight(500), style.SingleLine(true)).TruncateMiddle().TooltipTruncated()
			ui.Text(func() string {
				pv.changed.Get()
				meta := lk.label + " · " + humanSize(pv.file.Size)
				if pv.doc != nil {
					meta += " · 第 " + itoa(pv.pdfShown()+1) + " / " + itoa(len(pv.doc.Pages)) + " 页"
				}
				if pv.hasImage() {
					w, h := pv.imageSize()
					meta += " · " + itoa(int(w)) + "×" + itoa(int(h))
				}
				if n := len(pv.group); n > 1 {
					meta += " · " + itoa(pv.groupIndex()+1) + " / " + itoa(n)
				}
				return meta
			}).Style(captionText, style.FontFeatures("tnum"), style.TextColor(white.Alpha(0.6)), style.SingleLine(true))
		})
		ui.Spacer()
		if pv.zoomable() {
			glassButton("zoom-out", "缩小").OnClick(func() {
				pv.zoomStep(1 / 1.5)
			})
			ui.Text(func() string { pv.changed.Get(); return itoa(int(pv.zoom*100+0.5)) + "%" }).Style(style.Width(48), style.TextAlign(style.Center), style.FontFeatures("tnum"), style.TextColor(white.Alpha(0.75))).ContentTransition(ui.ContentTransition{Numeric: true})
			glassButton("zoom-in", "放大").OnClick(func() {
				pv.zoomStep(1.5)
			})
		}
		if pv.kind == kindImage && pv.hasImage() {
			glassButton("copy", "复制图片").OnClick(func() {
				a.copyImage(pv.file, pv.data)
			})
		}
		if pv.kind == kindCode && pv.buf != nil {
			pv.bookmarks(t.Accent)
		}
		if pv.buf != nil {
			glassButton("search", "页内查找").OnClick(pv.find)
			glassButton("copy", "复制全文").OnClick(func() {
				a.copy(pv.buf.String(), "已复制全文")
			})
		}
		if pv.kind == kindMarkdown && pv.buf != nil {
			ui.DynamicOn(func() string {
				if !pv.outlineAvailable(c) {
					return ""
				}
				if pv.hideOutline {
					return "显示目录"
				}
				return "隐藏目录"
			}, func(label string) {
				if label != "" {
					glassButton("list", label).OnClick(func() { pv.hideOutline = !pv.hideOutline; pv.invalidate() })
				}
			})
			ui.DynamicOn(func() bool { pv.changed.Get(); return pv.source }, func(src bool) {
				label := "源码"
				if src {
					label = "预览"
				}
				glassButton("file-code", label).OnClick(func() { pv.finding.Set(false); pv.source = !src; pv.invalidate() })
			})
		}
		if pv.kind == kindText && pv.buf != nil {
			ui.DynamicOn(func() bool { pv.changed.Get(); return pv.source }, func(src bool) {
				ic, label := "file-code", "源文本"
				if src {
					ic, label = "file-text", "阅读视图"
				}
				glassButton(ic, label).OnClick(func() { pv.setTextSource(!src); pv.invalidate() })
			})
		}
		if pv.kind == kindAudio || pv.kind == kindVideo {
			glassButton("external-link", "在 "+string(a.settings.selectedPlayer())+" 中播放").OnClick(func() {
				if pv.player != nil {
					pv.player.Pause()
				}
				a.playExternal(pv.file)
			})
		}
		download := glassButton("download", "下载").OnClick(func() { a.downloadPreview(pv) })
		a.dragDownload(download, func() []baidu.File { return []baidu.File{pv.file} })
		glassButton("x", "关闭").OnClick(func() {
			a.closePreview()
		})
	})
}

// Bookmarks live only for this read-only preview. Keep them in document
// order so jumps stay predictable even when the user reads backwards.
func (pv *previewState) bookmarks(accent style.Color) {
	ed := &pv.ed
	ed.GutterMarkColumn = true
	ed.GutterMarkHint = editor.GutterMark{Icon: editor.GutterBookmark, Color: accent.Alpha(0.5), Tooltip: "添加书签"}
	ed.OnGutterMarkClick = func(line int) {
		i := sort.Search(len(ed.GutterMarks), func(i int) bool { return ed.GutterMarks[i].Line >= line })
		if i < len(ed.GutterMarks) && ed.GutterMarks[i].Line == line {
			ed.GutterMarks = slices.Delete(ed.GutterMarks, i, i+1)
		} else {
			ed.GutterMarks = slices.Insert(ed.GutterMarks, i, editor.GutterMark{
				Line: line, Icon: editor.GutterBookmark, Color: accent, Tooltip: "移除书签",
			})
		}
		pv.invalidate()
	}
	menuButton(glassButton("bookmark", "行书签"), func(m *ui.Menu) {
		line := ed.CursorPos().Line
		label := "添加当前行书签"
		if slices.ContainsFunc(ed.GutterMarks, func(mark editor.GutterMark) bool { return mark.Line == line }) {
			label = "移除当前行书签"
		}
		m.Item(label).OnClick(func() { ed.OnGutterMarkClick(line) })
		if len(ed.GutterMarks) == 0 {
			return
		}
		m.Separator()
		for _, mark := range ed.GutterMarks {
			m.Item("第 " + itoa(mark.Line+1) + " 行").OnClick(func() {
				ed.GoTo(editor.Pos{Line: mark.Line})
			})
		}
		m.Separator()
		m.Item("清空书签").OnClick(func() { ed.GutterMarks = nil; pv.invalidate() })
	})
}

// Keep a readable preview open for background saves. When the only
// content is a download prompt, take the user straight to the file.
func (a *App) downloadPreview(pv *previewState) {
	if a.pv != pv || a.xfer == nil {
		return
	}
	reveal := pv.err != "" || (!pv.loading && !pv.hasImage() && pv.doc == nil && pv.player == nil && pv.buf == nil)
	if reveal {
		a.closePreview()
	}
	a.downloadFile(pv.file, reveal)
}

// zoomable reports whether the preview zooms: a picture or a paginated document.
func (pv *previewState) zoomable() bool {
	return pv.kind == kindImage && pv.hasImage() || pv.doc != nil
}

func (pv *previewState) hasImage() bool { return pv.image != nil || pv.video != nil }

func (pv *previewState) imageSize() (w, h float32) {
	if pv.video != nil {
		iw, ih := pv.video.Size()
		return float32(iw), float32(ih)
	}
	return ui.ImageSize(pv.image)
}

// zoomBy zooms the picture by f, within 1 to 8 times; 0 fits it to the
// window again.
func (pv *previewState) zoomBy(f float32) {
	pv.zoom = clamp(pv.zoom*f, 1, 8)
	pv.invalidate()
	if pv.zoom == 1 {
		pv.pan = ui.Point{}
	}
}

// zoomAt zooms the picture by f, within 1 to 8 times, keeping the point
// under (x, y) in the viewer where it is.
func (pv *previewState) zoomAt(f, x, y float32) {
	old := pv.zoom
	pv.zoomBy(f)
	if pv.zoom == 1 || pv.zoom == old {
		return
	}
	// The picture shows centered in the viewer, moved by the pan.
	r := pv.zoom / old
	dx, dy := x-pv.view.W/2-pv.pan.X, y-pv.view.H/2-pv.pan.Y
	pv.pan.X += dx * (1 - r)
	pv.pan.Y += dy * (1 - r)
}

// glassButton is a round icon button over the dark preview backdrop.
func glassButton(ic, label string) ui.Element {
	b := ui.ButtonBase().Label(label).Tooltip(label).Style(style.HitSlop(4), style.Width(32), style.Height(32), style.Radius(16), style.Align(style.Center), style.Justify(style.Center), style.TextColor(style.Hex("#ecece8")))
	b.Style(style.Background(style.RGBA(255, 255, 255, 0.08)), style.Hover(style.Background(style.RGBA(255, 255, 255, 0.15))), style.Pressed(style.Background(style.RGBA(255, 255, 255, 0.22))), ui.Animate(&ui.Transition{Animation: motionHover, Colors: true}))
	b.Children(func() { ui.Icon(icon(ic)).Style(style.FontSize(16)) })
	return b
}

func previewEnter(y float32) style.Attr {
	return style.Of(ui.Animate(&ui.Transition{Animation: motionPanel, Opacity: true, Pose: true}), style.Enter(style.Translate(0, y), style.Opacity(0)))
}

func (a *App) previewBody(t *ui.Theme, p *palette, pv *previewState) {
	switch {
	case pv.err != "":
		a.previewMessage(t, p, pv, "triangle-alert", pv.err)
	case pv.kind == kindImage:
		a.imageViewer(t, p, pv)
	case pv.loading:
		a.previewLoading(t, p, pv)
	case pv.doc != nil:
		a.pdfViewer(t, p, pv)
	case pv.kind == kindAudio && pv.player != nil:
		a.audioPlayer(t, p, pv)
	case pv.buf != nil:
		a.textViewer(t, p, pv)
	default:
		a.previewMessage(t, p, pv, pv.kind.look(p).icon, "这种文件不能在应用内预览")
	}
}

// previewLoading shows the bytes arriving.
func (a *App) previewLoading(t *ui.Theme, p *palette, pv *previewState) {
	ui.Column().Style(style.Width(280), style.Gap(12), style.Align(style.Center), style.TextColor(style.Hex("#f4f5f8"))).Style(popIn).Children(func() {
		lk := pv.kind.look(p)
		ic := ui.Icon(icon(lk.icon)).Style(style.FontSize(40), style.TextColor(lk.color))
		pulse := ui.Loop(1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
		ic.Style(ui.LiveOpacity(func() float32 { return 0.6 + 0.4*pulse.Get() }))
		progressTrack("预览加载进度", func() float32 { a.revision.Get(); return pv.progress }, 4, t.Accent, style.RGBA(255, 255, 255, 0.12)).
			Style(style.Width(style.Fill))
		ui.Text(func() string {
			a.revision.Get()
			return "正在载入到内存 · " + humanSize(int64(float64(pv.progress)*float64(pv.file.Size))) + " / " + humanSize(pv.file.Size)
		}).
			Style(captionText, style.SingleLine(true), style.TextColor(style.RGBA(244, 245, 248, 0.6)), style.FontFeatures("tnum"))
	})
}

func (a *App) previewMessage(t *ui.Theme, p *palette, pv *previewState, ic, msg string) {
	ui.Column().Style(style.Width(360), style.Padding(24), style.Gap(12), style.Radius(8), style.Align(style.Center), style.Background(p.Card), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: -12, Color: style.RGBA(0, 0, 0, 0.45)})).Style(popIn).Children(func() {
		ui.Icon(icon(ic)).Style(style.FontSize(28), style.TextColor(p.Faint))
		ui.Text(pv.file.Name).Style(style.FontWeight(500), style.TextAlign(style.Center), style.MaxLines(2)).TruncateMiddle().TooltipTruncated()
		ui.Text(msg).Style(messageText, style.Balance(true), style.TextColor(t.TextMuted), style.TextAlign(style.Center))
		ui.Row().Style(style.Gap(8)).Style(style.MarginTop(6)).Children(func() {
			pill(t, p, "download", "下载到本地", true).OnClick(func() {
				a.downloadPreview(pv)
			})
		})
	})
}

// imageViewer shows a picture, grown from its thumbnail, zoomed with a
// pinch, the wheel and the buttons, panned with two fingers or dragged,
// and dragged down to close.
func (a *App) imageViewer(t *ui.Theme, p *palette, pv *previewState) {
	c := ui.Current()
	src := pv.image
	if src == nil && pv.thumb != nil {
		src = pv.thumb
	}
	box := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center))
	ui.Effect(func() { box.Size().Get(); pv.view = box.Bounds() })
	box.OnPinch(func(ev ui.Pinch) {
		if pv.hasImage() {
			pv.follow = true
			pv.zoomAt(ev.Scale, ev.X, ev.Y)
		}
	})
	box.OnScroll(func(ev ui.ScrollEvent) bool {
		if !pv.hasImage() {
			return false
		}
		if !ev.Precise {
			pv.follow = false
			pv.zoomAt(float32(math.Pow(1.0015, float64(-ev.DY))), ev.X, ev.Y)
			return true
		}
		if pv.zoom <= 1 {
			return false
		}
		pv.follow = ev.Phase != ui.ScrollEnded && ev.Phase != ui.ScrollCanceled
		pv.pan.X -= ev.DX
		pv.pan.Y -= ev.DY
		pv.invalidate()
		return true
	})
	box.Children(func() {
		if src == nil && pv.video == nil {
			a.previewLoading(t, p, pv)
			return
		}
		iw, ih := pv.imageSize()
		if !pv.hasImage() && pv.thumb != nil {
			// Size the thumbnail as the picture will be: the netdisk's are
			// of its proportions.
			iw, ih = ui.ImageSize(pv.thumb)
			iw, ih = iw*8, ih*8
		}
		fit := ui.NewMemo(func() float32 {
			size := c.Size().Get()
			scale := min((size.Width-48)/iw, (size.Height-titleBarMin-8-24-40)/ih)
			if pv.hasImage() {
				return min(scale, 1)
			}
			return scale
		})
		zoom := ui.NewAnimated(pv.zoom, motionPanel)
		ui.Effect(func() {
			pv.changed.Get()
			if pv.follow {
				zoom.Jump(pv.zoom)
			} else {
				zoom.Set(pv.zoom)
			}
		})
		ui.DynamicOn(func() bool { pv.changed.Get(); return pv.zoom > 1 }, func(large bool) {
			var img *ui.ImageElement
			if pv.video != nil {
				img = ui.Video(pv.video)
			} else {
				img = ui.Image(func() ui.ImageSource { return src })
			}
			el := img.Fit(ui.Contain).Style(style.Width(func() float32 { return iw * fit.Get() * zoom.Get() }), style.Height(func() float32 { return ih * fit.Get() * zoom.Get() }), style.Radius(3), style.Shadow(style.BoxShadow{Y: 30, Blur: 80, Spread: -20, Color: style.RGBA(0, 0, 0, 0.6)}), ui.Animate(&ui.Transition{Match: thumbMatch{pv.file.FsID}, Animation: motionPanel})).ContentTransition(ui.ContentTransition{})
			if large {
				pan := ui.NewSignal(pv.pan)
				ui.Watch(pv.changed.Get, func(_, _ int) { pan.Set(pv.pan) })
				ui.Effect(func() { pv.pan = pan.Get() })
				el.Draggable(pan, ui.DraggableOptions{Animation: ui.Animation{Duration: time.Nanosecond}}).Style(style.Cursor(style.CursorGrab))
			} else {
				el.Draggable(pv.drag, ui.DraggableOptions{Axis: style.Vertical, Animation: motionPanel, Snap: func(pt ui.Point) ui.Point {
					if pt.Y > 160 || pt.Y < -160 {
						a.closePreview()
					}
					return ui.Point{}
				}})
			}
			if pv.hasImage() {
				a.imageMenu(el, pv)
			}
			el.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Clicks == 2 && ev.Button == 0 {
					if pv.zoom > 1 {
						pv.zoomStep(0)
					} else {
						pv.zoomStep(2.5)
					}
				}
			})
		})
		if pv.loading && pv.thumb != nil {
			progressTrack("图片加载进度", func() float32 { a.revision.Get(); return pv.progress }, 3, t.Accent, style.RGBA(0, 0, 0, 0)).
				Style(style.Position(style.Absolute), style.Bottom(0), style.Left(0), style.Right(0))
		}
	})
	ui.Show(func() bool { pv.changed.Get(); return len(pv.group) > 1 && pv.zoom == 1 }, func() {
		for _, side := range []int{-1, 1} {
			b := glassButton(map[int]string{-1: "chevron-left", 1: "chevron-right"}[side], map[int]string{-1: "上一张", 1: "下一张"}[side]).
				Style(style.Width(36), style.Height(36), style.Radius(5), style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Margin(style.AutoMargin, 0))
			if side < 0 {
				b.Style(style.Left(8))
			} else {
				b.Style(style.Right(8))
			}
			b.OnClick(func() {
				a.step(side)
			})
		}
	})
}

// imageMenu gives the picture its context menu.
func (a *App) imageMenu(img ui.Element, pv *previewState) {
	contextMenu(img, func(m *ui.Menu) {
		m.Item("复制图片").Shortcut(ui.Cmd, ui.KeyC).OnClick(func() {
			a.copyImage(pv.file, pv.data)
		})
		m.Item("复制路径").OnClick(func() {
			a.copy(pv.file.Path, "已复制路径")
		})
		m.Separator()
		m.Item("放大").Shortcut(ui.Cmd, ui.KeyEqual).OnClick(func() {
			pv.zoomStep(1.5)
		})
		m.Item("缩小").Shortcut(ui.Cmd, ui.KeyMinus).OnClick(func() {
			pv.zoomStep(1 / 1.5)
		})
		if pv.zoom > 1 {
			m.Item("适合窗口").Shortcut(ui.Cmd, ui.Key0).OnClick(func() { pv.zoomStep(0) })
		}
		m.Separator()
		m.Item("下载").OnClick(func() {
			a.downloadPreview(pv)
		})
	})
}

// textViewer shows text and code, read-only with highlighting, and
// Markdown rendered.
func (a *App) textViewer(t *ui.Theme, p *palette, pv *previewState) {
	panel := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MaxWidth(1040), style.Radius(8), style.Background(t.Background), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: -12, Color: style.RGBA(0, 0, 0, 0.45)})).
		Style(previewEnter(8))
	panel.Children(func() {
		ui.Shortcut(ui.Cmd, ui.KeyF, pv.find)
		ui.DynamicOn(func() bool { pv.changed.Get(); return !pv.source && (pv.kind == kindMarkdown || pv.kind == kindText) }, func(reading bool) {
			if reading && pv.kind == kindMarkdown {
				query, match := ui.NewSignal(""), ui.NewSignal(0)
				found := &ui.TextHighlight{Terms: func() []string {
					if !pv.finding.Get() {
						return nil
					}
					return []string{query.Get()}
				}, Current: match.Get}
				pv.findBar = ui.FindBar(pv.finding, query, found.Count, match)
				ui.OnCleanup(func() { pv.findBar = nil })
				a.markdownViewer(t, p, pv, found)
				return
			}
			row := ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch), style.Justify(style.Center))
			if reading {
				row.Style(style.Padding(28, 32))
			}
			row.Children(func() {
				ed := editor.View(&pv.ed)
				ed.Style(style.Grow(1), style.MinWidth(0))
				if reading {
					ed.Style(style.MaxWidth(readingWidth + 18)) // editor inset and scrollbar
				}
				if pv.kind == kindCode && pv.buf.LineCount() >= 50 {
					ui.DynamicOn(func() bool { return panel.Size().Get().Width >= 720 }, func(wide bool) {
						if wide {
							editor.Minimap(&pv.ed).Label("代码缩略图").Style(style.Width(88), style.Height(style.Fill))
						}
					})
				}
			})
		})
	})
}

func (pv *previewState) outlineAvailable(c *ui.Context) bool {
	pv.changed.Get()
	return !pv.source && pv.hasOutline.Get() && c.Size().Get().Width >= 860
}

func (a *App) markdownViewer(t *ui.Theme, p *palette, pv *previewState, found *ui.TextHighlight) {
	c := ui.Current()
	ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
		var md *markdown.ViewElement
		sc := ui.ScrollView().Key("md").Style(style.Grow(1), style.MinWidth(0), style.Padding(28, 40, 40, 40))
		sc.Children(func() {
			md = a.mdView(pv, sc)
			md.Element.Style(style.Width(style.Fill), style.MaxWidth(readingWidth), style.Margin(0, style.AutoMargin), style.Pretty(true)).HighlightText(found)
		})
		// Read the rendered document once so duplicate headings keep the renderer's anchors.
		headings := ui.NewMemoFunc(md.Headings, slices.Equal[[]markdown.Heading])
		ui.Watch(func() bool { return len(headings.Get()) > 1 }, func(available, _ bool) {
			pv.hasOutline.Set(available)
		})
		ui.DynamicOn(func() bool {
			return pv.outlineAvailable(c) && !pv.hideOutline
		}, func(show bool) {
			if !show {
				return
			}
			ui.Column().Style(style.Width(212), style.Padding(20, 10), style.Gap(8), style.Background(p.Control)).Children(func() {
				ui.Text("目录").Style(style.FontWeight(600), style.TextColor(t.TextMuted), style.PaddingStart(10))
				ui.List(headings, func(h markdown.Heading) string { return h.Anchor }, func(h markdown.Heading, _ ui.ListRow) {
					b := ui.ButtonBase().Label("跳转到 "+h.Text).Tooltip(h.Text).Style(style.Height(30), style.Width(style.Fill), style.Justify(style.Start), style.Align(style.Center), style.PaddingStart(10+float32(h.Level-1)*12), style.PaddingEnd(6), style.Radius(6), style.Hover(style.Background(p.Hover)))
					b.Children(func() { ui.Text(h.Text).Style(style.SingleLine(true), labelText) })
					b.OnClick(func() { md.ScrollToAnchor(h.Anchor) })
				}).RowHeight(30).Style(style.Grow(1))
			})
		})
	})
}

func (a *App) mdView(pv *previewState, sc ui.Element) *markdown.ViewElement {
	c := ui.Current()
	opts := new(markdown.Options)
	opts.EnableFrontmatter()
	opts.Theme = markdown.DefaultTheme(ui.Untrack(c.Theme))
	opts.Theme.FontSize = readingSize
	opts.Theme.LineHeight = readingLeading
	for i, size := range []float32{titleSize, 18, 16, 15, 14, 13} {
		opts.Theme.Headings[i].Size = size / readingSize
		opts.Theme.Headings[i].Weight = 600
	}
	// Lend the gutters to wide blocks. In narrow windows, code wraps
	// and tables still scroll horizontally.
	size := sc.Size()
	wide := style.MarginX(func() float32 { return -max(0, (size.Get().Width-80-readingWidth)/2) })
	opts.WrapCode = true
	opts.CodeBlock = func(b *markdown.CodeBlockView) {
		box := markdown.DefaultCodeBlock(b)
		// Estimate columns without shaping the block twice. Averaging
		// bytes and runes counts ASCII once and Chinese characters twice.
		const columns = 76
		for line := range strings.Lines(b.Code()) {
			line = strings.TrimSuffix(line, "\n")
			if len(line) > columns && len(line)+utf8.RuneCountInString(line) > 2*columns {
				box.Style(wide)
				break
			}
		}
	}
	var images func([]parser.Inline)
	if strings.Contains(pv.markdown, "![") && a.sess != nil {
		images = a.markdownImages(pv, opts)
	}
	if images != nil || strings.Contains(pv.markdown, "|") {
		opts.Block = func(d *parser.Document, i int) bool {
			b := d.Block(i)
			if images != nil && b.Kind == parser.Paragraph {
				images(d.Inlines(i))
			}
			if b.Kind != parser.Table || b.Parent != 0 || len(b.Align) < 4 {
				return false
			}
			src := d.Source()[b.Start:b.End]
			// Reference links and footnotes need the original document.
			if strings.Contains(src, "[") {
				return false
			}
			markdown.View(src, &markdown.Options{Theme: opts.Theme, ShareSelection: true, OnLink: opts.OnLink}).Style(wide)
			return true
		}
	}
	var view *markdown.ViewElement
	if pv.anchor != "" {
		opts.Anchor = func() string { return pv.anchor }
	}
	opts.OnLink = func(dest string) bool {
		u := markdownReference(dest)
		if u == nil {
			return false // Keep Markdown's external URL filter.
		}
		target := path.Join(path.Dir(pv.file.Path), u.Path)
		if u.Fragment != "" && (u.Path == "" || target == pv.file.Path) {
			if pv.linkCancel != nil {
				pv.linkCancel()
				pv.linkCancel = nil
			}
			view.ScrollToAnchor(u.Fragment)
			return true
		}
		if u.Path == "" {
			return false
		}
		a.openMarkdownLink(pv, target, u.Fragment)
		return true
	}
	opts.Theme.LinkUnderline = true
	opts.Theme.InlineCodePadding = 0.18
	view = markdown.View(pv.markdown, opts)
	return view
}

// markdownReference permits only netdisk-relative paths and local anchors.
func markdownReference(dest string) *url.URL {
	u, err := url.Parse(dest)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || path.IsAbs(u.Path) || strings.ContainsAny(u.Path, "\\\x00") {
		return nil
	}
	return u
}

// Keep the document open until the current account confirms the file exists.
func (a *App) openMarkdownLink(pv *previewState, target, anchor string) {
	s := a.sess
	if s == nil || a.pv != pv {
		return
	}
	if pv.linkCancel != nil {
		pv.linkCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	pv.linkCancel = cancel
	go func() {
		files, err := s.client.List(ctx, path.Dir(target), baidu.Order{})
		i := slices.IndexFunc(files, func(f baidu.File) bool { return !f.IsDir && f.Path == target })
		a.updateFor(s.client, func() {
			defer cancel()
			if a.pv != pv || ctx.Err() != nil {
				return // Closed or superseded by another click.
			}
			pv.linkCancel = nil
			switch {
			case err != nil && !baidu.IsNotFound(err):
				a.toast(err.Error(), "error")
			case i < 0:
				a.toast("找不到网盘文件："+target, "error")
			default:
				a.openPreviewAt(files[i], anchor)
			}
		})
	}()
}

func (pv *previewState) find() {
	if pv.kind == kindMarkdown && !pv.source {
		pv.finding.Set(true)
		pv.findBar.Focus()
	} else {
		pv.ed.Run(editor.Find)
	}
}

// The pages of a document, as the viewer lays them out.
const (
	pdfTop    = 4
	pdfGap    = 18
	pdfBottom = 40
	pdfSide   = 24 // beside pages wider than the view
	// pdfPixels is the most pixels a page is drawn whole with: zoomed in
	// further, the part of it in view is drawn sharp over it.
	pdfPixels = 8 << 20
	// pdfAround is how far around the view, in views, a part is drawn, so
	// that scrolling a little does not draw it again.
	pdfAround = 0.25
)

// pdfPage is what is drawn of a page of the document.
type pdfPage struct {
	bmp     *ui.Bitmap
	width   int // how many pixels wide bmp draws the page
	drawing bool
	failed  bool

	part            *ui.Bitmap
	partOf          document.Part // where part is on the page
	partWidth       int           // how many pixels wide part draws the whole page
	drawingPart     bool
	failedPartWidth int
}

// pdfLayout is where the pages of a document go, each w wide, centered in
// content contentW wide.
type pdfLayout struct {
	w, contentW, contentH float32
	tops, heights         []float32
}

func layoutPDF(pages []document.Page, base, zoom, viewW float32) pdfLayout {
	l := pdfLayout{w: base * zoom}
	l.contentW = max(viewW, l.w+2*pdfSide)
	y := float32(pdfTop)
	for _, pg := range pages {
		h := l.w * float32(pg.Height/pg.Width)
		l.tops = append(l.tops, y)
		l.heights = append(l.heights, h)
		y += h + pdfGap
	}
	l.contentH = y - pdfGap + pdfBottom
	return l
}

func (l *pdfLayout) left() float32 { return (l.contentW - l.w) / 2 }

// pageAt returns the page at y in the content: the one above, between
// pages.
func (l *pdfLayout) pageAt(y float32) int {
	i := 0
	for i+1 < len(l.tops) && l.tops[i+1] <= y {
		i++
	}
	return i
}

func (pv *previewState) pdfLayout() pdfLayout {
	return layoutPDF(pv.doc.Pages, pv.pdfBase, pv.zoom, pv.view.W)
}

// zoomPDF zooms the pages by f, within 1 to 8 times, 0 fitting them to
// the window again, keeping the point at (x, y) in the view where it is.
func (pv *previewState) zoomPDF(f, x, y float32) {
	was := pv.pdfLayout()
	old := pv.zoom
	pv.zoomBy(f)
	if pv.zoom == old || was.w == 0 {
		return
	}
	now := pv.pdfLayout()
	s := pv.pdfScroll
	// Several pinch or wheel events can arrive before the next layout.
	sx, sy, pending := s.Target()
	if !pending {
		sx, sy = s.X(), s.Y()
	}
	cx, cy := sx+x, sy+y
	i := was.pageAt(cy)
	fx, fy := (cx-was.left())/was.w, (cy-was.tops[i])/was.heights[i]
	s.ScrollTo(clamp(now.left()+fx*now.w-x, 0, max(0, now.contentW-pv.view.W)), clamp(now.tops[i]+fy*now.heights[i]-y, 0, max(0, now.contentH-pv.view.H)))
}

// zoomStep zooms by f, as the buttons, the keys and the menu do: a document
// about the middle of the view.
func (pv *previewState) zoomStep(f float32) {
	pv.follow = false
	if pv.doc != nil {
		pv.zoomPDF(f, pv.view.W/2, pv.view.H/2)
		return
	}
	pv.zoomBy(f)
}

// pdfShown returns the first page in view.
func (pv *previewState) pdfShown() int {
	l := pv.pdfLayout()
	i := l.pageAt(pv.pdfScroll.Y())
	if i+1 < len(l.tops) && l.tops[i]+l.heights[i] <= pv.pdfScroll.Y() {
		i++ // the gap below it is at the top
	}
	return i
}

// pdfViewer shows the pages of a document, drawing those in view, zoomed with a
// pinch, Cmd and the wheel, the buttons and the keys.
func (a *App) pdfViewer(t *ui.Theme, p *palette, pv *previewState) {
	c := ui.Current()
	sc := ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(pv.pdfScroll)
	sc.OnPinch(func(ev ui.Pinch) { pv.zoomPDF(ev.Scale, ev.X, ev.Y) })
	sc.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.Mods&ui.Cmd == 0 || ev.Momentum || ev.Phase == ui.ScrollCanceled {
			return false
		}
		pv.zoomPDF(float32(math.Pow(1.0015, float64(-ev.DY))), ev.X, ev.Y)
		return true
	})
	sc.Children(func() {
		ui.Dynamic(func() {
			pv.changed.Get()
			pv.scale = c.Scale().Get()
			sc.Size().Get()
			pv.view = sc.Bounds()
			if pv.view.W <= 0 || pv.view.H <= 0 {
				return
			}
			pv.pdfBase = min(max(1, pv.view.W-72), 900)
			l := pv.pdfLayout()
			s, vh := pv.pdfScroll, pv.view.H
			ui.Box().Style(style.Width(l.contentW), style.Height(l.contentH)).Children(func() {
				for i := range pv.pages {
					top, h := l.tops[i], l.heights[i]
					switch {
					case top+h < s.Y()-vh/2 || top > s.Y()+vh*1.5:
						// Out of view: kept a while, for scrolling back.
						if top+h < s.Y()-4*vh || top > s.Y()+5*vh {
							pv.pages[i] = pdfPage{drawing: pv.pages[i].drawing, drawingPart: pv.pages[i].drawingPart}
						}
						pv.pages[i].part = nil
						continue
					}
					a.pdfPage(pv, &l, i)
				}
			})
		})
	})
}

// pdfPage shows page i, drawing it as sharp as it shows.
func (a *App) pdfPage(pv *previewState, l *pdfLayout, i int) {
	pp := &pv.pages[i]
	pg := pv.doc.Pages[i]
	top, h := l.tops[i], l.heights[i]
	want := max(1, int(l.w*pv.scale))
	whole := int(math.Sqrt(pdfPixels * pg.Width / pg.Height))
	if fw := min(want, whole); !pp.failed && !pp.drawing && (pp.bmp == nil || pp.width < fw*9/10 || pp.width > fw*2) {
		a.drawPage(pv, i, fw)
	}
	if pp.partWidth != want {
		pp.part = nil
	}
	if want <= whole*21/20 {
		pp.part = nil
	} else if !pp.drawingPart && pp.failedPartWidth != want {
		// The part of the page in view, in fractions of it.
		s := pv.pdfScroll
		x0, x1 := (s.X()-l.left())/l.w, (s.X()+pv.view.W-l.left())/l.w
		y0, y1 := (s.Y()-top)/h, (s.Y()+pv.view.H-top)/h
		in := document.Part{X: float64(max(x0, 0)), Y: float64(max(y0, 0))}
		in.W, in.H = float64(min(x1, 1))-in.X, float64(min(y1, 1))-in.Y
		if in.W > 0 && in.H > 0 && (pp.part == nil || pp.partWidth != want || !covers(pp.partOf, in)) {
			ax, ay := pdfAround*pv.view.W/l.w, pdfAround*pv.view.H/h
			a.drawPart(pv, i, pixelPart(clamp(x0-ax, 0, 1), clamp(y0-ay, 0, 1), clamp(x1+ax, 0, 1), clamp(y1+ay, 0, 1), want, int(float64(want)*pg.Height/pg.Width)), want)
		}
	}
	page := ui.Box().Style(style.Position(style.Absolute), style.Top(top), style.Left(l.left()), style.Width(l.w), style.Height(h), style.Radius(4), style.Background(style.Hex("#ffffff")), style.Align(style.Center), style.Justify(style.Center), style.Shadow(style.BoxShadow{X: 0, Y: 12, Blur: 40, Spread: -12, Color: style.RGBA(0, 0, 0, 0.5)}))
	page.Children(func() {
		if pp.failed && pp.bmp == nil {
			ui.Text("此页无法渲染").Style(style.TextColor(style.Hex("#555555")))
			return
		}
		if pp.bmp == nil {
			ui.Spinner().Label("渲染中")
			return
		}
		ui.Image(pp.bmp).Fit(ui.FillBox).Style(style.Width(style.Fill), style.Height(style.Fill)).Style(previewEnter(0))
		if pp.part != nil {
			r := pp.partOf
			ui.Image(pp.part).Fit(ui.FillBox).Style(style.Position(style.Absolute), style.Left(float32(r.X)*l.w), style.Top(float32(r.Y)*h), style.Width(float32(r.W)*l.w), style.Height(float32(r.H)*h))
		}
	})
}

// pixelPart returns the part of a page from (x0, y0) to (x1, y1), in
// fractions of it, out to the whole pixels of the page drawn w by h, so
// that it lines up with them.
func pixelPart(x0, y0, x1, y1 float32, w, h int) document.Part {
	fw, fh := float64(w), float64(h)
	l, t := math.Floor(float64(x0)*fw), math.Floor(float64(y0)*fh)
	r, b := math.Ceil(float64(x1)*fw), math.Ceil(float64(y1)*fh)
	return document.Part{X: l / fw, Y: t / fh, W: (r - l) / fw, H: (b - t) / fh}
}

// covers reports whether part a holds all of part b.
func covers(a, b document.Part) bool {
	const e = 1e-6
	return a.X <= b.X+e && a.Y <= b.Y+e && a.X+a.W >= b.X+b.W-e && a.Y+a.H >= b.Y+b.H-e
}

// drawPage draws page i width pixels wide on a goroutine.
func (a *App) drawPage(pv *previewState, i, width int) {
	pv.pages[i].drawing = true
	doc := pv.doc
	go func() {
		img, err := doc.Render(i, width)
		var bmp *ui.Bitmap
		if err == nil {
			bmp = ui.NewBitmap(img)
		}
		a.update(func() {
			if a.pv != pv {
				return
			}
			pp := &pv.pages[i]
			pp.drawing = false
			pp.failed = err != nil
			pv.invalidate()
			if bmp != nil {
				pp.bmp, pp.width = bmp, width
			}
		})
	}()
}

// drawPart draws part of page i, at the scale that draws it width pixels
// wide, on a goroutine.
func (a *App) drawPart(pv *previewState, i int, part document.Part, width int) {
	pv.pages[i].drawingPart = true
	doc := pv.doc
	go func() {
		img, err := doc.RenderPart(i, part, width)
		var bmp *ui.Bitmap
		if err == nil {
			bmp = ui.NewBitmap(img)
		}
		a.update(func() {
			if a.pv != pv {
				return
			}
			pp := &pv.pages[i]
			pp.drawingPart = false
			if err != nil {
				pp.failedPartWidth = width
			}
			pv.invalidate()
			if bmp != nil {
				pp.part, pp.partOf, pp.partWidth = bmp, part, width
			}
		})
	}()
}

// audioPlayer plays audio that streams as it plays.
func (a *App) audioPlayer(t *ui.Theme, p *palette, pv *previewState) {
	c := ui.Current()
	pl := pv.player
	playing := ui.NewSignal(pl.Playing())
	pos := ui.NewSignal(pl.Position())
	dur := pl.Duration()
	seek := ui.NewSignal(0.0)
	toggle := func() {
		if pl.Playing() {
			pl.Pause()
		} else {
			pl.Play()
		}
		playing.Set(pl.Playing())
	}
	ui.Shortcut(0, ui.KeySpace, toggle)
	// Playback continues in the tray, only its position display sleeps.
	a.whileVisible(func() {
		var tick, cancel func()
		tick = func() {
			if a.pv != pv {
				return
			}
			pos.Set(pl.Position())
			playing.Set(pl.Playing())
			if dur > 0 {
				seek.Set(float64(pos.Peek()) / float64(dur))
			}
			cancel = c.After(250*time.Millisecond, tick)
		}
		tick()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
	ui.Column().Style(style.Width(400), style.Padding(24), style.Gap(16), style.Radius(8), style.Align(style.Center), style.Background(p.Card), style.BorderWidth(1), style.BorderColor(p.Hairline), style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: -12, Color: style.RGBA(0, 0, 0, 0.45)})).Style(popIn).Children(func() {
		ui.Icon(icon("music")).Style(style.FontSize(28), style.TextColor(p.Faint)).Style(style.MarginTop(8))
		ui.Text(strings.TrimSuffix(pv.file.Name, path.Ext(pv.file.Name))).Style(dialogHeading, style.TextAlign(style.Center), style.MaxLines(2)).TruncateMiddle().TooltipTruncated()
		slider := ui.Slider(seek, 0, 1).Style(style.Width(style.Fill)).Label("进度").OnChange(func() {
			if dur > 0 {
				pl.Seek(time.Duration(seek.Peek() * float64(dur)))
			}
		})
		pointerTip(slider, func(f float32) string { return clock(time.Duration(float64(f) * float64(dur))) })
		ui.Row().Style(style.Width(style.Fill)).Children(func() {
			ui.Text(func() string { return clock(pos.Get()) }).Style(style.FontFeatures("tnum")).Style(detailText, style.TextColor(t.TextMuted))
			ui.Spacer()
			figure(clock(dur)).Style(detailText, style.TextColor(t.TextMuted))
		})
		btn := ui.ButtonBase().Label(func() string {
			if playing.Get() {
				return "暂停"
			}
			return "播放"
		}).Style(style.Width(44), style.Height(44), style.Radius(22), style.Align(style.Center), style.Justify(style.Center), style.TextColor(t.AccentText), style.Background(t.Accent), style.Pressed(style.Background(t.AccentPressed))).OnClick(toggle)
		btn.Children(func() {
			ui.DynamicOn(playing.Get, func(playing bool) {
				ui.Icon(icon(map[bool]string{true: "pause", false: "play"}[playing])).Style(style.FontSize(18)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
}

func pointerTip(el ui.Element, label func(float32) string) {
	x := ui.NewSignal(float32(0))
	el.OnPointerMove(func(px, py float32) { x.Set(px) }).Tooltip(func() string { return label(clamp(x.Get()/max(1, el.Size().Get().Width), 0, 1)) }).TooltipFollowsPointer(style.Horizontal)
}

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return itoa(s/60) + ":" + pad2(s%60)
}

// groupIndex returns where the picture shown is among its folder's.
func (pv *previewState) groupIndex() int {
	for i, g := range pv.group {
		if g.FsID == pv.file.FsID {
			return i
		}
	}
	return 0
}
