package converter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/766b/mobi"

	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
)

// testCtx 是各个测试用的背景 context。
var testCtx = context.Background()

// 标题拼进 HTML 时必须转义:标题里的裸 & 会产出不合法的 XHTML,
// 严格解析器会直接拒绝整个章节文件,而宽容的阅读器照样打开,本地很容易看不见。
func TestEpubWrapTitleEscapesTitleForHTML(t *testing.T) {
	for _, separateNumber := range []bool{false, true} {
		got := NewEpubConverter().wrapTitle("第一章 Q&A <完>", "<p>正文</p>", separateNumber, false)
		if !strings.Contains(got, "Q&amp;A") || !strings.Contains(got, "&lt;完&gt;") {
			t.Errorf("separateNumber=%v 时标题未转义: %q", separateNumber, got)
		}
		if strings.Contains(got, "Q&A") || strings.Contains(got, "<完>") {
			t.Errorf("separateNumber=%v 时 HTML 里留下未转义字符: %q", separateNumber, got)
		}
	}
}

// 卷标题走的是另一条拼接分支,同样要转义。
func TestEpubWrapVolumeTitleEscapesTitle(t *testing.T) {
	got := NewEpubConverter().wrapTitle("第一卷 A & B", "", false, true)
	if !strings.Contains(got, "A &amp; B") {
		t.Errorf("卷标题未转义: %q", got)
	}
}

// azw3 自己拼标题标签,同样不能漏。
func TestAzw3WrapTitleEscapesTitleForHTML(t *testing.T) {
	got := wrapTitle("<h3>", "第一章 Q&A <完>", "<p>正文</p>")
	if !strings.Contains(got, "Q&amp;A") || !strings.Contains(got, "&lt;完&gt;") {
		t.Errorf("azw3 标题未转义: %q", got)
	}
	if strings.Contains(got, "Q&A") || strings.Contains(got, "<完>") {
		t.Errorf("azw3 HTML 里留下未转义字符: %q", got)
	}
}

// 第三方 mobi 库用 panic 代替返回错误,不收敛就会杀掉命令行或 mcp 服务进程。
// 真实写盘失败要撑满磁盘才能触发,不可复现,所以只测收敛机制本身。
func TestPanicToErrorTurnsPanicIntoError(t *testing.T) {
	if err := panicToError("空操作", func() {}); err != nil {
		t.Errorf("正常路径不该产生错误: %v", err)
	}

	err := panicToError("写入mobi失败", func() { panic("disk full") })
	if err == nil {
		t.Fatal("panic 必须变成 error")
	}
	if !strings.Contains(err.Error(), "写入mobi失败") || !strings.Contains(err.Error(), "disk full") {
		t.Errorf("错误应保留操作名和原始 panic 信息: %v", err)
	}
}

func TestFormatsToBuild(t *testing.T) {
	tests := []struct {
		format          string
		epub, mobi, azw bool
	}{
		// formatsToBuild 只回答"用户点名要了什么":mobi 不再顺带要 epub,
		// epub 要不要额外产出取决于有没有 kindlegen,那由 Convert 判断。
		{"epub", true, false, false},
		{"mobi", false, true, false},
		{"azw3", false, false, true},
		{"all", true, true, true},
		// 一个都认不出来时按 all 处理,与历史行为一致
		{"", true, true, true},
		{"pdf", true, true, true},
		// 逗号列表:只产出点名的格式
		{"epub,azw3", true, false, true},
		{"epub,mobi", true, true, false},
		{"mobi,azw3", false, true, true},
		// 空格和认不出的项不影响已点名的结果
		{" azw3 , epub ,pdf", true, false, true},
	}
	for _, tt := range tests {
		epub, mobi, azw := formatsToBuild(tt.format)
		if epub != tt.epub || mobi != tt.mobi || azw != tt.azw {
			t.Errorf("formatsToBuild(%q) = (%v,%v,%v), 期望 (%v,%v,%v)",
				tt.format, epub, mobi, azw, tt.epub, tt.mobi, tt.azw)
		}
	}
}

func TestParseChapterTitle(t *testing.T) {
	tests := []struct {
		title      string
		wantNumber string
		wantText   string
	}{
		{"第一章 初见", "第一章", "初见"},
		{"第12章 归途", "第12章", "归途"},
		{"1. 起点", "1.", "起点"},
		{"一、缘起", "一、", "缘起"},
		{"引子", "引子", ""},
		{"番外 后日谈", "番外", "后日谈"},
		// 没有序号时必须整体作为标题返回
		{"无序号标题", "", "无序号标题"},
		{"", "", ""},
	}
	for _, tt := range tests {
		number, text := parseChapterTitle(tt.title)
		if number != tt.wantNumber || text != tt.wantText {
			t.Errorf("parseChapterTitle(%q) = (%q,%q), 期望 (%q,%q)",
				tt.title, number, text, tt.wantNumber, tt.wantText)
		}
	}
}

func TestSectionSliceChunk(t *testing.T) {
	sections := make([]model.Section, 5)

	tests := []struct {
		name     string
		in       []model.Section
		size     int
		wantLen  int
		wantLast int
	}{
		{"整除", sections[:4], 2, 2, 2},
		{"有余数", sections, 2, 3, 1},
		{"size 大于长度", sections, 10, 1, 5},
		{"空列表", nil, 2, 1, 0},
		// size<=0 以前会让循环永不推进,死循环
		{"size 为 0", sections, 0, 1, 5},
		{"size 为负", sections, -1, 1, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SectionSliceChunk(tt.in, tt.size)
			if len(got) != tt.wantLen {
				t.Fatalf("块数 = %d, 期望 %d", len(got), tt.wantLen)
			}
			if len(got[len(got)-1]) != tt.wantLast {
				t.Errorf("最后一块大小 = %d, 期望 %d", len(got[len(got)-1]), tt.wantLast)
			}
			var total int
			for _, chunk := range got {
				total += len(chunk)
			}
			if total != len(tt.in) {
				t.Errorf("拆分后总数 = %d, 期望 %d", total, len(tt.in))
			}
		})
	}
}

func TestMobiOutputPath(t *testing.T) {
	if got := mobiOutputPath(filepath.Join("out", "book.epub")); got != filepath.Join("out", "book.mobi") {
		t.Errorf("mobiOutputPath = %q", got)
	}
}

// buildBook 构造一本只含两个章节、输出到临时目录的书。
// 只测 epub/azw3:mobi 依赖外部 kindlegen,机器之间不可比。
func buildBook(t *testing.T, format string) *model.Book {
	t.Helper()
	return &model.Book{
		Filename: "book.txt",
		Bookname: "测试书",
		Author:   "测试作者",
		Lang:     "zh",
		Align:    "center",
		Bottom:   "1em",
		Indent:   2,
		Max:      35,
		Format:   format,
		Out:      filepath.Join(t.TempDir(), "out"),
		Printer:  progress.Nop(),
		SectionList: []model.Section{
			{Title: "第一章 起", Content: "<p class=\"content\">正文A</p>"},
			{Title: "第二章 走", Content: "<p class=\"content\">正文B</p>"},
		},
	}
}

func TestEpubBuildWritesFile(t *testing.T) {
	book := buildBook(t, "epub")
	if err := NewEpubConverter().Build(testCtx, *book); err != nil {
		t.Fatalf("Build 失败: %v", err)
	}
	info, err := os.Stat(book.Out + ".epub")
	if err != nil {
		t.Fatalf("epub 未生成: %v", err)
	}
	if info.Size() == 0 {
		t.Error("epub 文件为空")
	}
}

func TestAzw3BuildWritesFile(t *testing.T) {
	book := buildBook(t, "azw3")
	if err := NewAzw3Converter().Build(testCtx, *book); err != nil {
		t.Fatalf("Build 失败: %v", err)
	}
	if _, err := os.Stat(book.Out + ".azw3"); err != nil {
		t.Fatalf("azw3 未生成: %v", err)
	}
}

// 回归测试:自定义 CSS 文件不存在时,错误必须一路返回,
// 不能静默产出一本没有样式的书。
func TestEpubBuildReportsMissingCustomCSS(t *testing.T) {
	book := buildBook(t, "epub")
	book.CustomCSSFile = filepath.Join(t.TempDir(), "没有这个文件.css")
	err := NewEpubConverter().Build(testCtx, *book)
	if err == nil {
		t.Fatal("CSS 文件缺失时 Build 必须返回错误")
	}
	if !strings.Contains(err.Error(), "CSS") {
		t.Errorf("错误信息应指明 CSS 问题: %v", err)
	}
}

// 回归测试:Dispatcher.Convert 曾经无论成败都返回 nil,
// 导致命令行退出码恒为 0、mcp 永远报成功。
func TestDispatcherReturnsBuildError(t *testing.T) {
	book := buildBook(t, "epub")
	// 输出目录不存在,写文件必然失败
	book.Out = filepath.Join(t.TempDir(), "没有这个目录", "out")
	d := Dispatcher{Book: book}
	err := d.Convert(testCtx)
	if err == nil {
		t.Fatal("转换失败时 Convert 必须返回非 nil")
	}
	if !strings.Contains(err.Error(), "epub") {
		t.Errorf("错误信息应指明失败的格式: %v", err)
	}
}

func TestDispatcherSuccessReturnsNil(t *testing.T) {
	book := buildBook(t, "epub")
	if err := (&Dispatcher{Book: book}).Convert(testCtx); err != nil {
		t.Fatalf("Convert 失败: %v", err)
	}
	if _, err := os.Stat(book.Out + ".epub"); err != nil {
		t.Errorf("epub 未生成: %v", err)
	}
}

func TestDispatcherNilBook(t *testing.T) {
	if err := (&Dispatcher{}).Convert(testCtx); err == nil {
		t.Fatal("Book 为 nil 时必须返回错误,不能 panic")
	}
}

// 已取消的 context 必须在写任何产物之前退出。
func TestDispatcherRespectsCancellation(t *testing.T) {
	book := buildBook(t, "epub")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := (&Dispatcher{Book: book}).Convert(ctx)
	if err == nil {
		t.Fatal("context 已取消时必须返回错误")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("错误应能被 errors.Is(err, context.Canceled) 识别: %v", err)
	}
	if _, statErr := os.Stat(book.Out + ".epub"); statErr == nil {
		t.Error("取消后不应留下 epub 产物")
	}
}

// 转换结束后必须删掉联网生成的封面临时目录。
func TestDispatcherCleansCoverTempDir(t *testing.T) {
	book := buildBook(t, "epub")
	dir, err := os.MkdirTemp("", "kaf-cover")
	if err != nil {
		t.Fatal(err)
	}
	book.CoverTempDir = dir

	if err := (&Dispatcher{Book: book}).Convert(testCtx); err != nil {
		t.Fatalf("Convert 失败: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("封面临时目录未清理: %v", err)
	}
	if book.CoverTempDir != "" {
		t.Errorf("CoverTempDir 应被置空, got %q", book.CoverTempDir)
	}
}

// 没装 kindlegen 时 Dispatcher 会退回第三方库生成 mobi,
// 直接测这条回退路径,避免它成为从没人跑过的死代码。
func TestMobiFallbackBuildWritesFile(t *testing.T) {
	book := buildBook(t, "mobi")
	if err := NewMobiConverter().Build(testCtx, *book); err != nil {
		t.Fatalf("mobi 回退生成失败: %v", err)
	}
	info, err := os.Stat(book.Out + ".mobi")
	if err != nil {
		t.Fatalf("mobi 未生成: %v", err)
	}
	if info.Size() == 0 {
		t.Error("mobi 为空文件")
	}
}

// 回归测试:找不到 kindlegen 时必须明确报错,而不是静默不产出 mobi。
func TestConvertToMobiWithoutKindlegen(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := ConvertToMobi(testCtx, filepath.Join(t.TempDir(), "book.epub"), "zh", progress.Nop())
	if err == nil {
		t.Fatal("未安装 kindlegen 时应返回错误")
	}
	if !strings.Contains(err.Error(), "kindlegen") {
		t.Errorf("错误信息应提到 kindlegen: %v", err)
	}
}

// 回归测试:第三方 mobi 库读不到封面文件时直接 panic,
// 必须被 recover 成 error。
func TestAddMobiCoverMissingFileBecomesError(t *testing.T) {
	// 用零值 writer,不碰真实文件;AddCover 一上来就读封面,
	// 读不到就 panic("Can not load file ...")。
	writer := &mobi.MobiWriter{}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("封面缺失不应 panic: %v", r)
		}
	}()
	if err := addMobiCover(writer, filepath.Join(t.TempDir(), "没有这张图.png")); err == nil {
		t.Error("封面缺失时应返回错误")
	}
}

// callLog 记录每种格式有没有真的被调起,以及各自返回什么错误。
type callLog struct {
	calls []string
}

func (l *callLog) record(name string) { l.calls = append(l.calls, name) }

func (l *callLog) called(name string) bool {
	for _, c := range l.calls {
		if c == name {
			return true
		}
	}
	return false
}

func (l *callLog) fn(name string, err error) func(context.Context, model.Book) error {
	return func(context.Context, model.Book) error {
		l.record(name)
		return err
	}
}

// 单个格式失败不能中断其余格式,而且每个失败都要出现在最终错误里。
// 这就是 README 里"至少一个格式转换失败 -> 退出码 1"的依据。
func TestDispatcherCollectsEveryFailureAndKeepsGoing(t *testing.T) {
	log := &callLog{}
	book := buildBook(t, "all")
	d := &Dispatcher{
		Book:          book,
		buildEpub:     log.fn("epub", errors.New("磁盘写不下")),
		buildAzw3:     log.fn("azw3", errors.New("封面坏了")),
		buildMobi:     log.fn("mobi", nil),
		lookKindlegen: func() string { return "" },
	}

	err := d.Convert(testCtx)
	if err == nil {
		t.Fatal("有格式失败时必须返回错误")
	}
	if !log.called("mobi") {
		t.Errorf("epub/azw3 失败后 mobi 仍应继续生成, 实际只调了 %v", log.calls)
	}
	msg := err.Error()
	for _, want := range []string{"生成epub失败", "磁盘写不下", "生成azw3失败", "封面坏了"} {
		if !strings.Contains(msg, want) {
			t.Errorf("聚合错误缺少 %q: %v", want, msg)
		}
	}
	if strings.Contains(msg, "mobi") {
		t.Errorf("成功的格式不该出现在错误里: %v", msg)
	}
}

// ctx 取消后不能再启动后续格式。epub 没有前置检查是因为它自己按章节检查取消,
// 真正要卡住的是排在它后面的 azw3 和 mobi。
func TestDispatcherStopsLaunchingFormatsAfterCancel(t *testing.T) {
	log := &callLog{}
	ctx, cancel := context.WithCancel(testCtx)
	cancel()

	book := buildBook(t, "all")
	d := &Dispatcher{
		Book:          book,
		buildEpub:     log.fn("epub", nil),
		buildAzw3:     log.fn("azw3", nil),
		buildMobi:     log.fn("mobi", nil),
		lookKindlegen: func() string { return "" },
	}

	if err := d.Convert(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("应返回取消错误, 实际 %v", err)
	}
	if log.called("azw3") || log.called("mobi") {
		t.Errorf("取消后仍启动了后续格式: %v", log.calls)
	}
}

// 有 kindlegen 时 mobi 由 epub 转换(质量最好),不该再由第三方库直接生成。
func TestDispatcherPrefersKindlegenForMobi(t *testing.T) {
	log := &callLog{}
	var gotEpub, gotLang string
	book := buildBook(t, "all")
	book.Lang = "zh"

	d := &Dispatcher{
		Book:          book,
		buildEpub:     log.fn("epub", nil),
		buildAzw3:     log.fn("azw3", nil),
		buildMobi:     log.fn("mobi", nil),
		lookKindlegen: func() string { return "/somewhere/kindlegen" },
		convertMobi: func(_ context.Context, epubPath, lang string, _ *progress.Printer) error {
			gotEpub, gotLang = epubPath, lang
			log.record("kindlegen")
			return nil
		},
	}

	if err := d.Convert(testCtx); err != nil {
		t.Fatal(err)
	}
	if log.called("mobi") {
		t.Error("有 kindlegen 时不应再由第三方库直接生成 mobi")
	}
	if gotEpub != book.Out+".epub" || gotLang != "zh" {
		t.Errorf("传给 kindlegen 的参数不对: %s %s", gotEpub, gotLang)
	}
}

// kindlegen 失败要如实报出去,不能只产 epub 就当成功。
func TestDispatcherReportsKindlegenFailure(t *testing.T) {
	log := &callLog{}
	book := buildBook(t, "mobi")
	d := &Dispatcher{
		Book:          book,
		buildEpub:     log.fn("epub", nil),
		lookKindlegen: func() string { return "/somewhere/kindlegen" },
		convertMobi: func(context.Context, string, string, *progress.Printer) error {
			return errors.New("kindlegen 退出码 1")
		},
	}

	err := d.Convert(testCtx)
	if err == nil || !strings.Contains(err.Error(), "kindlegen 退出码 1") {
		t.Errorf("kindlegen 失败应报错: %v", err)
	}
}

// 只要 mobi 且没 kindlegen 时不产 epub,直接走第三方库。
func TestDispatcherMobiWithoutKindlegenSkipsEpub(t *testing.T) {
	log := &callLog{}
	book := buildBook(t, "mobi")
	d := &Dispatcher{
		Book:          book,
		buildEpub:     log.fn("epub", nil),
		buildMobi:     log.fn("mobi", nil),
		lookKindlegen: func() string { return "" },
	}

	if err := d.Convert(testCtx); err != nil {
		t.Fatal(err)
	}
	if log.called("epub") {
		t.Error("没 kindlegen 的纯 mobi 转换不该先产 epub")
	}
	if !log.called("mobi") {
		t.Error("应由第三方库生成 mobi")
	}
}

// epub 要不要额外产出取决于有没有 kindlegen:kindlegen 是从 epub 转 mobi 的。
// 这条测试锁住"只产出点名的格式 + 该补的 epub 要补上"这组行为。
func TestDispatcherBuildsOnlyRequestedFormats(t *testing.T) {
	tests := []struct {
		name      string
		format    string
		kindlegen string
		want      []string
	}{
		{"mobi 配 kindlegen", "mobi", "/somewhere/kindlegen", []string{"epub", "kindlegen"}},
		{"mobi 无 kindlegen", "mobi", "", []string{"mobi"}},
		{"azw3+mobi 无 kindlegen", "azw3,mobi", "", []string{"azw3", "mobi"}},
		{"azw3+mobi 配 kindlegen", "azw3,mobi", "/somewhere/kindlegen", []string{"epub", "azw3", "kindlegen"}},
		// 没点 mobi 就不该碰 kindlegen
		{"epub+azw3", "epub,azw3", "", []string{"epub", "azw3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &callLog{}
			d := &Dispatcher{
				Book:          buildBook(t, tt.format),
				buildEpub:     log.fn("epub", nil),
				buildAzw3:     log.fn("azw3", nil),
				buildMobi:     log.fn("mobi", nil),
				lookKindlegen: func() string { return tt.kindlegen },
				convertMobi: func(context.Context, string, string, *progress.Printer) error {
					log.record("kindlegen")
					return nil
				},
			}
			if err := d.Convert(testCtx); err != nil {
				t.Fatal(err)
			}
			if len(log.calls) != len(tt.want) {
				t.Fatalf("产出 %v, 期望 %v", log.calls, tt.want)
			}
			for i, want := range tt.want {
				if log.calls[i] != want {
					t.Errorf("第 %d 个产出是 %q, 期望 %q (全部: %v)", i, log.calls[i], want, log.calls)
					break
				}
			}
		})
	}
}
