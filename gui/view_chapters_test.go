package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 页面上改过的正则要真的进到 book 里;没改的字段沿用 kafcli.SetDefault。
func TestChaptersFormFeedsBook(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "正则.txt")
	a.addPaths(context.Background(), []string{path})

	it := a.selected()
	base, ok := it.bookOf()
	if !ok {
		t.Fatal("bookOf 说这本不能转")
	}
	if base.Match == "" {
		t.Fatal("SetDefault 之后 match 不该为空,这条测试就没有意义了")
	}

	it.match.Set(`^第\d+章`)
	it.exclude.Set(`^警告：`)
	it.unknown.Set("正文")
	it.separate.Set(true)
	it.tips.Set(false)

	book, ok := it.bookOf()
	if !ok {
		t.Fatal("bookOf 说这本不能转")
	}
	if book.Match != `^第\d+章` {
		t.Errorf("Match = %q,想要 %q", book.Match, `^第\d+章`)
	}
	if book.ExclusionPattern != `^警告：` {
		t.Errorf("ExclusionPattern = %q", book.ExclusionPattern)
	}
	if book.UnknownTitle != "正文" {
		t.Errorf("UnknownTitle = %q", book.UnknownTitle)
	}
	if !book.SeparateChapterNumber {
		t.Error("SeparateChapterNumber 该是 true")
	}
	if book.Tips {
		t.Error("取消勾选后 Tips 该是 false,-tips 没接到界面上")
	}
}

// TestTryParseCountsChaptersWithoutWriting 验证「试解析」数出章数,且不写出任何文件。
//
// 走真入口:点一下按钮让解析在后台跑完,顺便确认它没写出文件。
func TestTryParseCountsChaptersWithoutWriting(t *testing.T) {
	a, tt := newWindowedApp(t)
	path := writeTXT(t, "试解析.txt")
	a.addPaths(context.Background(), []string{path})
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("切到「章节与正则」: %v", err)
	}
	it := &a.items[0]

	parseOnce(t, tt, it)
	if got := it.parseResult.Get(); got != "4 章" {
		t.Errorf("默认 -tips 的解析结果 = %q,想要 \"4 章\"", got)
	}
	if !strings.Contains(it.parseList.Get(), "制作说明") {
		t.Errorf("章节列表没列出自动补的首尾章: %q", it.parseList.Get())
	}

	// 关掉 -tips 再解一次,章数应该少 2。
	it.tips.Set(false)
	parseOnce(t, tt, it)
	if got := it.parseResult.Get(); got != "2 章" {
		t.Errorf("关掉 -tips 的解析结果 = %q,想要 \"2 章\"", got)
	}

	// 没写出任何文件:txt 旁边只该有它自己。
	rest, err := filepath.Glob(filepath.Join(filepath.Dir(path), "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 1 {
		t.Errorf("试解析写出了多余文件: %v", rest)
	}
}

// parseOnce 点一下「试解析」并等它跑完。点完 parsing 就该是亮的(那一下在界面
// 线程同步置真),所以拿它当「跑完了没有」的判据最靠得住。
func parseOnce(t *testing.T, tt *ui.Tester, it *queueItem) {
	t.Helper()
	if err := tt.Click("试解析"); err != nil {
		t.Fatalf("点「试解析」: %v", err)
	}
	// 这里不断言 parsing 亮着:文件读不到这类解析快得离谱,Click 自己带的那一帧
	// 就能把结果投回来,parsing 已经灭了。真跑没跑由各用例断言自己的结果字符串。
	if !settle(t, tt, func() bool { return !it.parsing.Get() }) {
		t.Fatalf("试解析一直没结束,当前界面 %v", tt.Texts())
	}
}

// TestTryParseAfterFileGone 删掉 txt 再点,得给出可读的提示而不是 panic。
func TestTryParseAfterFileGone(t *testing.T) {
	a, tt := newWindowedApp(t)
	path := writeTXT(t, "会消失.txt")
	a.addPaths(context.Background(), []string{path})
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("切到「章节与正则」: %v", err)
	}
	it := &a.items[0]

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	parseOnce(t, tt, it)
	if got := it.parseResult.Get(); !strings.Contains(got, "读不到") {
		t.Errorf("文件消失的提示 = %q,想要「读不到」", got)
	}
}

// TestTryParseIgnoresWhileRunning 解析中重复点不该重开一个解析。守住在 startParse
// 开头:还在解析就直接返回,连后台都不起。
func TestTryParseIgnoresWhileRunning(t *testing.T) {
	a := newApp()
	a.addPaths(context.Background(), []string{writeTXT(t, "重复点击.txt")})
	it := &a.items[0]
	it.parsing.Set(true) // 假装已经在解析

	a.startParse(it)

	if got := it.parseResult.Get(); got != "" {
		t.Errorf("重复点击写出了结果: %q", got)
	}
	if !it.parsing.Get() {
		t.Error("重复点击不该把「解析中」清掉")
	}
}

// 下面两条是「解析在后台跑，界面同时在画帧」这一类竞争的用例。
//
// 为什么不能像上面几条那样直接调函数：真解析跑在另一个线程上，而 MyGo 的信号
// 不带锁。测试里持续推帧，就是在模拟用户那边一直在飞的渲染帧；后台只要直接
// 读写信号，-race 就会报 WARNING: DATA RACE（后台 Signal.Set → engine.mark
// 撞 Tester.Advance → engine.frame）。所以两条都得带无头窗口跑。

// TestTryParseStaysOnUIThread 点「试解析」并让真解析在后台跑完，全程推帧。
// 结束后 parsing 必须落下，结果落在发起那一行上。
func TestTryParseStaysOnUIThread(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "画帧时解析.txt")})
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("切到「章节与正则」: %v", err)
	}
	if err := tt.Click("试解析"); err != nil {
		t.Fatalf("点「试解析」: %v", err)
	}

	it := &a.items[0]
	deadline := time.Now().Add(60 * time.Second)
	for it.parseResult.Get() == "" {
		tt.Advance(30 * time.Millisecond)
		if time.Now().After(deadline) {
			t.Fatalf("试解析一直没给出结果,当前界面 %v", tt.Texts())
		}
	}
	if it.parsing.Get() {
		t.Error("解析都结束了 parsing 还亮着")
	}
	if got := it.parseResult.Get(); !strings.Contains(got, "章") {
		t.Errorf("解析结果 = %q,想要带「章」", got)
	}
	if it.parseList.Get() == "" {
		t.Error("章节列表是空的")
	}
}

// TestRemoveRowWhileParsingDoesNotLeakResult 对第 0 行发起解析，解析在飞时删掉
// 那一行并补一本新书进来。回来的结果哪儿都不该写。
//
// 「结果确实回来了」由上面那条证明：同一个入口、同一批文件，那条推同样久的帧
// 就能看到结果落在自己行上。所以这条看到的全是空，才是真丢掉了，不是没跑完。
func TestRemoveRowWhileParsingDoesNotLeakResult(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "会被删掉.txt"), writeTXT(t, "排在第二.txt")})
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("切到「章节与正则」: %v", err)
	}
	if err := tt.Click("试解析"); err != nil {
		t.Fatalf("点「试解析」: %v", err)
	}

	a.removeAt(0)
	a.addPaths(context.Background(), []string{writeTXT(t, "新来的.txt")})

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tt.Advance(30 * time.Millisecond)
	}

	if got := a.count(); got != 2 {
		t.Fatalf("队列里 %d 本,想要 2", got)
	}
	for i := range a.items {
		it := &a.items[i]
		if it.parsing.Get() {
			t.Errorf("第 %d 行(%s)被标成解析中", i, it.path)
		}
		if got := it.parseResult.Get(); got != "" {
			t.Errorf("第 %d 行(%s)的解析结果 = %q,想要空:解析中途删掉的行,结果不该落到别的书上",
				i, filepath.Base(it.path), got)
		}
		if got := it.parseList.Get(); got != "" {
			t.Errorf("第 %d 行(%s)的章节列表 = %q,想要空", i, filepath.Base(it.path), got)
		}
	}
}
