package kafcli_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kafcli "github.com/ystyle/kaf-cli"
)

// 这一层是给库调用方用的门面,单独测一遍:
// 内部包重构时不能悄悄改掉对外行为。

// newBook 准备一本两章的小书,输出目录在临时目录里。
// 不设置 Printer,顺便验证未设置时库保持静默、不会 panic。
func newBook(t *testing.T) *kafcli.Book {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "测试书.txt")
	content := strings.Join([]string{"第一章 起", "正文A", "第二章 走", "正文B", ""}, "\n")
	if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	book, err := kafcli.NewSimpleBook(src)
	if err != nil {
		t.Fatal(err)
	}
	book.Format = "epub"
	book.Cover = "none"
	book.Out = filepath.Join(dir, "输出结果")
	return book
}

func TestConvertEndToEnd(t *testing.T) {
	book := newBook(t)

	if err := kafcli.Convert(context.Background(), book); err != nil {
		t.Fatalf("Convert 失败: %v", err)
	}
	if len(book.SectionList) != 2 {
		t.Errorf("章节数 = %d, 期望 2", len(book.SectionList))
	}
	info, err := os.Stat(book.Out + ".epub")
	if err != nil {
		t.Fatalf("epub 未生成: %v", err)
	}
	if info.Size() == 0 {
		t.Error("epub 为空文件")
	}
}

// 库调用方拿得到这个错误才能区分"空书"和"读失败"。
func TestConvertEmptyFileReturnsExportedError(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "空.txt")
	if err := os.WriteFile(src, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	book, err := kafcli.NewSimpleBook(src)
	if err != nil {
		t.Fatal(err)
	}
	book.Cover = "none"
	book.Out = filepath.Join(dir, "out")
	book.Format = "epub"

	if err := kafcli.Convert(context.Background(), book); !errors.Is(err, kafcli.ErrNothingParsed) {
		t.Fatalf("期望导出的 ErrNothingParsed, 实际: %v", err)
	}
}

func TestConvertRejectsNonTxt(t *testing.T) {
	book := newBook(t)
	book.Filename = filepath.Join(filepath.Dir(book.Filename), "book.pdf")

	err := kafcli.Convert(context.Background(), book)
	if !errors.Is(err, kafcli.ErrNotTxtFile) {
		t.Fatalf("期望 ErrNotTxtFile, 实际: %v", err)
	}
}

func TestConvertRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := kafcli.Convert(ctx, newBook(t)); !errors.Is(err, context.Canceled) {
		t.Fatalf("已取消时应返回 context.Canceled, 实际: %v", err)
	}
}

// Preview 只做校验和解析,不允许产生任何产物文件。
func TestPreviewWritesNothing(t *testing.T) {
	book := newBook(t)

	sections, err := kafcli.Preview(context.Background(), book)
	if err != nil {
		t.Fatalf("Preview 失败: %v", err)
	}
	if len(sections) != 2 {
		t.Errorf("章节数 = %d, 期望 2", len(sections))
	}
	if _, err := os.Stat(book.Out + ".epub"); !os.IsNotExist(err) {
		t.Errorf("Preview 不应生成文件, 实际存在: %v", err)
	}
}

// 自行填充 SectionList 后可以直接 Build,这是门面文档承诺的用法。
func TestBuildWithHandcraftedSections(t *testing.T) {
	book := newBook(t)
	book.SectionList = []kafcli.Section{
		{Title: "第一章 手工", Content: "<p class=\"content\">手工正文</p>"},
	}
	kafcli.SetDefault(book)

	if err := kafcli.Build(context.Background(), book); err != nil {
		t.Fatalf("Build 失败: %v", err)
	}
	if _, err := os.Stat(book.Out + ".epub"); err != nil {
		t.Errorf("epub 未生成: %v", err)
	}
}

// Check 与 Parse 拆开后也要能单独调用。
func TestCheckThenParseStepwise(t *testing.T) {
	ctx := context.Background()
	book := newBook(t)

	if err := kafcli.Check(ctx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if book.Out == "" || book.Lang == "" {
		t.Errorf("Check 之后应补齐默认值: out=%q lang=%q", book.Out, book.Lang)
	}
	if err := kafcli.Parse(ctx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	if len(book.SectionList) != 2 {
		t.Errorf("章节数 = %d, 期望 2", len(book.SectionList))
	}
}
