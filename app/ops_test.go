package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/pengstem/NetdiskGo/internal/baidu"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
)

// settle builds frames until the netdisk has answered and animations end.
func settle(tt *ui.Tester) {
	settleFor(tt, 1200*time.Millisecond)
}

// TestNewFolderInPlace: the status bar button names a new folder in
// place, Cmd-Shift-N or its button starting it; Escape gives up, Enter
// makes it, and the folder made is chosen.
func TestNewFolderInPlace(t *testing.T) {
	a, tt, srv := signedIn(t)
	editing := func() bool { on, _ := tt.TextInputActive(); return on }
	tt.Advance(time.Second)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyN)
	tt.Advance(300 * time.Millisecond)
	if a.creating == nil || !editing() || a.dlg.open {
		t.Fatalf("Cmd-Shift-N did not name a folder in place: dialog %v", a.dlg.open)
	}
	if l := a.listings["/"]; l.files[0].FsID != draftID {
		t.Fatal("the folder is not named at the top")
	}
	save(t, tt, "new-folder-naming")
	// A click elsewhere gives up a folder not named.
	tt.ClickAt(ui.Point{X: 700, Y: 600})
	settle(tt)
	if a.creating != nil || srv.Exists("/新建文件夹") || a.listings["/"].index(draftID) >= 0 {
		t.Fatal("a click away made the folder")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyN)
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if a.creating != nil {
		t.Fatal("Escape did not give up")
	}
	mustClick(t, tt, "新建文件夹")
	tt.Advance(300 * time.Millisecond)
	if !editing() {
		t.Fatal("the status bar button did not name a folder")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("相册")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	l := a.listings["/"]
	if !srv.Exists("/相册") || a.creating != nil || l.sel.Len() != 1 || l.files[l.selected].Name != "相册" {
		t.Fatalf("folder not made and chosen; texts %q", tt.Texts())
	}
	save(t, tt, "new-folder")
	// A name taken is refused, and stays to be named again.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyN)
	tt.Advance(300 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("相册")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(300 * time.Millisecond)
	if a.creating == nil || !editing() {
		t.Fatal("a name taken ended naming the folder")
	}
}

func TestNewFolderInGridAndEmpty(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.gridView = true
	a.refresh()
	tt.Advance(time.Second)
	mustClick(t, tt, "新建文件夹")
	tt.Advance(300 * time.Millisecond)
	if on, _ := tt.TextInputActive(); !on || a.creating == nil {
		t.Fatal("the grid's status bar did not name a folder")
	}
	save(t, tt, "maker-grid")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if !srv.Exists("/新建文件夹") || a.creating != nil {
		t.Fatal("the folder was not made")
	}
	a.gridView = false
	a.refresh()
	a.router.Push(filesRoute("/新建文件夹"))
	settle(tt)
	if !tt.HasText("这里还空着") || !tt.HasText("新建文件夹") || tt.HasText("上传文件") {
		t.Fatalf("texts %q", tt.Texts())
	}
	save(t, tt, "maker-empty")
	tt.RightClickAt(ui.Point{X: 460, Y: 240})
	if !slices.Contains(menuLabels(tt), "新建文件夹") {
		t.Fatal("empty folder has no creation menu")
	}
	if err := chooseMenu(tt, "新建文件夹"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if on, _ := tt.TextInputActive(); !on || a.creating == nil || a.creating.dir != "/新建文件夹" {
		t.Fatal("empty folder menu did not start naming in this folder")
	}
}

func TestNewFolderMenus(t *testing.T) {
	for _, view := range []string{"list", "grid"} {
		t.Run(view, func(t *testing.T) {
			a, tt, _ := signedIn(t)
			a.gridView = view == "grid"
			a.refresh()
			tt.Advance(2 * time.Second)
			l := a.listings["/"]
			if len(l.items.Peek()) != len(l.files) || !tt.HasText("新建文件夹") || tt.HasText("上传文件") {
				t.Fatalf("unexpected actions in %q", tt.Texts())
			}
			save(t, tt, "folder-"+view)
			tt.RightClickAt(ui.Point{X: 680, Y: 490})
			if labels := menuLabels(tt); !slices.Equal(labels, []string{"新建文件夹", "刷新"}) {
				t.Fatalf("background menu %q", labels)
			}
			save(t, tt, "folder-"+view+"-background")
			tt.Key(0, ui.KeyEscape)
			tt.Advance(300 * time.Millisecond)
			rightClickRow(t, tt, "照片")
			if labels := menuLabels(tt); !slices.Contains(labels, "新建文件夹") || !slices.Contains(labels, "打开") {
				t.Fatalf("item menu %q", labels)
			}
			save(t, tt, "folder-"+view+"-item")
			if err := chooseMenu(tt, "新建文件夹"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(300 * time.Millisecond)
			if on, _ := tt.TextInputActive(); !on || a.creatingIn(l) == nil || l.files[0].FsID != draftID || l.sel.Len() != 0 {
				t.Fatal("menu did not start naming alongside the clicked folder")
			}
		})
	}
}

func TestNewFolderAfterScroll(t *testing.T) {
	for _, view := range []string{"list", "grid"} {
		t.Run(view, func(t *testing.T) {
			a, tt, srv := signedIn(t)
			for i := 1; i <= 100; i++ {
				srv.Add(fakepan.Node{Path: "/旅行相册/相册 " + itoa(i), IsDir: true})
			}
			a.gridView = view == "grid"
			a.router.Push(filesRoute("/旅行相册"))
			waitFor(t, tt, "100 项")
			tt.Advance(2 * time.Second)
			l := a.listings["/旅行相册"]
			scroll := l.scroll
			if a.gridView {
				scroll = l.grid.scroll
			}
			before, ok := tt.Find("新建文件夹")
			if !ok {
				t.Fatal("missing new folder button")
			}
			scroll.ScrollTo(0, scroll.MaxY()/2)
			waitFor(t, tt, "相册 50")
			tt.Advance(2 * time.Second)
			if after, ok := tt.Find("新建文件夹"); !ok || after != before || scroll.Y() == 0 {
				t.Fatal("new folder button did not stay visible while scrolling")
			}
			save(t, tt, "folder-"+view+"-scroll")
			tt.ClickAt(before.Center())
			tt.Advance(time.Second)
			if on, _ := tt.TextInputActive(); !on || a.creatingIn(l) == nil || scroll.Y() != 0 {
				t.Fatalf("draft not focused at top, scroll=%v", scroll.Y())
			}
		})
	}
}

// TestRenameInPlace: the name is edited where it shows, as in Finder: F2,
// Enter, the menu or a slow second click start it, Enter or a click away
// keeps the name, Escape goes back, and a double click still opens.
func TestRenameInPlace(t *testing.T) {
	// The retained list binds Enter when signedIn mounts it.
	defer func(was bool) { enterRenames = was }(enterRenames)
	enterRenames = true
	a, tt, srv := signedIn(t)
	editing := func() bool { on, _ := tt.TextInputActive(); return on }
	tt.Advance(time.Second)
	mustClick(t, tt, "README.md")
	// A click choosing a file edits nothing, however long after.
	tt.Advance(time.Second)
	if editing() {
		t.Fatal("a click choosing a row edited its name")
	}
	tt.Key(0, ui.KeyF2)
	tt.Advance(300 * time.Millisecond)
	if !editing() || a.dlg.open {
		t.Fatalf("F2 did not edit the name in place: dialog %v", a.dlg.open)
	}
	save(t, tt, "rename-in-place")
	// The name without its extension is chosen: typing replaces it.
	tt.Type("说明")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(16 * time.Millisecond)
	if editing() || !tt.HasText("说明.md") {
		t.Fatalf("Enter did not keep the name: %q", tt.Texts())
	}
	settle(tt)
	if !srv.Exists("/说明.md") || srv.Exists("/README.md") {
		t.Fatal("not renamed on the netdisk")
	}

	// A second click on the name of the file chosen edits it, once a
	// double click is out of reach; Escape goes back.
	clickName := func(name string) {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		tt.ClickAt(ui.Point{X: r.X + 60, Y: r.Y + r.H/2})
	}
	clickName("说明.md")
	tt.Advance(200 * time.Millisecond)
	if editing() {
		t.Fatal("editing before the double click time")
	}
	tt.Advance(400 * time.Millisecond)
	if !editing() {
		t.Fatalf("a slow click did not edit the name: %+v %+v", a.renaming, a.slow)
	}
	tt.Type("别的")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if editing() || !tt.HasText("说明.md") {
		t.Fatalf("Escape did not go back: %q", tt.Texts())
	}

	// Enter edits, the list having the focus back; a name the netdisk
	// would refuse keeps it editing; a click away keeps the name typed.
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("a/b")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	if !editing() || !tt.HasText(`名称不能包含 / \ : * ? " < > |`) {
		t.Fatalf("a name with a slash ended editing without a word: %v %+v %q", editing(), a.renaming, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("读我.md")
	mustClick(t, tt, "安装包.dmg")
	settle(tt)
	if editing() || !srv.Exists("/读我.md") {
		t.Fatalf("a click away did not keep the name: %+v", a.renaming)
	}

	// A double click opens, and edits nothing.
	mustClick(t, tt, "读我.md")
	tt.Advance(time.Second)
	mustClick(t, tt, "读我.md")
	r, _ := tt.Find("读我.md")
	tt.ClickCount(r.Center(), 2)
	tt.Advance(time.Second)
	if editing() || a.pv == nil {
		t.Fatalf("a double click edited %v, previewed %v", editing(), a.pv != nil)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// From the selection bar, in the list.
	mustClick(t, tt, "重命名")
	tt.Advance(300 * time.Millisecond)
	if a.renaming == nil || !editing() {
		t.Fatal("the selection bar did not edit the name")
	}
	tt.Type("说明")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if !srv.Exists("/说明.md") {
		t.Fatal("not renamed from the selection bar")
	}

	// In the grid: from the menu, Enter, and a slow click.
	a.gridView = true
	a.refresh()
	tt.Advance(time.Second)
	if err := tt.RightClick("安装包.dmg"); err != nil {
		t.Fatal(err)
	}
	if err := chooseMenu(tt, "重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	save(t, tt, "rename-in-grid")
	tt.Type("安装器")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if a.renaming != nil || !srv.Exists("/安装器.dmg") {
		t.Fatalf("not renamed from the grid: %+v", a.renaming)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	if a.renaming == nil {
		t.Fatal("Enter did not edit the tile")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if a.renaming != nil || !srv.Exists("/安装器.dmg") {
		t.Fatal("Escape did not go back in the grid")
	}
	r, _ = tt.Find("安装器.dmg")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + 138}) // its name, under the thumbnail
	tt.Advance(600 * time.Millisecond)
	if a.renaming == nil {
		t.Fatal("a slow click did not edit the tile")
	}
}

func TestDeleteUndoAndRecycle(t *testing.T) {
	a, tt, srv := signedIn(t)
	f := fileNamed(t, a, "/", "安装包.dmg")
	l := a.listings["/"]
	l.sel.Add(f.FsID)
	tt.Advance(500 * time.Millisecond)
	save(t, tt, "selection-bar")
	if !tt.HasText("已选 1 项") {
		t.Fatalf("selection bar missing: %q", tt.Texts())
	}
	// Delete goes at once, with no question: it can be undone.
	tt.Key(0, ui.KeyDelete)
	if a.dlg.open {
		t.Fatal("delete asks first")
	}
	waitFor(t, tt, "撤销")
	if srv.Exists("/安装包.dmg") {
		t.Fatal("expected deletion before undo")
	}
	mustClick(t, tt, "撤销")
	settle(tt)
	if !srv.Exists("/安装包.dmg") || !listed(a, "/", f.Name) {
		t.Fatal("undo did not restore the file")
	}

	// Delete again and restore from the recycle bin page.
	a.remove("/", []baidu.File{fileNamed(t, a, "/", "安装包.dmg")})
	settle(tt)
	a.router.Push("/recycle")
	waitFor(t, tt, "安装包.dmg")
	tt.Advance(500 * time.Millisecond)
	save(t, tt, "recycle")
	mustClick(t, tt, "还原")
	settle(tt)
	if !srv.Exists("/安装包.dmg") || len(a.recycle.items) != 0 {
		t.Errorf("restore from bin failed")
	}
}

func TestMoveWithPicker(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.ask(dlgMove, "/", []baidu.File{fileNamed(t, a, "/", "安装包.dmg")})
	tt.Advance(400 * time.Millisecond)
	save(t, tt, "dialog-move")
	mustClick(t, tt, "打开 代码")
	tt.Advance(300 * time.Millisecond)
	if a.dlg.picker.dir != "/代码" {
		t.Fatalf("picker in %q", a.dlg.picker.dir)
	}
	mustClick(t, tt, "移动到这里")
	settle(tt)
	if !srv.Exists("/代码/安装包.dmg") || srv.Exists("/安装包.dmg") {
		t.Errorf("move failed: %q", a.dlg.err)
	}
}

func TestMoveFromDeepFolder(t *testing.T) {
	a, tt, srv := signedIn(t)
	const dir = "/资料/历年归档与原始素材/春季旅行/第二天/相机原片/精选/待整理"
	const name = "记录.txt"
	srv.Add(fakepan.Node{Path: dir + "/" + name, Data: []byte("hi")})
	a.router.Push(filesRoute(dir))
	waitFor(t, tt, name)
	a.ask(dlgMove, dir, []baidu.File{fileNamed(t, a, dir, name)})
	tt.Advance(400 * time.Millisecond)

	mustClick(t, tt, "上层文件夹")
	if err := chooseMenu(tt, "相机原片"); err != nil {
		t.Fatal(err)
	}
	if got := a.dlg.picker.dir; got != "/资料/历年归档与原始素材/春季旅行/第二天/相机原片" {
		t.Fatalf("folded destination = %q", got)
	}
	mustClick(t, tt, "资料")
	if got := a.dlg.picker.dir; got != "/资料" {
		t.Fatalf("shallow destination = %q", got)
	}
	if a.currentDir() != dir || !srv.Exists(dir+"/"+name) {
		t.Fatal("choosing a destination changed the source before confirmation")
	}
	mustClick(t, tt, "移动到这里")
	settle(tt)
	if !srv.Exists("/资料/"+name) || srv.Exists(dir+"/"+name) {
		t.Fatalf("move failed: %q", a.dlg.err)
	}
}

func TestCopyToRootFromLongPath(t *testing.T) {
	a, tt, srv := signedIn(t)
	const dir = "/归档/备份/这是一段很长的文件夹名称即使它自己就超过了弹窗宽度也应保留根目录入口"
	srv.Add(fakepan.Node{Path: dir + "/副本.txt", Data: []byte("hi")})
	a.router.Push(filesRoute(dir))
	waitFor(t, tt, "副本.txt")
	a.ask(dlgCopy, dir, []baidu.File{fileNamed(t, a, dir, "副本.txt")})
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, "我的文件")
	if a.dlg.picker.dir != "/" || a.currentDir() != dir {
		t.Fatalf("picker in %q, browser in %q", a.dlg.picker.dir, a.currentDir())
	}
	mustClick(t, tt, "复制到这里")
	settle(tt)
	if !srv.Exists("/副本.txt") || !srv.Exists(dir+"/副本.txt") {
		t.Fatalf("copy failed: %q", a.dlg.err)
	}
}

func TestSearch(t *testing.T) {
	a, tt, srv := signedIn(t)
	a.search("img_231")
	waitFor(t, tt, "找到 10 个结果")
	tt.Advance(500 * time.Millisecond)
	save(t, tt, "search")

	// From a folder, search starts there and can expand to the whole netdisk.
	srv.Add(fakepan.Node{Path: "/文档/img_2319-副本.txt", Data: []byte("x")})
	a.router.Push(filesRoute("/照片"))
	waitFor(t, tt, "IMG_2310.jpg")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Advance(200 * time.Millisecond)
	tt.Type("img_231")
	tt.Key(0, ui.KeyEnter)
	waitFor(t, tt, "在「照片」中找到 10 个结果")
	tt.Advance(500 * time.Millisecond)
	save(t, tt, "search-in-folder")
	mustClick(t, tt, "整个网盘")
	waitFor(t, tt, "找到 11 个结果")
	a.search("img_2319")
	waitFor(t, tt, "找到 2 个结果")
}

// TestNarrowSelectionBar keeps the selection bar on one line in the
// narrowest window: its actions drop their labels for icons, which still
// act.
func TestNarrowSelectionBar(t *testing.T) {
	a, tt, _ := signedIn(t)
	l := a.listings["/"]
	l.sel.Add(fileNamed(t, a, "/", "安装包.dmg").FsID)
	tt.Advance(time.Second)
	if r, _ := tt.Find("重命名"); r.W < 60 {
		t.Fatalf("no label at full width: %v", r)
	}
	tt.Resize(780, 600)
	// The labels fold away rather than vanish, though the window resized.
	tt.Advance(90 * time.Millisecond)
	if r, _ := tt.Find("重命名"); r.W < 35 || r.W > 70 {
		t.Errorf("the labels did not fold away over time: %v", r)
	}
	tt.Advance(time.Second)
	save(t, tt, "selection-bar-narrow")
	if r, _ := tt.Find("重命名"); r.W > 40 {
		t.Errorf("a label in a narrow window: %v", r)
	}
	if r, ok := tt.Find("已选 1 项"); !ok || r.H > 20 {
		t.Errorf("count wraps: %v", r)
	}
	mustClick(t, tt, "重命名")
	if a.renaming == nil {
		t.Error("the icon did not rename")
	}
}

// TestShortcuts: Space looks at the file chosen and closes it again,
// Cmd-1 and Cmd-2 switch the view, Cmd-Up goes up, Cmd-Down opens,
// Cmd-F finds, Cmd-comma opens the settings.
func TestShortcuts(t *testing.T) {
	a, tt, _ := signedIn(t)
	a.router.Push(filesRoute("/照片"))
	waitFor(t, tt, "IMG_2310.jpg")
	l := a.listings["/照片"]
	l.sel.Add(fileNamed(t, a, "/照片", "IMG_2311.jpg").FsID)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeySpace)
	tt.Advance(300 * time.Millisecond)
	if a.pv == nil || a.pv.file.Name != "IMG_2311.jpg" {
		t.Fatal("Space did not preview")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(500 * time.Millisecond)
	if a.pv != nil {
		t.Fatalf("Space did not close the preview; focus %v", tt.Texts()[:3])
	}
	tt.Key(ui.Cmd, ui.Key2)
	tt.Advance(100 * time.Millisecond)
	if !a.gridView {
		t.Error("Cmd-2 kept the list")
	}
	tt.Key(ui.Cmd, ui.Key1)
	tt.Advance(100 * time.Millisecond)
	if a.gridView {
		t.Error("Cmd-1 kept the grid")
	}
	l.sel.Clear()
	l.sel.Add(fileNamed(t, a, "/照片", "京都").FsID)
	tt.Advance(100 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyDown)
	waitFor(t, tt, "kyoto-1.png")
	tt.Key(ui.Cmd, ui.KeyUp)
	tt.Advance(500 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyUp)
	tt.Advance(500 * time.Millisecond)
	if a.currentDir() != "/" {
		t.Errorf("Cmd-Up went to %q", a.currentDir())
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Advance(100 * time.Millisecond)
	tt.Type("img_2310")
	tt.Key(0, ui.KeyEnter)
	waitFor(t, tt, "找到 1 个结果")
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Advance(500 * time.Millisecond)
	if a.router.Path() != "/settings" {
		t.Errorf("Cmd-comma went to %q", a.router.Path())
	}
}

func TestSearchKeyboard(t *testing.T) {
	a, tt, _ := signedIn(t)
	tt.Advance(time.Second)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("img_231")
	tt.Key(0, ui.KeyEscape)
	if a.searchOpen || tt.Focused("搜索网盘") {
		t.Fatal("Escape left search expanded")
	}
	a.search("img_231")
	waitFor(t, tt, "找到 10 个结果")
	tt.Advance(time.Second)
	results := a.found.results
	mustClick(t, tt, results[0].Name)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if a.pv == nil || a.pv.file.FsID != results[1].FsID {
		t.Fatal("Enter did not open the next result")
	}
}
