package app

import (
	"context"
	"path"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/remote"
)

// picker chooses a folder of the netdisk, as the destination of a move or
// a copy.
type picker struct {
	dir     string
	folders map[string][]baidu.File
	loading map[string]bool
	problem map[string]string
}

func foldersOnly(files []baidu.File) []baidu.File {
	var folders []baidu.File
	for i := range files {
		if files[i].IsDir {
			folders = append(folders, files[i])
		}
	}
	return folders
}

// pickerFolders returns the folders in dir, loading them the first time.
func (a *App) pickerFolders(pk *picker, dir string) ([]baidu.File, bool) {
	if pk.folders == nil {
		pk.folders, pk.loading = map[string][]baidu.File{}, map[string]bool{}
		pk.problem = map[string]string{}
	}
	if fs, ok := pk.folders[dir]; ok {
		return fs, true
	}
	if l := a.listings[dir]; l != nil && l.loaded {
		fs := foldersOnly(l.files)
		pk.folders[dir] = fs
		return fs, true
	}
	if !pk.loading[dir] && pk.problem[dir] == "" && a.sess != nil {
		pk.loading[dir] = true
		folders, loading, problem := pk.folders, pk.loading, pk.problem
		c := a.sess.client
		go func() {
			files, err := c.List(context.Background(), dir, baidu.Order{By: "name"})
			a.updateFor(c, func() {
				loading[dir] = false
				if err != nil {
					problem[dir] = err.Error()
					return
				}
				fs := foldersOnly(files)
				sortFiles(fs, baidu.Order{By: "name"})
				folders[dir] = fs
			})
		}()
	}
	return nil, false
}

func (a *App) pickerDialog(t *ui.Theme, p *palette) {
	d := &a.dlg
	pk := &d.picker
	action := remote.Relocation(d.kind == dlgCopy)
	dialogTitle(t, countLabel(action.Label(), d.files)+"到…", "")
	moving := map[string]bool{}
	for _, f := range d.files {
		moving[f.Path] = true
	}
	a.folderChooser(t, p, pk, 260, moving)
	// A folder cannot go into itself, nor stay where it is when moved.
	a.dialogButtons(t, p, action.Label()+"到这里", func() bool {
		a.revision.Get()
		for _, f := range d.files {
			if !action.Allows(f.Path, pk.dir) {
				return true
			}
		}
		return false
	}, func() {
		a.moveOrCopy(action, d.files, d.dir, pk.dir)
	})
}

// moveOrCopy moves or copies files from one folder into another, asking
// first what to do with names it has already.
func (a *App) moveOrCopy(action remote.Relocation, files []baidu.File, from, to string) {
	if a.readOnly() {
		return
	}
	verb := action.Label()
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	a.dlg.busy, a.dlg.err = true, ""
	a.refresh()
	a.place(verb, to, names, paths(files), func(pl placement) {
		var srcs, dests []string
		for i, f := range files {
			if pl.names[i] != "" {
				srcs, dests = append(srcs, f.Path), append(dests, pl.names[i])
			}
		}
		if l := a.listings[from]; l != nil {
			l.sel.Clear()
		}
		if len(srcs) == 0 {
			a.dlg.busy, a.dlg.open = false, false
			return
		}
		replaced := paths(pl.replaced)
		op := func(ctx context.Context, c diskClient) error {
			if err := c.Delete(ctx, replaced); err != nil {
				return err
			}
			return c.Relocate(ctx, action, srcs, dests, to)
		}
		if len(replaced) > 0 {
			a.recycleDirty = true
		}
		a.run(op, []string{from, to}, "已"+verb+"到「"+dirLabel(to)+"」", nil)
	})
}

// The picker already has a button for the immediate parent. Keep the root
// and as many shallow destinations as fit, even on very deep paths.
func fitPickerCrumbs(widths []float32, room float32) crumbFold {
	if len(widths) <= 2 || crumbsWidth(widths) <= room {
		return crumbFold{}
	}
	last := len(widths) - 1
	remaining := room - widths[0] - crumbMenuWidth() - 2*crumbChevron - widths[last]
	first := 1
	for first < last-1 && widths[first]+crumbChevron <= remaining {
		remaining -= widths[first] + crumbChevron
		first++
	}
	return crumbFold{first, last}
}

// folderChooser lets the user go through the netdisk's folders to choose
// one, pk.dir; skip names folders that cannot be chosen.
func (a *App) folderChooser(t *ui.Theme, p *palette, pk *picker, height float32, skip map[string]bool) {
	current := func() string { a.revision.Get(); return pk.dir }
	open := func(dir string) {
		pk.dir = dir
		a.refresh()
	}
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		iconButton(t, p, "arrow-left", "上一级").Disabled(func() bool { return current() == "/" }).
			OnClick(func() { open(path.Dir(pk.dir)) })
		crumbRow(current, func(dir string, size ui.Reader[ui.Size]) {
			labels := crumbLabels(dir)
			widths := crumbWidths(labels)
			pathCrumbs(t, p, labels, func() crumbFold {
				return fitPickerCrumbs(widths, size.Get().Width)
			}, open)
		})
	})
	type location struct {
		dir     string
		ready   bool
		problem string
	}
	ui.DynamicOn(func() location {
		a.revision.Get()
		_, ready := pk.folders[pk.dir]
		return location{pk.dir, ready, pk.problem[pk.dir]}
	}, func(_ location) {
		box := ui.Column().Style(s.Height(height), s.Radius(10), s.BorderWidth(1), s.BorderColor(p.Hairline), s.Overflow(s.Clip))
		box.Children(func() {
			folders, ok := a.pickerFolders(pk, pk.dir)
			switch {
			case pk.problem[pk.dir] != "":
				dir := pk.dir
				shareProblem(t, p, pk.problem[dir], func() { delete(pk.problem, dir); a.refresh() })
			case !ok:
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Spinner().Label("加载中") })
			case len(folders) == 0:
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("没有子文件夹").Style(s.TextColor(t.TextMuted))
				})
			default:
				const folderHeight = 40
				ui.List(folders, func(f baidu.File) int64 { return f.FsID }, func(f baidu.File, _ ui.ListRow) {
					off := skip[f.Path]
					row := ui.ButtonBase().Key(f.Path).Label("打开 "+f.Name).Style(s.Height(folderHeight), s.Padding(0, 12, 0, 12), s.Gap(10), s.Justify(s.Start), s.Align(s.Center)).Disabled(off)
					if off {
						row.Style(ui.LiveOpacity(0.4))
					} else {
						row.Style(s.Hover(s.Background(p.Hover)))
					}
					row.Children(func() {
						ui.Icon(icon("folder")).Style(s.FontSize(17), s.TextColor(p.Folder))
						wholeOnHover(ui.Text(f.Name).TruncateMiddle().Style(s.Grow(1), s.SingleLine(true)), f.Name)
						ui.Icon(icon("chevron-right")).Style(s.FontSize(14), s.TextColor(t.TextMuted))
					})
					row.OnClick(func() { open(f.Path) })
				}).RowHeight(folderHeight).Style(s.Grow(1), s.Padding(4))
			}
		})
	})
}
