package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// writeTXT 在临时目录放一个 txt,返回它的绝对路径。
func writeTXT(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	body := "第一章 开端\n\n正文一段。\n\n第二章 转折\n\n又一段。\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("写 %s: %v", name, err)
	}
	return path
}

// 入队即识别:书名/作者优先从正文开头识别(这份夹具的正文没有元信息),
// 回退到文件名的常见形态(「书名_作者」也算);输出目录是 txt 所在目录。
// (旧版这里断言「作者不从文件名拆」,item24 后命令行与界面都会拆,口径同一处。)
func TestAddPathsProbesEachBook(t *testing.T) {
	a := newApp()
	one := writeTXT(t, "人间词话_李煜.txt")
	two := writeTXT(t, "活着.txt")

	if got, _ := a.addPaths(context.Background(), []string{one, two}); got != 2 {
		t.Fatalf("加入 %d 本,想要 2", got)
	}
	if got := a.count(); got != 2 {
		t.Fatalf("队列 %d 本,想要 2", got)
	}

	it := a.items[0]
	if got, want := it.bookname.Get(), "人间词话"; got != want {
		t.Errorf("书名 %q,想要 %q", got, want)
	}
	if got, want := it.author.Get(), "李煜"; got != want {
		t.Errorf("作者 %q,想要文件名里拆出的 %q", got, want)
	}
	if got, want := it.out.Get(), filepath.Dir(one); got != want {
		t.Errorf("输出目录 %q,想要 %q", got, want)
	}
	if got := it.status.Get(); got != statusReady {
		t.Errorf("状态 %q,想要 %q", got, statusReady)
	}
	if got := it.notice.Get(); got != "" {
		t.Errorf("提示 %q,想要空", got)
	}
	if got := it.encoding.Get(); got != settings.EncAuto {
		t.Errorf("编码 %q,想要 %q", got, settings.EncAuto)
	}
	if !it.epub.Get() || it.azw3.Get() || it.mobi.Get() {
		t.Errorf("默认格式 epub=%v azw3=%v mobi=%v,想要只有 epub", it.epub.Get(), it.azw3.Get(), it.mobi.Get())
	}
	if got := a.ready(); got != 2 {
		t.Errorf("就绪 %d 本,想要 2", got)
	}
	// 第一批入队后要自动选中第一本,右侧表单才有内容可改。
	if got := a.sel.Get(); got != one {
		t.Errorf("选中 %q,想要 %q", got, one)
	}
}

// 非 txt、不存在的文件、重复入队,都不该进队列。
func TestAddPathsSkipsUnusable(t *testing.T) {
	a := newApp()
	txt := writeTXT(t, "活着.txt")
	pdf := filepath.Join(filepath.Dir(txt), "说明书.pdf")
	if err := os.WriteFile(pdf, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(filepath.Dir(txt), "没有这个文件.txt")
	dir := t.TempDir()

	if got, _ := a.addPaths(context.Background(), []string{pdf, missing, dir, txt, txt}); got != 1 {
		t.Fatalf("加入 %d 本,想要 1(只算那个 txt,重复的跳过)", got)
	}
	if got := a.count(); got != 1 {
		t.Fatalf("队列 %d 本,想要 1", got)
	}
	if got := a.items[0].path; got != txt {
		t.Errorf("路径 %q,想要 %q", got, txt)
	}
}

// 删掉选中项后,选中要落到同一位置的下一本;删空了就没有选中。
func TestRemoveAtMovesSelection(t *testing.T) {
	a := newApp()
	one := writeTXT(t, "一本.txt")
	two := writeTXT(t, "二本.txt")
	three := writeTXT(t, "三本.txt")
	a.addPaths(context.Background(), []string{one, two, three})
	a.sel.Set(two)

	a.removeAt(1)
	if got := a.count(); got != 2 {
		t.Fatalf("队列 %d 本,想要 2", got)
	}
	if got := a.sel.Get(); got != three {
		t.Errorf("选中 %q,想要后面的 %q", got, three)
	}

	a.removeAt(1)
	a.removeAt(0)
	if got := a.count(); got != 0 {
		t.Fatalf("队列 %d 本,想要 0", got)
	}
	if got := a.sel.Get(); got != "" {
		t.Errorf("选中 %q,想要空", got)
	}
	if it := a.selected(); it != nil {
		t.Errorf("selected() 返回 %+v,想要 nil", it)
	}
}

// 拖行调顺序。to 是「排到谁前面」的下标(ui.List 与 ui.MoveItems 的语义),
// 等于总数时排到最后。选中跟着书走,不跟着行号走。
func TestReorderMovesBeforeTo(t *testing.T) {
	a := newApp()
	one := writeTXT(t, "一本.txt")
	two := writeTXT(t, "二本.txt")
	three := writeTXT(t, "三本.txt")
	a.addPaths(context.Background(), []string{one, two, three})
	a.sel.Set(one)

	// 把一本排到三本前面。
	a.reorder([]int{0}, 2)
	got := []string{a.items[0].path, a.items[1].path, a.items[2].path}
	want := []string{two, one, three}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("排到前面后顺序 %v,想要 %v", got, want)
		}
	}

	// to 等于总数:排到最后。
	a.reorder([]int{0}, 3)
	want = []string{one, three, two}
	got = []string{a.items[0].path, a.items[1].path, a.items[2].path}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("排到最后后顺序 %v,想要 %v", got, want)
		}
	}

	// 选中跟着书走,不能跟着行号走。
	if s := a.selected(); s == nil || s.path != one {
		t.Errorf("选中 %+v,想要还是 %q", s, one)
	}
}

// 清空之后计数归零,选中也归零。
func TestClearEmptiesQueue(t *testing.T) {
	a := newApp()
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt"), writeTXT(t, "二本.txt")})
	a.clear()

	if a.count() != 0 || a.ready() != 0 {
		t.Errorf("清空后 count=%d ready=%d,想要都是 0", a.count(), a.ready())
	}
	if a.sel.Get() != "" {
		t.Errorf("清空后选中 %q,想要空", a.sel.Get())
	}
}
