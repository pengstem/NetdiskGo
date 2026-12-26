//go:build !office

package pdf

import (
	"context"
	"errors"
	"image"
	"image/draw"
	"sync"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
)

var (
	poolOnce sync.Once
	pool     pdfium.Pool
	poolErr  error
)

// Warm compiles PDFium ahead of the first document, which otherwise waits
// for it.
func Warm() { go instancePool() }

func instancePool() (pdfium.Pool, error) {
	poolOnce.Do(func() {
		pool, poolErr = webassembly.Init(webassembly.Config{MinIdle: 0, MaxIdle: 1, MaxTotal: 2})
	})
	return pool, poolErr
}

// Doc is an open PDF. Its methods are safe from any goroutine; they take
// turns with PDFium.
type Doc struct {
	mu    sync.Mutex
	inst  pdfium.Pdfium
	doc   references.FPDF_DOCUMENT
	data  []byte
	Pages []Page
}

func SupportsOffice(string) bool { return false }

// OpenFile reads a PDF from memory. The bytes must not change while it is
// open.
func OpenFile(ctx context.Context, _ string, data []byte) (*Doc, error) {
	p, err := instancePool()
	if err != nil {
		return nil, err
	}
	inst, err := p.GetInstanceWithContext(ctx)
	if err != nil {
		return nil, err
	}
	d := &Doc{inst: inst, data: data}
	od, err := inst.OpenDocument(&requests.OpenDocument{File: &d.data})
	if err != nil {
		inst.Close()
		return nil, errors.New("无法打开 PDF：" + err.Error())
	}
	d.doc = od.Document
	pc, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: d.doc})
	if err != nil {
		d.Close()
		return nil, err
	}
	for i := range pc.PageCount {
		sz, err := inst.GetPageSize(&requests.GetPageSize{Page: d.page(i)})
		if err != nil {
			d.Close()
			return nil, err
		}
		d.Pages = append(d.Pages, Page{sz.Width, sz.Height})
	}
	return d, nil
}

func (d *Doc) page(i int) requests.Page {
	return requests.Page{ByIndex: &requests.PageByIndex{Document: d.doc, Index: i}}
}

// RenderPart draws part of page i (from 0) at the scale that draws the
// whole page width pixels wide, so that a page zoomed in further than it
// could be drawn whole is drawn sharp where it shows.
func (d *Doc) RenderPart(i int, part Part, width int) (*image.RGBA, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.inst == nil {
		return nil, errors.New("pdf: closed")
	}
	if i < 0 || i >= len(d.Pages) {
		return nil, errors.New("pdf: no such page")
	}
	pg := d.Pages[i]
	req := &requests.RenderPageInPixels{
		Page:   d.page(i),
		Width:  max(1, int(float64(width)*part.W)),
		Height: max(1, int(float64(width)*pg.Height/pg.Width*part.H)),
	}
	if part != Whole {
		req.Crop = &requests.RenderPageCrop{X: part.X * pg.Width, Y: part.Y * pg.Height, Width: part.W * pg.Width, Height: part.H * pg.Height}
	}
	r, err := d.inst.RenderPageInPixels(req)
	if err != nil {
		return nil, err
	}
	defer r.Cleanup()
	// The picture lives in PDFium's memory until Cleanup: copy it out.
	src := r.Result.Image
	out := image.NewRGBA(src.Bounds())
	draw.Draw(out, out.Bounds(), src, src.Bounds().Min, draw.Src)
	return out, nil
}

// Close frees the document.
func (d *Doc) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.inst == nil {
		return
	}
	d.inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: d.doc})
	d.inst.Close()
	d.inst = nil
}
