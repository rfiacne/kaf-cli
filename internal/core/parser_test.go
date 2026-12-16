package core

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"

	"github.com/ystyle/kaf-cli/internal/model"
)

// writeBook 写一个临时 txt 并返回一本可以直接解析的书。
// 不设置 Printer,解析过程保持静默。
func writeBook(t *testing.T, content []byte) *model.Book {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.txt")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return &model.Book{
		Filename:         path,
		Max:              35,
		UnknownTitle:     "正文",
		VolumeMatch:      model.VolumeMatch,
		ExclusionPattern: model.DefaultExclusion,
	}
}

func parseContent(t *testing.T, content string) []model.Section {
	t.Helper()
	book := writeBook(t, []byte(content))
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if err := Parse(testCtx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	return book.SectionList
}

// 空文件、纯空白文件不能算转换成功:用户指错文件时最需要的是立刻失败并说清原因,
// 而不是一本 2 KB 的、写着"转换完成!"的空电子书。
func TestParseFailsWhenNothingReadable(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"空文件", ""},
		{"只有空白字符", "   \n\t\n   \n"},
		{"只有换行", "\n\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			book := writeBook(t, []byte(tc.body))
			if err := Check(testCtx, book, "test"); err != nil {
				t.Fatalf("Check 失败: %v", err)
			}
			err := Parse(testCtx, book)
			if err == nil {
				t.Fatalf("应报错, 实际解析出 %d 节: %+v", len(book.SectionList), book.SectionList)
			}
			if !errors.Is(err, ErrNothingParsed) {
				t.Errorf("错误应包 ErrNothingParsed 供调用方判断, 实际: %v", err)
			}
			// 错误信息要能告诉用户下一步做什么。
			if !strings.Contains(err.Error(), "-match") {
				t.Errorf("错误信息应提示 -match 这个出路, 实际: %v", err)
			}
		})
	}
}

// 反向边界:只有标题、正文为空的清单式文件确实有结构,不能误杀。
func TestParseAcceptsTitleOnlyBook(t *testing.T) {
	sections := parseContent(t, "第一章 起\n第二章 走\n第三章 结\n")
	if len(sections) != 3 {
		t.Fatalf("章节数 = %d, 期望 3: %+v", len(sections), titles(sections))
	}
}

// 标题必须保持原文:它同时是 epub 目录(nav.xhtml/toc.ncx/package.opf)的文本来源,
// 那些部件由生成方再转义一次,解析阶段提前转义会在目录里显示成 &lt; 这种乱码。
// 转义应该发生在各自拼接 HTML 的地方,而不是存在模型里。
func TestParseKeepsTitleRaw(t *testing.T) {
	sections := parseContent(t, "第一章 A & B <完>\n正文\n第二章 普通\n正文\n")
	if len(sections) != 2 {
		t.Fatalf("章节数 = %d, 期望 2", len(sections))
	}
	if sections[0].Title != "第一章 A & B <完>" {
		t.Errorf("标题应保持原文, 实际 %q", sections[0].Title)
	}
	// 正文仍要走白名单转义,不然 <完> 会破坏 XHTML。
	if !strings.Contains(sections[0].Content, "正文") {
		t.Errorf("正文丢失: %q", sections[0].Content)
	}
}

func TestParseChapters(t *testing.T) {
	sections := parseContent(t, "第一章 起\n正文A\n第二章 走\n正文B\n")
	if len(sections) != 2 {
		t.Fatalf("章节数 = %d, 期望 2: %+v", len(sections), titles(sections))
	}
	if sections[0].Title != "第一章 起" || sections[1].Title != "第二章 走" {
		t.Errorf("章节标题 = %v", titles(sections))
	}
	if !strings.Contains(sections[0].Content, "正文A") {
		t.Errorf("第一章内容缺少正文: %q", sections[0].Content)
	}
	if strings.Contains(sections[0].Content, "正文B") {
		t.Errorf("第一章串入了第二章内容: %q", sections[0].Content)
	}
}

func TestParseVolumesGroupChapters(t *testing.T) {
	sections := parseContent(t, strings.Join([]string{
		"第一卷 起点", "第一章 a", "内容1",
		"第二卷 终点", "第二章 b", "内容2",
	}, "\n"))

	if len(sections) != 2 {
		t.Fatalf("卷数 = %d, 期望 2: %+v", len(sections), titles(sections))
	}
	if sections[0].Title != "第一卷 起点" || sections[1].Title != "第二卷 终点" {
		t.Fatalf("卷标题 = %v", titles(sections))
	}
	for i, volume := range sections {
		if len(volume.Sections) != 1 {
			t.Fatalf("第%d卷子章节数 = %d, 期望 1", i+1, len(volume.Sections))
		}
	}
	if got := sections[0].Sections[0].Title; got != "第一章 a" {
		t.Errorf("第一卷子章节 = %q, 期望 第一章 a", got)
	}
	if total := model.SectionCount(sections); total != 4 {
		t.Errorf("SectionCount = %d, 期望 4", total)
	}
}

func TestParseVolumeMatchFalseDisablesGrouping(t *testing.T) {
	book := writeBook(t, []byte("第一卷 起点\n第一章 a\n内容\n"))
	book.VolumeMatch = "false"
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if err := Parse(testCtx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	if len(book.SectionList) != 2 {
		t.Errorf("禁用卷识别后应为扁平章节, 实际 %d 个: %+v", len(book.SectionList), titles(book.SectionList))
	}
}

func TestParseWithoutChapterMarkerUsesUnknownTitle(t *testing.T) {
	sections := parseContent(t, "这里没有任何章节标题\n只有一段正文\n")
	if len(sections) != 1 {
		t.Fatalf("章节数 = %d, 期望 1", len(sections))
	}
	if sections[0].Title != "正文" {
		t.Errorf("标题 = %q, 期望使用 UnknownTitle(正文)", sections[0].Title)
	}
}

// 旧行为是空文件静默解析出 0 节然背后来一本空书;
// 现在 Parse 直接报错。这里同时钉住它不会凭空造出一个空章节。
func TestParseEmptyFileFailsWithoutInventingSection(t *testing.T) {
	book := writeBook(t, nil)
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if err := Parse(testCtx, book); !errors.Is(err, ErrNothingParsed) {
		t.Fatalf("空文件应报 ErrNothingParsed, 实际: %v", err)
	}
	if len(book.SectionList) != 0 {
		t.Errorf("失败时不应留下造出来的章节: %+v", titles(book.SectionList))
	}
}

func TestParseStripsUtf8BOM(t *testing.T) {
	// 带 BOM 时第一行仍然要能识别成章节标题。
	sections := parseContent(t, "\ufeff第一章 起\n正文A\n第二章 走\n正文B\n")
	if len(sections) != 2 {
		t.Fatalf("章节数 = %d, 期望 2: %+v", len(sections), titles(sections))
	}
	if sections[0].Title != "第一章 起" {
		t.Errorf("首章标题 = %q, BOM 未被剥掉", sections[0].Title)
	}
}

func TestParseGB18030(t *testing.T) {
	src := "第一章 起\n正文A\n第二章 走\n正文B\n"
	encoded, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	book := writeBook(t, encoded)
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if err := Parse(testCtx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	if len(book.SectionList) != 2 {
		t.Fatalf("章节数 = %d, 期望 2: %+v", len(book.SectionList), titles(book.SectionList))
	}
	if !strings.Contains(book.SectionList[0].Content, "正文A") {
		t.Errorf("GB18030 正文解码有误: %q", book.SectionList[0].Content)
	}
}

func TestParseExclusionPatternKeepsLineAsContent(t *testing.T) {
	sections := parseContent(t, "第一章 起\n正文\n第三部门 说明\n收尾\n")
	if len(sections) != 1 {
		t.Fatalf("章节数 = %d, 期望 1: %+v", len(sections), titles(sections))
	}
	if !strings.Contains(sections[0].Content, "第三部门 说明") {
		t.Errorf("被排除的行应留在正文里: %q", sections[0].Content)
	}
}

func TestParseTitleLongerThanMaxIsContent(t *testing.T) {
	long := strings.Repeat("长", 40)
	sections := parseContent(t, long+"\n正文\n")
	if len(sections) != 1 {
		t.Fatalf("章节数 = %d, 期望 1", len(sections))
	}
	if sections[0].Title != "正文" {
		t.Errorf("超长行不应被当标题: %q", sections[0].Title)
	}
}

// 超过读缓冲的超长正文行要能跨多次 ReadSlice 拼接完整,且仍按长度上限排除出标题。
func TestParseLongLineAcrossBuffer(t *testing.T) {
	long := strings.Repeat("长", readBufferSize)
	sections := parseContent(t, "第一章 起\n"+long+"\n正文\n")
	if len(sections) != 1 {
		t.Fatalf("章节数 = %d, 期望 1", len(sections))
	}
	if sections[0].Title != "第一章 起" {
		t.Errorf("超长行不应被当标题: %q", sections[0].Title)
	}
	if !strings.Contains(sections[0].Content, long) {
		t.Errorf("超长正文行被截断: 实际长度 %d, 期望包含 %d 字节", len(sections[0].Content), len(long))
	}
}

// Max 是无符号字段,`-max 18446744073709551615` 这类值能被 flag 直接接受。
// 直接写 int(book.Max) 会绕成负数,所有行都过不了标题长度检查,整本书被当成一章。
// 这里钉住:超出 int 范围的 Max 按「不限长」处理,章节照常识别。
func TestParseMaxOverflowKeepsDetectingTitles(t *testing.T) {
	book := writeBook(t, []byte("第一章 起\n正文A\n第二章 走\n正文B\n"))
	book.Max = math.MaxUint
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if err := Parse(testCtx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	if len(book.SectionList) != 2 {
		t.Fatalf("章节数 = %d, 期望 2: %+v", len(book.SectionList), titles(book.SectionList))
	}
}

func TestParseMissingFileReturnsErrorNotPanic(t *testing.T) {
	book := &model.Book{
		Filename:     filepath.Join(t.TempDir(), "没有这个文件.txt"),
		Max:          35,
		UnknownTitle: "正文",
		VolumeMatch:  model.VolumeMatch,
		Match:        model.DefaultMatchTips,
	}
	if err := Parse(testCtx, book); err == nil {
		t.Fatal("文件不存在时必须返回错误")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("应保留底层错误便于 errors.Is: %v", err)
	}
}

func TestParseNilBook(t *testing.T) {
	if err := Parse(testCtx, nil); err == nil {
		t.Fatal("book 为 nil 时必须返回错误,不能 panic")
	}
}

// 已取消的 context 必须让解析在检查点退出,而不是一直跑到结束。
func TestParseRespectsCancellation(t *testing.T) {
	var sb strings.Builder
	for i := 1; i <= 600; i++ {
		fmt.Fprintf(&sb, "第%d章 章节\n正文%d\n", i, i)
	}
	book := writeBook(t, []byte(sb.String()))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Parse(ctx, book)
	if err == nil {
		t.Fatal("context 已取消时必须返回错误")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("错误应能被 errors.Is(err, context.Canceled) 识别: %v", err)
	}
	if len(book.SectionList) != 0 {
		t.Errorf("取消后不应留下部分结果: %d 个章节", len(book.SectionList))
	}
}

func TestParseTipsAddsTutorialAtBothEnds(t *testing.T) {
	book := writeBook(t, []byte("第一章 起\n正文\n"))
	book.Tips = true
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if err := Parse(testCtx, book); err != nil {
		t.Fatalf("Parse 失败: %v", err)
	}
	if len(book.SectionList) != 3 {
		t.Fatalf("章节数 = %d, 期望 3(教程 + 正文 + 教程)", len(book.SectionList))
	}
	if book.SectionList[0].Title != "制作说明" || book.SectionList[2].Title != "制作说明" {
		t.Errorf("教程章节位置不对: %+v", titles(book.SectionList))
	}
}

func TestSanitizeHTMLTags(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"无标签原样返回", "普通正文", "普通正文"},
		{"白名单标签保留", `前<b>粗</b>后`, `前<b>粗</b>后`},
		{"白名单自闭合写法保留", `<br/>换行`, `<br/>换行`},
		{"非白名单标签转义", `<script>alert(1)</script>`, "&lt;script&gt;alert(1)&lt;/script&gt;"},
		{"裸尖括号转义", "a < b > c", "a &lt; b &gt; c"},
		// epub 内部是 XHTML(XML):裸 & 会让严格解析器拒绝整个文件。
		// 小说里 Q&A、AT&T 很常见,而且这类行常常一个 < 都没有,很容易漏。
		{"裸 and 转义", "Q&A", "Q&amp;A"},
		{"多个裸 and", "AT&T 与 Q&A", "AT&amp;T 与 Q&amp;A"},
		{"已有实体不二次转义", "A &amp; B", "A &amp; B"},
		{"数字实体保留", "A&#39;B", "A&#39;B"},
		{"十六进制实体保留", "A&#x27;B", "A&#x27;B"},
		{"不完整实体要转义", "A&amp", "A&amp;amp"},
		{"与白名单标签混合", "<b>Q&A</b>", "<b>Q&amp;A</b>"},
		// 回归:标签转义产出的 &lt; 不能再被转成 &amp;lt;。
		{"转义产物不被二次转义", "a < b", "a &lt; b"},
		{"混合场景", `<b>粗</b><script>x</script>`, `<b>粗</b>&lt;script&gt;x&lt;/script&gt;`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizeHTMLTags(tt.input); got != tt.want {
				t.Errorf("sanitizeHTMLTags(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

// encodeWith 用指定编码器把文本变成文件字节。
func encodeWith(t *testing.T, enc *encoding.Encoder, s string) []byte {
	t.Helper()
	bs, err := enc.Bytes([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

// Encoding 是指定而非探测:用户明确说了编码就不要再去猜。
// 指定错了不会报错,行为与「正则没匹配上」一致(整本落成一个未知标题章节);
// 这里断言的是指定确实生效:同样的字节,换个指定结果就不同。
func TestParseHonoursForcedEncoding(t *testing.T) {
	src := "第一章 起\n正文A\n第二章 走\n正文B\n"
	gb18030 := encodeWith(t, simplifiedchinese.GB18030.NewEncoder(), src)
	gbk := encodeWith(t, simplifiedchinese.GBK.NewEncoder(), src)
	big5 := encodeWith(t, traditionalchinese.Big5.NewEncoder(), src)

	tests := []struct {
		name     string
		file     []byte
		encoding string
		want     int // 期望章节数
	}{
		{"留空自动探测 gb18030", gb18030, "", 2},
		{"指定 gb18030", gb18030, "gb18030", 2},
		{"指定 gbk", gbk, "gbk", 2},
		{"big5 文件指定 big5", big5, "big5", 2},
		// 指定成 utf-8 后不再探测,gbk 字节原样透传:标题匹配不上,整本落成一个章节
		{"强行指定 utf-8", gbk, "utf-8", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := writeBook(t, tt.file)
			book.Encoding = tt.encoding
			if err := Check(testCtx, book, "test"); err != nil {
				t.Fatalf("Check 失败: %v", err)
			}
			if err := Parse(testCtx, book); err != nil {
				t.Fatalf("Parse 失败: %v", err)
			}
			if len(book.SectionList) != tt.want {
				t.Fatalf("章节数 = %d, 期望 %d: %v", len(book.SectionList), tt.want, titles(book.SectionList))
			}
			if tt.want == 2 && !strings.Contains(book.SectionList[0].Content, "正文A") {
				t.Errorf("正文解码有误: %q", book.SectionList[0].Content)
			}
		})
	}
}

// Check 就应当拒掉认不出的编码名:handleCover 可能要走网络请求,
// 不该为一个拼错的参数先跑一次网络。Parse 单独调用时也要能拦住。
func TestCheckRejectsUnknownEncodingName(t *testing.T) {
	book := writeBook(t, []byte("第一章 起\n正文\n"))
	book.Encoding = "gb-18030"
	err := Check(testCtx, book, "test")
	if err == nil || !strings.Contains(err.Error(), "不支持的文本编码") {
		t.Fatalf("Check 应拦住拼错的编码名, 实际: %v", err)
	}

	skipCheck := writeBook(t, []byte("第一章 起\n正文\n"))
	skipCheck.Encoding = "gb-18030"
	err = Parse(testCtx, skipCheck)
	if err == nil || !strings.Contains(err.Error(), "不支持的文本编码") {
		t.Fatalf("Parse 应拦住拼错的编码名, 实际: %v", err)
	}
}

func titles(sections []model.Section) []string {
	list := make([]string, 0, len(sections))
	for _, s := range sections {
		list = append(list, s.Title)
	}
	return list
}
