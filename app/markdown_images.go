package app

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// markdownImages supplies MyGo's image paragraphs from the browser's
// thumbnail queue. Only the netdisk may supply a URL to the signed fetcher.
// Bound automatic requests even for documents with thousands of references.
func (a *App) markdownImages(pv *previewState, opts *markdown.Options) func([]parser.Inline) {
	base := path.Dir(pv.file.Path)
	dirs := make(map[string]*listing)
	seen := make(map[string]bool)
	return func(in []parser.Inline) {
		// MyGo leaves images mixed with prose as their alt text.
		for i := 0; i < len(in); i = in[i].Next {
			switch in[i].Kind {
			case parser.Image, parser.SoftBreak, parser.LineBreak:
			case parser.Text:
				if strings.TrimSpace(in[i].Text) != "" {
					return
				}
			default:
				return
			}
		}
		for i := 0; i < len(in) && len(seen) < 32; i = in[i].Next {
			dest := in[i].Dest
			if in[i].Kind != parser.Image || seen[dest] {
				continue
			}
			u := markdownReference(dest)
			if u == nil || u.Path == "" {
				continue
			}
			// Only auto-load from this folder or its children.
			rel := path.Clean(u.Path)
			if rel == ".." || strings.HasPrefix(rel, "../") {
				continue
			}
			target := path.Join(base, rel)
			dir := path.Dir(target)
			l := dirs[dir]
			if l == nil {
				if len(dirs) >= 8 {
					continue
				}
				l = a.listingFor(dir)
				dirs[dir] = l
			}
			seen[dest] = true
			ui.Dynamic(func() {
				if !l.loaded {
					if l.loading {
						a.revision.Get()
					}
					return
				}
				for _, f := range l.files {
					if f.Path != target || f.FsID <= 0 || kindOf(&f) != kindImage || f.Thumb == "" {
						continue
					}
					// The thumbnail can arrive after the paragraph has mounted.
					ui.Dynamic(func() {
						if bmp := a.visibleThumb(&f, 240); bmp != nil {
							opts.SetImage(dest, bmp)
						}
					})
					return
				}
			})
		}
	}
}
