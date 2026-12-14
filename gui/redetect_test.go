package main

// 「从内容重新识别」与入队时正文识别的界面侧测试。
// 识别规则本身在 internal/core/detect_test.go 里单测,这里只验证接线。

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// writeTXTWithContent 在临时目录放一个指定内容的 txt,返回绝对路径。
func writeTXTWithContent(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写 %s: %v", name, err)
	}
	return path
}

// 正文开头有元信息时,入队就该把识别结果填进表单字段(文件名只是通用的 book.txt)。
func TestAddPathsFillsBooknameFromContent(t *testing.T) {
	a := newApp()
	path := writeTXTWithContent(t, "book.txt", "书名：希灵帝国\n作者：远瞳\n\n第1章 开端\n\n正文。\n")
	if got, _ := a.addPaths(context.Background(), []string{path}); got != 1 {
		t.Fatalf("加入 %d 本,想要 1", got)
	}
	it := &a.items[0]
	if got, want := it.bookname.Get(), "希灵帝国"; got != want {
		t.Errorf("书名 %q,想要 %q", got, want)
	}
	if got, want := it.author.Get(), "远瞳"; got != want {
		t.Errorf("作者 %q,想要 %q", got, want)
	}
}

// 「从内容重新识别」:用户手改过字段后点按钮应填回识别结果;
// 识别不到时保持原值并给提示,不动用户已填的内容。
func TestRedetectFromContent(t *testing.T) {
	a := newApp()
	path := writeTXTWithContent(t, "书.txt", "书名：希灵帝国\n作者：远瞳\n\n第1章 开端\n\n正文。\n")
	a.addPaths(context.Background(), []string{path})
	it := &a.items[0]
	it.bookname.Set("手改书名")
	it.author.Set("手改作者")

	a.redetectFromContent(it)
	if got, want := it.bookname.Get(), "希灵帝国"; got != want {
		t.Errorf("书名 %q,想要 %q", got, want)
	}
	if got, want := it.author.Get(), "远瞳"; got != want {
		t.Errorf("作者 %q,想要 %q", got, want)
	}
	if got := it.notice.Get(); got != "" {
		t.Errorf("提示 %q,想要空", got)
	}

	// 没有任何元信息:保持原值,并给提示。
	plain := writeTXTWithContent(t, "plain.txt", "第1章 开端\n\n正文。\n")
	a.addPaths(context.Background(), []string{plain})
	plainItem := &a.items[1]
	plainItem.bookname.Set("旧书名")
	plainItem.author.Set("旧作者")
	a.redetectFromContent(plainItem)
	if got, want := plainItem.bookname.Get(), "旧书名"; got != want {
		t.Errorf("书名 %q,想要 %q(不该动)", got, want)
	}
	if got := plainItem.notice.Get(); got == "" {
		t.Error("识别不到时应有提示")
	}
}
