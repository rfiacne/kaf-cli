package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTXT 在临时目录放一个 txt,返回绝对路径。
func writeTXT(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	body := "第一章 开端\n\n正文一段。\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// BookOf 的字段映射:界面字面量 → 命令行取值,书名去空格、空书名回退文件名。
func TestBookOfFieldMapping(t *testing.T) {
	path := writeTXT(t, "第一本.txt")
	v := Values{
		Bookname: "  trimmed  ", Author: " 张三 ",
		Lang: LangZhTW, Encoding: EncGB180,
		Epub: false, Azw3: true, Mobi: true,
	}
	book, ok := v.BookOf(path)
	if !ok {
		t.Fatal("BookOf 说这本不能转")
	}
	if book.Bookname != "trimmed" {
		t.Errorf("Bookname = %q,想要去掉首尾空格", book.Bookname)
	}
	if book.Author != "张三" {
		t.Errorf("Author = %q", book.Author)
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
	if book.Filename != path {
		t.Errorf("Filename = %q,想要 %q", book.Filename, path)
	}

	// 空书名回退到文件名(去扩展名)。
	v.Bookname = "   "
	book, _ = v.BookOf(path)
	if book.Bookname != "第一本" {
		t.Errorf("空书名 = %q,想要「第一本」", book.Bookname)
	}
}

// 路径为空或者文件没了(入队后被删)都必须 ok=false,界面据此标失败。
func TestBookOfMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "没了.txt")
	if _, ok := (Values{}).BookOf(missing); ok {
		t.Error("文件不存在却返回 ok=true")
	}
	// path 为空是「默认设置」页那份容器,允许没有 txt。
	if _, ok := Base(""); !ok {
		t.Error("空 path 的容器应该拿得到默认值")
	}
}

// 章节规则留空沿用默认,勾选项照盖——与命令行「不传 -match」一致。
func TestBookOfRules(t *testing.T) {
	path := writeTXT(t, "规则.txt")
	v := InitialValues(path)
	if v.Match == "" {
		t.Fatal("InitialValues 没把默认正则灌进来,这条测试没有意义")
	}
	base, _ := v.BookOf(path)
	if base.Match == "" {
		t.Error("SetDefault 之后 Match 不该为空")
	}
	v.Match = `^第\d+章`
	v.Exclude = `^警告：`
	v.Tips = false
	book, ok := v.BookOf(path)
	if !ok {
		t.Fatal("BookOf 说这本不能转")
	}
	if book.Match != `^第\d+章` || book.ExclusionPattern != `^警告：` {
		t.Errorf("改过的正则没盖上: %q / %q", book.Match, book.ExclusionPattern)
	}
	if book.Tips {
		t.Error("Tips=false 没盖上")
	}
	if book.VolumeMatch != base.VolumeMatch {
		t.Errorf("没改的 VolMatch 不该动: %q vs %q", book.VolumeMatch, base.VolumeMatch)
	}
}

// 封面:本地图片优先;「随机」是 -1;行高/标题字号留空就是不传,不退回默认。
func TestBookOfDesign(t *testing.T) {
	path := writeTXT(t, "排版.txt")
	v := InitialValues(path)
	v.CoverFile = `C:\pics\cover.png`
	v.Cover = CoverOrly
	book, ok := v.BookOf(path)
	if !ok {
		t.Fatal("BookOf 说这本不能转")
	}
	if book.Cover != `C:\pics\cover.png` {
		t.Errorf("选了本地封面却得到 %q", book.Cover)
	}
	v.CoverFile = ""
	book, _ = v.BookOf(path)
	if book.Cover == `C:\pics\cover.png` {
		t.Error("清空本地封面后该换回下拉选项")
	}
	v.OrlyIdx = OrlyRandom
	book, _ = v.BookOf(path)
	if book.CoverOrlyIdx != -1 {
		t.Errorf("随机封面编号 = %d,想要 -1", book.CoverOrlyIdx)
	}
	v.Indent = "4"
	v.LineHeight = " 1.8 "
	book, _ = v.BookOf(path)
	if book.Indent != 4 {
		t.Errorf("Indent = %d,想要 4", book.Indent)
	}
	if book.LineHeight != "1.8" {
		t.Errorf("LineHeight = %q,想要去掉首尾空格", book.LineHeight)
	}
	v.LineHeight = ""
	book, _ = v.BookOf(path)
	if book.LineHeight != "" {
		t.Errorf("留空的行高 = %q,想要空串(不传该参数)", book.LineHeight)
	}
}

// InitialValues 在文件不存在时停在界面初值,与搬走前 newQueueItem 的分支一致。
func TestInitialValuesMissingFile(t *testing.T) {
	v := InitialValues(filepath.Join(t.TempDir(), "没了.txt"))
	if v.Lang != LangZh || v.Encoding != EncAuto || !v.Epub || v.Azw3 || v.Mobi {
		t.Errorf("语种/编码/格式初值不对: %+v", v)
	}
	if v.Align != "center" || v.Indent != "2" || v.Bottom != "1em" {
		t.Errorf("排版初值不对: %+v", v)
	}
	if v.Cover != CoverAuto || v.OrlyIdx != OrlyRandom {
		t.Errorf("封面初值不对: %+v", v)
	}
	if !v.Tips {
		t.Error("Tips 初值想要 true")
	}
	if v.Match != "" {
		t.Errorf("文件没了 Match 该停在初值(空),得到 %q", v.Match)
	}
}

// outPath 给的是绝对路径口径:目录为空只给书名,书名为空兜底 "book"。
func TestOutPath(t *testing.T) {
	if got := outPath(`D:\out`, "书名"); got != filepath.Join(`D:\out`, "书名") {
		t.Errorf("outPath = %q", got)
	}
	if got := outPath("", "书名"); got != "书名" {
		t.Errorf("空目录 = %q,想要只有书名", got)
	}
	if got := outPath("", "   "); got != "book" {
		t.Errorf("空书名 = %q,想要 book", got)
	}
}
