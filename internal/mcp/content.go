package mcp

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/document"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

const chunk = 64 << 10

type textRead struct {
	Path   string `json:"path"`
	Offset int64  `json:"offset,omitempty" jsonschema:"从 0 开始的字节偏移"`
	Length int64  `json:"length,omitempty" jsonschema:"字节数，最多 65536"`
}
type textWrite struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Mode string `json:"mode,omitempty" jsonschema:"create（默认）、overwrite 或 append"`
}

func (s *Service) readText(ctx context.Context, a textRead) (any, error) {
	f, err := s.stat(ctx, a.Path)
	if err != nil {
		return nil, err
	}
	if f.IsDir || a.Offset < 0 || a.Length < 0 || a.Offset > f.Size {
		return nil, problem("请输入文件路径和有效的字节范围")
	}
	n := min(cmp.Or(a.Length, chunk), chunk, f.Size-a.Offset)
	buf := make([]byte, n)
	if n > 0 {
		if err := remote.FileLink(s.Drive, baidu.Expired, f.Path, f.Size).Read(ctx, a.Offset, buf, 3, 0); err != nil {
			return nil, err
		}
	}
	if a.Offset+n < f.Size {
		i := len(buf) - 1
		for i >= 0 && !utf8.RuneStart(buf[i]) {
			i--
		}
		if i >= 0 && !utf8.FullRune(buf[i:]) {
			buf = buf[:i]
		}
	}
	if len(buf) == 0 && n != 0 {
		return nil, problem("长度不足以读取一个字符，请增大 length")
	}
	if !utf8.Valid(buf) || bytes.IndexByte(buf, 0) >= 0 {
		return nil, problem("内容不是 UTF-8 文本，或 offset 不在字符边界")
	}
	next := a.Offset + int64(len(buf))
	return object{"text": string(buf), "next_offset": next, "size": f.Size, "truncated": next < f.Size}, nil
}

func (s *Service) writeText(ctx context.Context, a textWrite) (any, error) {
	if !validFile(a.Path) {
		return nil, badPath
	}
	if len(a.Text) > 4<<20 || strings.ContainsRune(a.Text, 0) {
		return nil, problem("请输入不超过 4 MiB 的文本")
	}
	f, err := s.stat(ctx, a.Path)
	if err != nil && err != missing {
		return nil, err
	}
	if f.IsDir {
		return nil, problem("目标是文件夹")
	}
	var orig []byte
	switch a.Mode {
	case "", "create":
		if err == nil {
			return nil, problem("文件已存在，请明确使用 overwrite 或 append")
		}
	case "overwrite":
	case "append":
		if err == nil {
			orig, err = remote.ReadAll(ctx, s.Drive, baidu.Expired, a.Path, f.Size, 16<<20, nil)
			if err != nil {
				return nil, err
			}
			if !utf8.Valid(orig) || bytes.IndexByte(orig, 0) >= 0 {
				return nil, problem("仅能追加到 UTF-8 文本")
			}
		}
	default:
		return nil, problem("请选择 create、overwrite 或 append")
	}
	replace := err == nil && s.Provider == "夸克网盘"
	tmp, err := os.CreateTemp(s.Dir, "netdiskgo-text-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(orig, a.Text...))
	closeErr := tmp.Close()
	if err != nil || closeErr != nil {
		return nil, problem("暂存文本失败")
	}
	target := a.Path
	if replace {
		// Quark can keep both files on a name collision. Upload first so a
		// failed transfer cannot remove the existing version.
		target = path.Join(path.Dir(a.Path), "NetdiskGo-"+rand.Text()+".tmp")
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	err = s.Drive.Upload(ctx, tmp.Name(), target, 2, nil, nil, nil)
	if errors.Is(err, baidu.ErrExists) {
		err = nil
	}
	if err == nil && replace {
		current, check := s.stat(ctx, a.Path)
		if check != nil || current.FsID != f.FsID || current.Mtime != f.Mtime || current.Size != f.Size || current.MD5 != f.MD5 {
			return nil, problem("原文件已变化或无法核实，新内容保留在 " + target)
		}
		if err := s.Drive.Delete(ctx, []string{a.Path}); err != nil {
			return nil, problem("无法确认旧文件是否已移至回收站，新内容保留在 " + target)
		}
		if err := s.Drive.Rename(ctx, target, path.Base(a.Path)); err != nil {
			return nil, problem("原文件已移至回收站，请检查目标路径和临时文件 " + target)
		}
	}
	return object{"path": a.Path, "size": len(orig) + len(a.Text)}, err
}

func picture(img image.Image, caption string) (any, error) {
	b := img.Bounds()
	if max(b.Dx(), b.Dy()) > 1800 {
		scale := 1800 / float64(max(b.Dx(), b.Dy()))
		dst := image.NewRGBA(image.Rect(0, 0, max(1, int(scale*float64(b.Dx()))), max(1, int(scale*float64(b.Dy())))))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
		img = dst
	}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, img, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: caption}, &sdk.ImageContent{Data: data.Bytes(), MIMEType: "image/jpeg"}}}, nil
}

func (s *Service) load(ctx context.Context, p string, limit int64) ([]byte, error) {
	f, err := s.stat(ctx, p)
	if err != nil {
		return nil, err
	}
	if f.IsDir || f.Size <= 0 {
		return nil, problem("需要非空文件")
	}
	return remote.ReadAll(ctx, s.Drive, baidu.Expired, p, f.Size, limit, nil)
}

type docArg struct {
	Path   string `json:"path"`
	Page   int    `json:"page,omitempty" jsonschema:"PDF 页、幻灯片、工作表或 Word 正文，从 1 开始"`
	Image  bool   `json:"image,omitempty" jsonschema:"按实际排版返回该页图片"`
	Offset int    `json:"offset,omitempty" jsonschema:"页内文本字节偏移"`
}

func (s *Service) readDocument(ctx context.Context, a docArg) (any, error) {
	a.Page = cmp.Or(a.Page, 1)
	if a.Page < 1 || a.Page > 10000 || a.Offset < 0 {
		return nil, problem("无效的页码或偏移")
	}
	limit := int64(32 << 20)
	if strings.EqualFold(path.Ext(a.Path), ".pdf") {
		limit = 128 << 20
	}
	data, err := s.load(ctx, a.Path, limit)
	if err != nil {
		return nil, err
	}
	if !a.Image {
		text, count := documentText(ctx, a.Path, data, a.Page)
		if text != "" {
			if a.Offset > len(text) || a.Offset < len(text) && !utf8.RuneStart(text[a.Offset]) {
				return nil, problem("无效的文本偏移")
			}
			end := min(len(text), a.Offset+chunk)
			for end < len(text) && !utf8.RuneStart(text[end]) {
				end--
			}
			return object{"page": a.Page, "pages": count, "text": text[a.Offset:end], "truncated": end < len(text), "next_offset": end}, nil
		}
	}
	d, err := document.Open(ctx, a.Path, data)
	if err != nil {
		return nil, problem("无法打开文档，请检查格式、加密状态及大小")
	}
	defer d.Close()
	if a.Page > len(d.Pages) {
		return nil, problem("页码超出范围")
	}
	pg := d.Pages[a.Page-1]
	img, err := d.Render(a.Page-1, int(1800*pg.Width/max(pg.Height, pg.Width)))
	if err != nil {
		return nil, err
	}
	return picture(img, fmt.Sprintf("第 %d 页，共 %d 页", a.Page, len(d.Pages)))
}

func (s *Service) content(srv *sdk.Server) {
	tool(s, srv, "read_text", "读取文本", "读取 UTF-8 片段。truncated 为真时用 next_offset 继续读取", read, s.readText)
	tool(s, srv, "write_text", "写入文本", "新建、覆盖或追加 UTF-8 文本，每次最多 4 MiB，追加时原文件最多 16 MiB", change, s.writeText)
	tool(s, srv, "read_document", "读取文档", "提取 PDF、DOCX、PPTX、XLSX 文本。扫描件、旧版 Office 或 image=true 返回页面图片", read, s.readDocument)
	tool(s, srv, "read_image", "查看图片", "读取图片并缩放到最长边 1800 像素", read, func(ctx context.Context, a fileArg) (any, error) {
		data, err := s.load(ctx, a.Path, 32<<20)
		if err != nil {
			return nil, err
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > (32<<20)/cfg.Height {
			return nil, problem("不支持的图片或像素数过多")
		}
		im, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		return picture(im, a.Path)
	})
}
