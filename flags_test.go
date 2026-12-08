package kafcli_test

import (
	"bytes"
	"flag"
	"slices"
	"sort"
	"strings"
	"testing"

	kafcli "github.com/ystyle/kaf-cli"
)

// 命令行与 GUI 共用这一份参数定义,因此参数名清单是一份对外契约:
// GUI 的"命令预览"要按字段名拼命令行,名字错了不会报错,只会静默用默认值。
// 新增/改名字时这里的期望列表要一起改,并且 README、mcp 参数说明也要同步。
func TestNewBookFlagsNameList(t *testing.T) {
	fs := kafcli.NewBookFlags(&kafcli.Book{})

	var names []string
	fs.VisitAll(func(f *flag.Flag) { names = append(names, f.Name) })
	sort.Strings(names)

	want := []string{
		"align", "author", "bookname", "bottom", "cover", "cover-orly-color",
		"cover-orly-idx", "custom-css", "custom-css-file", "encoding", "exclude",
		"filename", "font", "format", "indent", "lang", "line-height", "match",
		"max", "out", "separate-chapter-number", "tips", "title-size",
		"unknow-title", "unknown-title", "volume-match",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("参数名清单变了\n实际: %v\n期望: %v", names, want)
	}
}

// 旧拼写 -unknow-title 是脚本和 Agent Skill 里的既有写法,必须继续可用。
func TestNewBookFlagsKeepsDeprecatedAlias(t *testing.T) {
	book := &kafcli.Book{}
	fs := kafcli.NewBookFlags(book)
	if err := fs.Parse([]string{"-unknow-title", "正文"}); err != nil {
		t.Fatal(err)
	}
	if book.UnknownTitle != "正文" {
		t.Fatalf("-unknow-title 应写入 UnknownTitle, 实际 %q", book.UnknownTitle)
	}
}

func TestNewBookFlagsParsesEncoding(t *testing.T) {
	book := &kafcli.Book{}
	fs := kafcli.NewBookFlags(book)
	if err := fs.Parse([]string{"-encoding", "gbk"}); err != nil {
		t.Fatal(err)
	}
	if book.Encoding != "gbk" {
		t.Fatalf("-encoding 应写入 Encoding, 实际 %q", book.Encoding)
	}
}

// 进度输出目标是调用方注入的:GUI 要把进度写进界面而不是 stdout。
func TestNewPrinterWritesToGivenWriter(t *testing.T) {
	var buf bytes.Buffer
	printer := kafcli.NewPrinter(&buf)
	printer.Println("解析中")
	printer.Printf("%s-%d", "章节", 1)
	out := buf.String()
	if !strings.Contains(out, "解析中") || !strings.Contains(out, "章节-1") {
		t.Fatalf("进度没有写到指定 writer: %q", out)
	}
}
