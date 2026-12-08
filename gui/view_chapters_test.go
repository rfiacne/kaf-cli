package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// 试解析读文件报章数,但不生成任何输出文件。
func TestTryParseCountsChaptersWithoutWriting(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "试解析.txt")
	a.addPaths(context.Background(), []string{path})
	it := a.selected()

	a.tryParse(it)

	// 命令行默认 -tips:首尾各多一章「制作说明」,所以默认看到 4 章,不是 2 章。
	if got := it.parseResult.Get(); !strings.Contains(got, "4 章") {
		t.Errorf("试解析结果 = %q,想要提到 4 章(含首尾两章制作说明)", got)
	}
	if list := it.parseList.Get(); !strings.Contains(list, "制作说明") {
		t.Errorf("章节列表里没体现制作说明: %q", list)
	}
	// 勾掉 -tips 就只剩正文的两章。
	it.tips.Set(false)
	a.tryParse(it)
	if got := it.parseResult.Get(); !strings.Contains(got, "2 章") {
		t.Errorf("关掉 -tips 后 = %q,想要 2 章", got)
	}
	if list := it.parseList.Get(); !strings.Contains(list, "第一章 开端") || !strings.Contains(list, "第二章 转折") {
		t.Errorf("章节列表 = %q", list)
	}
	// 输出目录本该由转换时创建,试解析不该留下任何东西。
	outDir := filepath.Join(filepath.Dir(path), "试解析")
	if entries, err := os.ReadDir(outDir); err == nil && len(entries) > 0 {
		t.Errorf("试解析不该写文件,却看到 %d 个", len(entries))
	}
}

// txt 被删掉之后试解析要说清楚原因,不能 panic,也不能留着上一次的假数字。
func TestTryParseAfterFileGone(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "没了.txt")
	a.addPaths(context.Background(), []string{path})
	it := a.selected()

	if err := os.Remove(path); err != nil {
		t.Fatalf("删除测试文件: %v", err)
	}
	a.tryParse(it)

	if got := it.parseResult.Get(); got == "" || strings.Contains(got, "章") {
		t.Errorf("文件没了应给出失败原因,得到 %q", got)
	}
	if it.parseList.Get() != "" {
		t.Errorf("失败时不该留着上一次的章节列表,得到 %q", it.parseList.Get())
	}
}

// 解析中的那一次点击不该并发跑第二遍,也不能把 UI 卡住。
func TestTryParseIgnoresWhileRunning(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "重复.txt")
	a.addPaths(context.Background(), []string{path})
	it := a.selected()
	it.parsing.Set(true)

	done := make(chan struct{})
	go func() {
		a.tryParse(it)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("已经在解析时又开了一次")
	}
	if got := it.parseResult.Get(); got != "" {
		t.Errorf("重复点击不该改动结果,得到 %q", got)
	}
}
