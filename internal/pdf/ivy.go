//go:build office

package pdf

import (
	"bytes"
	"context"
	"errors"
	"image"
	"math"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/xo/ivy"
	"github.com/xo/ivy/docx"
	"github.com/xo/ivy/msdoc"
	"github.com/xo/ivy/msppt"
	"github.com/xo/ivy/msxls"
	ivypdf "github.com/xo/ivy/pdf"
	"github.com/xo/ivy/pptx"
	"github.com/xo/ivy/xlsx"
	"github.com/xo/okage"
)

var officeFormats = map[string]ivy.Format{
	".docx": docx.Format, ".xlsx": xlsx.Format, ".pptx": pptx.Format,
	".doc": msdoc.Format, ".xls": msxls.Format, ".ppt": msppt.Format,
}

func SupportsOffice(name string) bool {
	_, ok := officeFormats[strings.ToLower(path.Ext(name))]
	return ok
}

// No WASM module to initialize.
func Warm() {}

type Doc struct {
	mu    sync.Mutex
	ctx   context.Context
	doc   ivy.Document
	pager ivy.Pager
	Pages []Page
}

func previewError(err error) error {
	switch {
	case errors.Is(err, ivy.ErrPassword):
		return errors.New("文档已加密，请下载后打开")
	case errors.Is(err, ivy.ErrLimit), errors.Is(err, context.DeadlineExceeded):
		return errors.New("文档过大或排版过于复杂，请下载后查看")
	case errors.Is(err, context.Canceled):
		return context.Canceled
	default:
		return errors.New("文档损坏或格式暂不支持，请下载后查看")
	}
}

// OpenFile reads only from data. The preview's context cancels pending page
// renders on close. Layout and each individual render have separate budgets.
func OpenFile(ctx context.Context, name string, data []byte) (*Doc, error) {
	ext := strings.ToLower(path.Ext(name))
	format, ok := officeFormats[ext]
	if ext == ".pdf" {
		format = ivypdf.Format
	} else if !ok {
		return nil, previewError(ivy.ErrUnsupported)
	}
	layout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg := ivy.Config{Name: path.Base(name), Language: "zh", SystemFonts: true,
		Limits: ivy.Limits{MaxMemory: 128 << 20, MaxPixels: 64 << 20, MaxObjects: 500000, MaxDepth: 64}}
	doc, err := format.Open(layout, bytes.NewReader(data), cfg)
	if err != nil {
		return nil, previewError(err)
	}
	d := &Doc{ctx: ctx, doc: doc}
	d.pager, ok = doc.(ivy.Pager)
	if !ok {
		d.Close()
		return nil, previewError(ivy.ErrUnsupported)
	}
	n, err := d.pager.PageCount(layout)
	if err != nil {
		d.Close()
		return nil, previewError(err)
	}
	if n < 1 || n > 10000 {
		d.Close()
		return nil, previewError(ivy.ErrLimit)
	}
	d.Pages = make([]Page, n)
	for i := range d.Pages {
		p, err := d.pager.Page(layout, i)
		if err != nil {
			d.Close()
			return nil, previewError(err)
		}
		w, h := p.Size()
		if !(w > 0 && h > 0 && w <= 1e6 && h <= 1e6 && w/h < 100 && h/w < 100) {
			d.Close()
			return nil, previewError(ivy.ErrLimit)
		}
		d.Pages[i] = Page{float64(w), float64(h)}
	}
	return d, nil
}

// Render directly into a viewport-sized pixmap, even when zoomed far in.
func (d *Doc) RenderPart(i int, part Part, width int) (*image.RGBA, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.doc == nil || i < 0 || i >= len(d.Pages) || width <= 0 {
		return nil, ivy.ErrPageRange
	}
	ctx, cancel := context.WithTimeout(d.ctx, 20*time.Second)
	defer cancel()
	p, err := d.pager.Page(ctx, i)
	if err != nil {
		return nil, err
	}
	pg := d.Pages[i]
	scale := float64(width) / pg.Width
	height := scale * pg.Height
	w, h := math.Round(float64(width)*part.W), math.Round(height*part.H)
	if !(w >= 1 && h >= 1 && w*h <= 32<<20) {
		return nil, ivy.ErrLimit
	}
	dst, ok := okage.NewPixmap(uint32(w), uint32(h))
	if !ok {
		return nil, ivy.ErrLimit
	}
	dst.Fill(okage.ColorFromRGBA8(255, 255, 255, 255))
	s := float32(scale)
	matrix := okage.TransformFromRow(s, 0, 0, s, -float32(part.X*float64(width)), -float32(part.Y*height))
	var partial *ivy.PartialError
	if err := p.Render(ctx, dst, matrix); err != nil && !errors.As(err, &partial) {
		return nil, err
	}
	return dst.AsRGBA(), nil
}

func (d *Doc) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.doc != nil {
		d.doc.Close()
		d.doc = nil
		d.pager = nil
	}
}
