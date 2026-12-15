package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// bookOf 把界面上的下拉与勾选换成命令行认的值:「自动」是空串,语种用
// BCP47,格式拼成逗号列表,输出落在输出目录里、叫「书名」。
func TestBookOfMapsLabelsToFlagValues(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "一本.txt")
	a.addPaths(context.Background(), []string{path})

	it := a.selected()
	it.bookname.Set("第一本")
	it.lang.Set(settings.LangZhTW)
	it.encoding.Set(settings.EncGB180)
	it.epub.Set(false)
	it.azw3.Set(true)
	it.mobi.Set(true)

	book, ok := it.values().BookOf(it.path)
	if !ok {
		t.Fatal("bookOf 说这本不能转")
	}
	if book.Lang != "zh-TW" {
		t.Errorf("Lang = %q,想要 zh-TW", book.Lang)
	}
	if book.Encoding != "gb18030" {
		t.Errorf("Encoding = %q,想要 gb18030", book.Encoding)
	}
	if book.Format != "azw3,mobi" {
		t.Errorf("Format = %q,想要 azw3,mobi", book.Format)
	}
	if want := filepath.Join(filepath.Dir(path), "第一本"); filepath.Clean(book.Out) != filepath.Clean(want) {
		t.Errorf("Out = %q,想要 %q", book.Out, want)
	}
}

// 书名留空时用文件名兜底,免得 Check 因为空书名报错——命令行也是这么处理的。
func TestBookOfFallsBackToFileName(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "人间词话.txt")
	a.addPaths(context.Background(), []string{path})

	sel := a.selected()
	book, ok := sel.values().BookOf(sel.path)
	if !ok {
		t.Fatal("bookOf 说这本不能转")
	}
	if book.Bookname != "人间词话" {
		t.Errorf("Bookname = %q,想要 人间词话", book.Bookname)
	}
	if want := filepath.Join(filepath.Dir(path), "人间词话"); filepath.Clean(book.Out) != filepath.Clean(want) {
		t.Errorf("Out = %q,想要 %q", book.Out, want)
	}
}

// 入队之后文件被删掉了就别硬转,交给界面标失败。
func TestBookOfSkipsMissingFile(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "一本.txt")
	a.addPaths(context.Background(), []string{path})
	if err := os.Remove(path); err != nil {
		t.Fatalf("删文件: %v", err)
	}

	sel := a.selected()
	if _, ok := sel.values().BookOf(sel.path); ok {
		t.Error("文件已经没了,bookOf 还说能转")
	}
}

// 转换整队:每本都要在输出目录留下 epub,状态从待处理一路走到已完成。
// 这里跑的是真的 kafcli.Convert,不造假——「转换真的能跑完」就是要验的事。
func TestRunQueueBuildsEpubPerBook(t *testing.T) {
	a := newApp()
	one := writeTXT(t, "一本.txt")
	two := writeTXT(t, "二本.txt")
	a.addPaths(context.Background(), []string{one, two})

	if ok := a.runQueue(context.Background(), a.snapshotJobs(), a.onUI); ok != 2 {
		t.Fatalf("成功 %d 本,想要 2(一本 %q %q / 二本 %q %q)", ok,
			a.items[0].status.Get(), a.items[0].notice.Get(),
			a.items[1].status.Get(), a.items[1].notice.Get())
	}
	for _, pair := range []struct{ dir, name string }{
		{filepath.Dir(one), "一本"},
		{filepath.Dir(two), "二本"},
	} {
		product := filepath.Join(pair.dir, pair.name+".epub")
		if _, err := os.Stat(product); err != nil {
			t.Errorf("缺少产物 %s: %v", product, err)
		}
	}
	for _, it := range a.items {
		if it.status.Get() != statusDone {
			t.Errorf("%s 状态 %q,想要 %q", filepath.Base(it.path), it.status.Get(), statusDone)
		}
	}
}

// 取消:一本书都不该再转,状态写明取消,不能留着「转换中」转圈。
func TestRunQueueReportsCancel(t *testing.T) {
	a := newApp()
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt"), writeTXT(t, "二本.txt")})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if ok := a.runQueue(ctx, a.snapshotJobs(), a.onUI); ok != 0 {
		t.Fatalf("成功 %d 本,想要 0", ok)
	}
	for _, it := range a.items {
		if it.status.Get() != statusFailed {
			t.Errorf("%s 状态 %q,想要 %q", filepath.Base(it.path), it.status.Get(), statusFailed)
		}
		if !strings.Contains(it.notice.Get(), "取消") {
			t.Errorf("%s 说明 %q,想含「取消」", filepath.Base(it.path), it.notice.Get())
		}
	}
}

// 转换整队跑在后台线程上,而 MyGo 的信号只能在主线程改。这组用例因此带着
// 一个无头窗口跑:start 之后靠 Frame 把后台投递的改动取出来,才能既不丢更新
// 也不触数据竞争(-race 曾经在这里报过)。

// newWindowedApp 开一个无头窗口并把界面搭起来。
func newWindowedApp(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	t.Cleanup(tt.Close)
	return a, tt
}

// openRules 打开某一本的「规则与排版」弹窗（原来要切到「章节与正则」页）。
func openRules(t *testing.T, a *app, tt *ui.Tester, path string) {
	t.Helper()
	it := a.itemAt(path)
	if it == nil {
		t.Fatalf("队列里找不到 %q", path)
	}
	a.openRules(it)
	tt.Advance(200 * time.Millisecond)
}

// settle 一帧一帧地画,直到 cond 成立或超时。后台线程只往窗口投递改动,
// 画一帧就清一次投递队列,所以「画帧」就是测试里的等。
func settle(t *testing.T, tt *ui.Tester, cond func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(120 * time.Second)
	for {
		tt.Frame()
		if cond() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// start 在后台跑,跑完必须把「在转」标记清掉,否则停止按钮一直亮着;
// 底栏还要给出成败汇总——用户就是靠这行字知道刚才那一下发生了什么。
func TestStartConvertsThroughWindow(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})

	a.start()
	if !settle(t, tt, func() bool { return !a.running.Get() }) {
		t.Fatal("start 之后 running 一直没清")
	}
	if got := a.items[0].status.Get(); got != statusDone {
		t.Fatalf("状态 %q(说明 %q),想要 %q", got, a.items[0].notice.Get(), statusDone)
	}
	if !tt.HasText("完成 1 本") {
		t.Errorf("底栏没给出汇总,当前文案 %v", tt.Texts())
	}
	if got := a.percent.Get(); got != 1 {
		t.Errorf("进度条 = %.2f,想要 1(走满)", got)
	}
}

// 正在转的时候队列不该被清空——转换用的是入队时拼好的副本,但清掉之后
// 界面就看不到进度了,所以直接拦住。
func TestClearBlockedWhileRunning(t *testing.T) {
	a := newApp()
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.running.Set(true)

	a.clear()
	if a.count() != 1 {
		t.Errorf("清空后还剩 %d 本,想要 1(正在转时不该清)", a.count())
	}
}
