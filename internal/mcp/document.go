package mcp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Fall back to the same renderer as the desktop for pages without a text
// layer, unsupported encodings and older Office formats.
func documentText(ctx context.Context, name string, data []byte, page int) (string, int) {
	defer func() { recover() }()
	ext := strings.ToLower(path.Ext(name))
	if ext == ".pdf" {
		r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil || page > r.NumPage() {
			return "", 0
		}
		text, err := r.Page(page).GetPlainText(nil)
		if err != nil {
			return "", 0
		}
		return strings.TrimSpace(text), r.NumPage()
	}
	prefix := map[string]string{".docx": "word/document", ".pptx": "ppt/slides/slide", ".xlsx": "xl/worksheets/sheet"}[ext]
	if prefix == "" {
		return "", 0
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", 0
	}
	var shared []string
	parts := map[int]*zip.File{}
	var indexes []int
	for _, f := range z.File {
		if f.Name == "xl/sharedStrings.xml" && ext == ".xlsx" {
			shared, err = officeStrings(ctx, f, nil, true)
			if err != nil {
				return "", 0
			}
		}
		if strings.HasPrefix(f.Name, prefix) && strings.HasSuffix(f.Name, ".xml") {
			i, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(f.Name, prefix), ".xml"))
			if f.Name == "word/document.xml" {
				i = 1
			}
			if i > 0 {
				indexes = append(indexes, i)
				parts[i] = f
			}
		}
	}
	if page > len(indexes) {
		return "", 0
	}
	slices.Sort(indexes)
	lines, err := officeStrings(ctx, parts[indexes[page-1]], shared, false)
	if err != nil {
		return "", 0
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), len(indexes)
}

// Decode only the selected XML part. Do not resolve external relationships.
func officeStrings(ctx context.Context, f *zip.File, shared []string, table bool) ([]string, error) {
	const maxXML = 32 << 20
	if f.UncompressedSize64 > maxXML {
		return nil, problem("文档过大")
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	d := xml.NewDecoder(io.LimitReader(r, maxXML+1))
	var rows []string
	var line strings.Builder
	ref := false
	size := 0
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch v := token.(type) {
		case xml.StartElement:
			switch v.Name.Local {
			case "c":
				ref = false
				for _, a := range v.Attr {
					if a.Name.Local == "t" && a.Value == "s" {
						ref = true
					}
				}
			case "t", "v":
				var value string
				if err := d.DecodeElement(&value, &v); err != nil {
					return nil, err
				}
				if ref && v.Name.Local == "v" {
					i, err := strconv.Atoi(value)
					if err != nil || i < 0 || i >= len(shared) {
						return nil, problem("工作表索引无效")
					}
					value = shared[i]
				}
				line.WriteString(value)
			case "br":
				line.WriteByte('\n')
			case "tab":
				line.WriteByte('\t')
			}
		case xml.EndElement:
			switch v.Name.Local {
			case "c":
				line.WriteByte('\t')
			case "p", "row", "si":
				if table != (v.Name.Local == "si") {
					continue
				}
				rows = append(rows, line.String())
				size += line.Len()
				line.Reset()
			}
		}
		if size+line.Len() > maxXML || len(rows) > 500000 {
			return nil, problem("文档过大")
		}
	}
	return rows, nil
}
