package app

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pengstem/NetdiskGo/internal/fakepan"
	"github.com/pengstem/NetdiskGo/internal/transfer"
)

func TestTileBreaks(t *testing.T) {
	// Use fixed advances to exercise the same boundaries on all platforms.
	width := func(s string) float32 { return 12 * float32(utf8.RuneCountInString(s)) }
	for _, part := range []string{"S01E03", "v1.2.3", "2160p", "👩🏽‍💻", "e\u0301", "🇨🇳"} {
		name := "冬季旅行摄影作品展览" + part + ".pdf"
		shown := layoutTileName(name, width)
		if !strings.Contains(shown, part) || strings.ReplaceAll(shown, "\n", "") != name {
			t.Errorf("%q split as %q", name, shown)
		}
	}
	for _, name := range []string{"冬季旅行摄影作品展览（终稿）.pdf", "相册【第十二版】预览稿.pdf", "拍摄日记（附录）目录.docx"} {
		shown := layoutTileName(name, width)
		first, second, ok := strings.Cut(shown, "\n")
		if !ok || strings.HasSuffix(first, "（") || strings.HasSuffix(first, "【") || strings.HasPrefix(second, "】") || strings.HasPrefix(second, "）") || abs32(width(first)-width(second)) > 48 {
			t.Errorf("unbalanced %q", shown)
		}
	}
	long := layoutTileName(strings.Repeat("夏季相册👨‍👩‍👧", 9)+"_v03.png", width)
	if !strings.HasSuffix(long, "v03.png") || strings.Count(long, "…") != 1 || strings.ContainsAny(strings.ReplaceAll(long, "👨‍👩‍👧", ""), "👨‍👩👧") {
		t.Errorf("bad omission %q", long)
	}
}

func TestTransferDetailStaysInline(t *testing.T) {
	a, tt, _ := signedIn(t)
	task := transfer.Task{ID: 1, Kind: transfer.Upload, Name: "冬季旅行摄影作品展_主视觉海报_打印版_v04.pdf", State: transfer.Running, Size: 128 << 30, Done: 120 << 20, Speed: 3 << 20}
	a.transfers.setTasks([]transfer.Task{task, {ID: 2, Name: "原图.zip", State: transfer.Running, Size: 100 << 20, Done: 50 << 20, Speed: 1 << 20}})
	a.router.Push("/transfers")
	waitFor(t, tt, task.Name)
	for _, size := range []float32{1180, 780, 940, 1540, 1180} {
		tt.Resize(size, 540)
		tt.Advance(time.Second)
		tt.Advance(time.Second)
		find := func(text string) ui.Rect {
			t.Helper()
			box, ok := tt.Find(text)
			if !ok {
				t.Fatalf("window %.0f missing %q in %q", size, text, tt.Texts())
			}
			return box
		}
		name, percent, progress := find(task.Name), find("0%"), find("进度")
		if abs32(name.X-find("文件名").X) > 1 || percent.X < name.X+name.W-1 ||
			abs32(progress.X-percent.X) > 1 || progress.W-percent.W < 48 || abs32(percent.Center().Y-name.Center().Y) > 2 {
			t.Errorf("window %.0f name %+v percentage %+v progress %+v", size, name, percent, progress)
		}
		for heading, value := range map[string]string{
			"已传 / 总大小": "120 MB / 128 GB",
			"速度":       "3.0 MB/s",
			"剩余 / 状态":  "12 小时 7 分",
		} {
			if size == 780 {
				value = strings.ReplaceAll(value, " ", "")
			}
			header, cell := find(heading), find(value)
			if abs32(cell.Center().X-header.Center().X) > 1 || abs32(cell.Center().Y-name.Center().Y) > 2 || cell.X+cell.W > size || cell.H > 21 {
				t.Errorf("window %.0f header %s %+v cell %+v", size, heading, header, cell)
			}
		}
		if size == 780 {
			save(t, tt, "transfer-reflow")
		}
	}
}

func TestReadingMode(t *testing.T) {
	a, tt, srv := signedIn(t)
	const content = "周末旅行  计划 v2.1\n\n原图 128 GB，保留两份。\n"
	names := []string{"计划.TXT", "备份.log", "参数.ini"}
	for _, name := range names {
		srv.Add(fakepan.Node{Path: "/文档/" + name, Data: []byte(content)})
	}
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "计划.TXT")
	for _, name := range names {
		a.open(fileNamed(t, a, "/文档", name))
		waitPreview(t, a, tt, func() bool { return a.pv.buf != nil })
		tt.Advance(time.Second)
		pv := a.pv
		source := name != "计划.TXT"
		pv.ed.Select(0, len("周末旅行"))
		for i := 0; i < 3; i++ {
			if pv.source != source || !pv.ed.ReadOnly || pv.ed.SelectedText() != "周末旅行" || (pv.ed.LineNumbers == editor.LineNumbersOff) == source || pv.ed.NoActiveLine == source {
				t.Fatalf("%s source %v, selection %q", name, pv.source, pv.ed.SelectedText())
			}
			if i == 2 {
				break
			}
			if source {
				mustClick(t, tt, "阅读视图")
			} else {
				mustClick(t, tt, "源文本")
			}
			source = !source
			tt.Advance(time.Second)
		}
		mustClick(t, tt, "复制全文")
		tt.Advance(time.Second)
		if tt.Clipboard() != content {
			t.Fatalf("changed text %q", tt.Clipboard())
		}
		mustClick(t, tt, "页内查找")
		tt.Advance(time.Second)
		tt.Type("原图")
		tt.Advance(time.Second)
		if n, _ := pv.ed.FindMatches(); n != 1 {
			t.Fatalf("found %d matches in %s", n, name)
		}
		tt.Key(0, ui.KeyEscape)
		a.closePreview()
		tt.Advance(time.Second)
	}
}

func TestReadingWidth(t *testing.T) {
	a, tt, srv := signedIn(t)
	const paragraph = "排版测试正文 $HOME/$USER"
	doc := paragraph + "\n\n" + "| 旅行计划资料汇总目录 | 行程安排及目的地说明 | 车辆出发及到达时间 | 需要携带的证件及材料 | 备注补充说明及其他事项 |\n" +
		"|---|---|---|---|---|\n| 甲 | 乙 | 丙 | 丁 | 戊 |\n\n```go\n" + strings.Repeat("example ", 20) + "\n```\n"
	srv.Add(fakepan.Node{Path: "/文档/排版.md", Data: []byte(doc)})
	a.router.Push(filesRoute("/文档"))
	waitFor(t, tt, "排版.md")
	a.open(fileNamed(t, a, "/文档", "排版.md"))
	waitFor(t, tt, paragraph)
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	save(t, tt, "reading-width")
	if _, ok := tt.AccessByRole(ui.RoleCell, "乙"); !ok {
		t.Fatal("wide Markdown table lost its accessible cell name")
	}
	body, ok := tt.Find(paragraph)
	wide, found := tt.Find("旅行计划资料汇总目录")
	if !ok || !found || body.W != readingWidth || wide.X >= body.X || wide.X <= 0 {
		t.Fatalf("body %+v table %+v, texts %q", body, wide, tt.Texts())
	}
	// The preview still has a little space beside the text at minimum
	// window width. The table can use it, but must stay inside the panel.
	gutter := body.X - wide.X
	tt.Resize(780, 540)
	tt.Advance(time.Second)
	tt.Advance(time.Second)
	body, ok = tt.Find(paragraph)
	wide, found = tt.Find("旅行计划资料汇总目录")
	if !ok || !found || wide.X <= 0 || wide.X+wide.W > 780 || abs32(body.X-wide.X) >= gutter {
		t.Fatalf("narrow body %+v table %+v", body, wide)
	}
}
