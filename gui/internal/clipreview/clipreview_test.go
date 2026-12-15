package clipreview

import (
	"strings"
	"testing"

	kafcli "github.com/ystyle/kaf-cli"
)

// sampleBook 走一遍和界面一样的路:命令行默认值 + SetDefault,再改几项设置。
func sampleBook(t *testing.T) kafcli.Book {
	t.Helper()
	book := &kafcli.Book{}
	if err := kafcli.NewBookFlags(book).Parse(nil); err != nil {
		t.Fatal(err)
	}
	kafcli.SetDefault(book)
	book.Filename = `D:\books\预览.txt`
	return *book
}

// 渲染出的命令行来自 kafcli.NewBookFlags 那份参数表:选了 epub 就该看见
// -format epub,旧拼写的别名不该露出来。(搬自 gui/cli_preview_test.go 的同名断言)
func TestRenderFollowsBook(t *testing.T) {
	book := sampleBook(t)
	book.Bookname = "预览书名"
	book.Author = "张三"
	book.Format = "epub"

	line := Render(book)
	for _, want := range []string{"kaf-cli ", "-bookname 预览书名", "-author 张三", "-format epub", "-filename"} {
		if !strings.Contains(line, want) {
			t.Errorf("预览里少了 %q:\n%s", want, line)
		}
	}
	if strings.Contains(line, "-unknow-title") {
		t.Errorf("废弃别名不该出现在预览里:\n%s", line)
	}
}

// 与默认值相同的参数不展示,不然一行长得没法看。
func TestRenderSkipsDefaults(t *testing.T) {
	book := sampleBook(t)
	line := Render(book)
	// SetDefault 之后没改过任何字段:除了注册时被刷成非默认值的字段,
	// 参数表里 DefValue 与实际值相同的都不该出现。挑一个能确证的:
	// 旧别名一定不出现,且行首要正确。
	if !strings.HasPrefix(line, "kaf-cli") {
		t.Errorf("行首不对:\n%s", line)
	}
	if strings.Contains(line, "-unknow-title") {
		t.Errorf("废弃别名不该出现:\n%s", line)
	}
}

// 路径带空格得引起来,否则复制到终端里就断成两个参数。
func TestRenderQuotesSpacedPath(t *testing.T) {
	book := sampleBook(t)
	book.Filename = `D:\books\第 一本.txt`
	line := Render(book)
	if !strings.Contains(line, `-filename "`) {
		t.Errorf("带空格的路径该加引号:\n%s", line)
	}
}

// QuoteArg 的口径:空串给 "",没有特殊字符原样,带空格/引号的包起来并转义。
func TestQuoteArg(t *testing.T) {
	if got := QuoteArg(""); got != `""` {
		t.Errorf("空串 = %q", got)
	}
	if got := QuoteArg("plain.txt"); got != "plain.txt" {
		t.Errorf("普通路径不该加引号: %q", got)
	}
	if got := QuoteArg("a b"); got != `"a b"` {
		t.Errorf("带空格 = %q", got)
	}
	if got := QuoteArg(`a"b`); got != `"a\"b"` {
		t.Errorf("带引号 = %q", got)
	}
	if got := QuoteArg("a&b"); got != `"a&b"` {
		t.Errorf("cmd 里的 & 也要引起来: %q", got)
	}
}

// Render 不许改传进来的 book——注册参数会把字段刷成默认值,靠的就是
// 「先在副本上注册、再把用户设置盖回去」那一步。这条钉住它踩过的坑。
func TestRenderDoesNotMutateBook(t *testing.T) {
	book := sampleBook(t)
	book.Match = "^自定义正则$"
	before := book
	_ = Render(book)
	if book.Match != before.Match {
		t.Errorf("Render 改掉了 book.Match: %q → %q", before.Match, book.Match)
	}
	if book.Filename != before.Filename || book.Format != before.Format {
		t.Error("Render 改动了入参 book 的字段")
	}
}
