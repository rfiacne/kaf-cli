// Package model 定义一本书的转换配置与解析结果。
package model

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/text/encoding"
)

// ErrNotTxtFile 表示输入文件不是 .txt。调用方应使用 errors.Is 判断,
// 不要比较错误文本。
var ErrNotTxtFile = errors.New("不是txt文件")

// 默认的章节/卷/排除正则,以及书末附加的制作说明。
const (
	// VolumeMatch 默认卷标题正则。
	VolumeMatch = "^第[0-9一二三四五六七八九十零〇百千两 ]+[卷部]"
	// DefaultMatchTips 是未指定 -match 时使用的章节标题正则。
	DefaultMatchTips = "^第[0-9一二三四五六七八九十零〇百千两 ]+[章回节集幕卷部]|^[Ss]ection.{1,20}$|^[Cc]hapter.{1,20}$|^[Pp]age.{1,20}$|^\\d{1,4}$|^\\d+、$|^引子$|^楔子$|^章节目录|^章节|^序章|^最终章 \\w{1,20}$|^番外\\d?\\w{0,20}|^完本感言.{0,4}$"
	// DefaultExclusion 排除会被误判成章节的止文本。
	DefaultExclusion = "^第[0-9一二三四五六七八九十零〇百千两 ]+(部门|部队|部属|部分|部件|部落|部.*：$)"
	// DefaultCoverFile 是默认封面文件名。它找不到时静默跳过(拖拽模式下很常见),
	// 而用户显式指定的封面找不到时要提示。
	DefaultCoverFile = "cover.png"
	// Tutorial 是 -tips 开启时追到书末的说明文字。
	Tutorial = `本书由kaf-cli生成: <br/>
制作教程: <a href='https://ystyle.top/2019-12-31/txt-converto-epub-and-mobi/'>https://ystyle.top/2019-12-31/txt-converto-epub-and-mobi</a>
`
)

// NewBookSimple 用文件名构造一本使用默认配置的书。
//
// 保留 error 返回值以兼容已有调用方,当前实现不会失败。
//
//nolint:unparam // 已对外导出的 API,修改返回值会破坏调用方
func NewBookSimple(filename string) (*Book, error) {
	book := Book{
		Filename: filename,
	}
	SetDefault(&book)
	return &book, nil
}

// Book 是一本待转换的书:输入文件、输出选项和解析中间结果。
type Book struct {
	Filename              string    // 目录
	Bookname              string    // 书名
	Author                string    // 作者
	SectionList           []Section // 章节
	Match                 string    // 正则
	VolumeMatch           string    // 卷匹配规则
	ExclusionPattern      string    // 用户自定义的排除规则（正则）
	Max                   uint      // 标题最大字数
	Indent                uint      // 段落缩进字段
	Align                 string    // 标题对齐方式
	UnknownTitle          string    // 未知章节名称
	Cover                 string    // 封面图片
	CoverOrlyColor        string    // 生成封面图片的颜色
	CoverOrlyIdx          int       // 生成封面图片的动物
	Font                  string    // 嵌入字体
	Bottom                string    // 段落间距
	LineHeight            string    // 行高
	TitleSize             string    // 章节标题字号(单位 rem,留空使用默认值)
	Tips                  bool      // 是否添加教程文本
	Lang                  string    // 设置语言
	Out                   string    // 输出文件名
	Format                string    // 书籍格式
	Encoding              string    // txt 编码,留空自动探测;支持 utf-8 / gb18030 / gbk / big5 等常见标签
	SeparateChapterNumber bool      // 是否分离章节序号和标题样式
	CustomCSS             string    // 用户自定义 CSS 内容
	CustomCSSFile         string    // 用户自定义 CSS 文件路径,优先于 CustomCSS
	// Printer 是进度输出目标。库代码不直接写 stdout,由调用方注入:
	// 命令行使用 os.Stdout,mcp 与 cgo 调用方使用丢弃。nil 表示静默。
	//
	// 字段类型是 Printer 接口而不是 *progress.Printer,这样 model 不必依赖
	// progress 包:*progress.Printer 隐式满足接口,调用方照旧直接赋值。
	// 包内与转换代码统一通过 Progress() 取用,不必自己判 nil。
	Printer Printer
	// Decoder 是解析非 UTF-8 文本时使用的解码器,仅解析阶段内部使用。
	Decoder *encoding.Decoder
	// Reg 是章节标题的正则,由 Check 编译。
	Reg *regexp.Regexp
	// VolumeReg 是卷标题的正则,由 Check 编译。
	VolumeReg *regexp.Regexp
	// ExclusionReg 是排除无效标题的正则,由 Check 编译。
	ExclusionReg *regexp.Regexp
	// CoverTempDir 是 -cover orly 生成的封面所在临时目录,
	// 转换结束后由 Dispatcher 整体删除;用户自备封面时为空。
	CoverTempDir string
	// Warnings 是转换过程中的非致命提示,比如在线封面服务不可用已经跳过。
	// 不影响转换成败:调用方(命令行、mcp)自行决定怎么展示,
	// cgo 调用方没有输出通道可以直接忽略。
	Warnings []string
	Version  string
}

// Printer 是进度输出的输出面。方法集与 internal/progress.Printer 一致,
// *progress.Printer 隐式满足;model 处于依赖底层,不反向依赖 progress 包,
// 只声明自己需要什么。改动 progress.Printer 的方法签名会在这里编译报错,
// 属于预期内的提醒。
type Printer interface {
	Printf(format string, args ...any)
	Println(args ...any)
	Raw() io.Writer
}

// nopPrinter 静默丢弃全部进度输出,行为等同 nil *progress.Printer。
type nopPrinter struct{}

func (nopPrinter) Printf(string, ...any) {}
func (nopPrinter) Println(...any)        {}
func (nopPrinter) Raw() io.Writer        { return io.Discard }

// Progress 返回进度输出目标;Printer 未设置时返回静默实现,
// 调用方拿到的一定不是 nil,不需要自己判空。
func (book *Book) Progress() Printer {
	if book.Printer == nil {
		return nopPrinter{}
	}
	return book.Printer
}

// Print 向调用方注入的输出目标写进度信息;未设置 Printer 时静默。
func (book *Book) Print(args ...any) {
	book.Progress().Println(args...)
}

// WriteInfo 把当前转换配置写入 w。
//
// 中间的 Fprintf 不逐个检查:bufio 会记住第一个错误,统一由 Flush 返回。
//
//nolint:errcheck // bufio 聚合写入错误,由 Flush 一次性报出
func (book *Book) WriteInfo(w io.Writer) error {
	bw := bufio.NewWriter(w)
	fmt.Fprintf(bw, "转换信息:\n")
	fmt.Fprintf(bw, "软件版本:\t%s\n", book.Version)
	fmt.Fprintf(bw, "文件名:\t%s\n", book.Filename)
	fmt.Fprintf(bw, "书籍书名:\t%s\n", book.Bookname)
	fmt.Fprintf(bw, "书籍作者:\t%s\n", book.Author)
	if book.Cover != "" {
		fmt.Fprintf(bw, "书籍封面:\t%s\n", book.Cover)
	}
	fmt.Fprintf(bw, "书籍语言:\t%s\n", book.Lang)
	if book.Match == DefaultMatchTips {
		fmt.Fprintf(bw, "匹配条件:\t自动匹配\n")
	} else {
		fmt.Fprintf(bw, "匹配条件:\t%s\n", book.Match)
	}
	fmt.Fprintf(bw, "卷匹配条件:\t%s\n", book.VolumeMatch)
	fmt.Fprintf(bw, "转换格式:\t%s\n", book.Format)
	fmt.Fprintln(bw)
	return bw.Flush()
}

// Section 是一个章节或卷;卷的子章节放在 Sections 里。
type Section struct {
	Title    string
	Content  string
	Sections []Section
}

// SectionCount 统计章节总数,包含卷下挂的子章节。
func SectionCount(sections []Section) int {
	var count int
	for _, section := range sections {
		count += 1 + len(section.Sections)
	}
	return count
}

// SetDefault 为未设置的字段填入默认值。
func SetDefault(book *Book) {
	book.Match = defaultString(book.Match, DefaultMatchTips)
	book.VolumeMatch = defaultString(book.VolumeMatch, VolumeMatch)
	book.Author = defaultString(book.Author, "YSTYLE")
	book.UnknownTitle = defaultString(book.UnknownTitle, "章节正文")
	book.Max = defaultInt(book.Max, 35)
	book.Indent = defaultInt(book.Indent, 2)
	book.Align = defaultString(book.Align, getEnv("KAF_CLI_ALIGN", "center"))
	book.Cover = defaultString(book.Cover, DefaultCoverFile)
	// none 是"不用封面"的写法,在这里归一化成空:
	// 否则直接 SetDefault + Build 的调用方会把 "none" 当成图片文件名去读。
	if strings.EqualFold(book.Cover, "none") {
		book.Cover = ""
	}
	book.Bottom = defaultString(book.Bottom, "1em")
	book.Lang = defaultString(book.Lang, getEnv("KAF_CLI_LANG", "zh"))
	book.Format = defaultString(book.Format, getEnv("KAF_CLI_FORMAT", "all"))
	book.CoverOrlyIdx = defaultInt(book.CoverOrlyIdx, -1)
	book.ExclusionPattern = defaultString(book.ExclusionPattern, DefaultExclusion) // 默认排除规则
}
