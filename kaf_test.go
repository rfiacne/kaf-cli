package kafcli_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	kafcli "github.com/ystyle/kaf-cli"
)

// 端到端钉住两条产物契约(都是阅读器和校验器真正在乎的):
//  1. epub 里每个 XML 部件都必须是合法 XML。裸 & 会让严格解析器直接拒绝文件。
//  2. 目录里的章节文本解码后必须等于原标题。标题被预先转义过、epub 库再生成目录时
//     转一次,目录里就会出现 "A &amp; B" 这种显示乱码。
func TestEpubPartsAreWellFormedAndTitlesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "特殊符号书.txt")
	content := strings.Join([]string{
		"第一章 A & B <完>",
		"正文里有 AT&T 和 Q&A。",
		"第二章 普通章节",
		"普通正文。",
		"",
	}, "\n")
	if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	book, err := kafcli.NewSimpleBook(src)
	if err != nil {
		t.Fatal(err)
	}
	book.Cover = "none"
	book.Out = filepath.Join(dir, "out")
	book.Format = "epub"
	if cerr := kafcli.Convert(context.Background(), book); cerr != nil {
		t.Fatal(cerr)
	}

	f, err := os.Open(book.Out + ".epub")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(f, stat.Size())
	if err != nil {
		t.Fatal(err)
	}

	var tocTexts []string
	checked := 0
	for _, entry := range zr.File {
		lower := strings.ToLower(entry.Name)
		if !strings.HasSuffix(lower, ".xhtml") && !strings.HasSuffix(lower, ".opf") && !strings.HasSuffix(lower, ".ncx") {
			continue
		}
		rc, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, rerr := io.ReadAll(rc)
		if cerr := rc.Close(); cerr != nil {
			t.Error(cerr)
		}
		if rerr != nil {
			t.Fatal(rerr)
		}
		checked++

		// encoding/xml 会拒绝裸 &("invalid character entity"),
		// 不需要另外自己扫字符。
		dec := xml.NewDecoder(bytes.NewReader(raw))
		inText := false
		for {
			tok, terr := dec.Token()
			if errors.Is(terr, io.EOF) {
				break
			}
			if terr != nil {
				t.Errorf("%s 不是合法 XML: %v", entry.Name, terr)
				break
			}
			switch el := tok.(type) {
			case xml.StartElement:
				inText = el.Name.Local == "text"
			case xml.EndElement:
				inText = false
			case xml.CharData:
				if inText && strings.TrimSpace(string(el)) != "" {
					tocTexts = append(tocTexts, string(el))
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("epub 里没找到任何 XML 部件, 测试没起作用")
	}

	const want = "第一章 A & B <完>"
	found := false
	for _, text := range tocTexts {
		if text == want {
			found = true
		}
		if strings.Contains(text, "&amp;") || strings.Contains(text, "&lt;") {
			t.Errorf("目录文本被二次转义, 阅读器里会显示乱码: %q", text)
		}
	}
	if !found {
		t.Errorf("目录里没找到原标题 %q, 实际目录项: %v", want, tocTexts)
	}
}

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
