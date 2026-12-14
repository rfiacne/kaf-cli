// Package kafcli 把 txt 小说文本转换成 epub/azw3/mobi 电子书。
//
// 完整流程用 Convert;需要自定义中间步骤时按 Check → Parse → Build 依次调用。
// 进度输出通过 Book.Printer 注入(见 internal/progress),未设置时保持静默 ——
// 本库不会自己往 stdout 写内容。
//
// 所有入口都接收 context.Context:解析大书、拉取在线封面、调用 kindlegen
// 都可能耗时较久,取消 ctx 即可在下一个检查点安全退出。
//
// 本分支对库调用方的破坏性变更(命令行、kaf-mcp、cgo 导出均不受影响):
//   - 各入口新增 context.Context 首个参数,原来无 ctx 的调用需要传入 context
//   - Book.UnknowTitle 改名为 Book.UnknownTitle(拼写修正)。结构体字段做不了别名,
//     这一项只能破坏兼容;命令行与 mcp 参数已保留旧名作为别名
//   - Book 新增 Warnings []string(非破坏性,但自定义了该结构体的调用方会看到新字段)
package kafcli

import (
	"context"
	"flag"
	"io"

	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// Version 是本工具的版本号,发布构建时通过
// -ldflags "-X github.com/ystyle/kaf-cli.Version=v1.2.3" 注入。
var Version = "dev"

// ErrNotTxtFile 表示输入不是 .txt 文件。
// 内部包外部无法导入,这里转出来供调用方用 errors.Is 判断。
var ErrNotTxtFile = model.ErrNotTxtFile

// ErrNothingParsed 表示文件里既没识别到章节标题也没读到正文。
// 与"读文件失败"区分开:前者要换文件或改 -match,后者要查路径和权限。
var ErrNothingParsed = core.ErrNothingParsed

// Book 是一本待转换的书。
type Book = model.Book

// Section 是一个章节或卷。
type Section = model.Section

// NewSimpleBook 用文件名构造一本使用默认配置的书。
var NewSimpleBook = model.NewBookSimple

// SetDefault 为未设置的字段填入默认值。
func SetDefault(book *Book) {
	model.SetDefault(book)
}

// NewPrinter 构造一个把进度写到 w 的进度输出器,赋给 Book.Printer。
//
// internal/progress 对外不可导入,库调用方(图形界面、kaf-mcp)只能从这里拿到
// Printer;传 io.Discard 即为静默。
func NewPrinter(w io.Writer) *progress.Printer {
	return progress.New(w)
}

// NewBookFlags 返回与 Book 字段绑定的全部命令行参数。
//
// 命令行与图形界面共用这一份定义:参数名、默认值、环境变量默认值只在一处维护,
// 界面才能把用户的设置原样拼成等价命令行。
// 每次调用都新建 FlagSet 而不是复用 flag.CommandLine,
// 帮助信息才能重复打印而不触发 flag 重复注册。
func NewBookFlags(book *Book) *flag.FlagSet {
	fs := flag.NewFlagSet("kaf-cli", flag.ContinueOnError)
	fs.StringVar(&book.Filename, "filename", "", "txt 文件名")
	fs.StringVar(&book.Encoding, "encoding", "", "txt 编码: 留空自动探测。可填 utf-8、gb18030、gbk、big5 等常见编码名")
	fs.StringVar(&book.Bookname, "bookname", "", "书名: 默认自动识别(正文开头优先,识别不到用文件名)")
	fs.StringVar(&book.Author, "author", "YSTYLE", "作者")
	fs.StringVar(&book.Match, "match", "", "匹配标题的正则表达式, 不写可以自动识别, 如果没生成章节就参考教程。例: -match 第.{1,8}章 表示第和章字之间可以有1-8个任意文字")
	fs.StringVar(&book.VolumeMatch, "volume-match", model.VolumeMatch, "卷匹配规则,设置为false可以禁用卷识别")
	fs.StringVar(&book.ExclusionPattern, "exclude", model.DefaultExclusion, "排除无效章节/卷的正则表达式")
	fs.StringVar(&book.UnknownTitle, "unknown-title", "章节正文", "未知章节默认名称")
	// 旧拼写保留为别名:脚本和 Agent Skill 里已经写了 -unknow-title,不能突然失效。
	fs.StringVar(&book.UnknownTitle, "unknow-title", "章节正文", "已废弃:请改用 -unknown-title,两者等价")
	fs.StringVar(&book.Cover, "cover", "cover.png", "封面: 本地图片路径(jpg、png)、none(不使用封面)、orly(联网生成 O'Reilly 风格封面)。指定的图片不存在时自动不使用封面")
	fs.StringVar(&book.CoverOrlyColor, "cover-orly-color", "", "orly封面的主题色, 可以为1-16和hex格式的颜色代码, 不填时随机")
	fs.IntVar(&book.CoverOrlyIdx, "cover-orly-idx", -1, "orly封面的动物, 可以为0-41, 不填时随机, 具体图案可以查看: https://orly.nanmu.me")
	fs.UintVar(&book.Max, "max", 35, "标题最大字数")
	fs.UintVar(&book.Indent, "indent", 2, "段落缩进字数")
	fs.StringVar(&book.Align, "align", utils.GetEnv("KAF_CLI_ALIGN", "center"), "标题对齐方式: left、center、right。环境变量KAF_CLI_ALIGN可修改默认值")
	fs.StringVar(&book.Bottom, "bottom", "1em", "段落间距(单位可以为em、px)")
	fs.StringVar(&book.LineHeight, "line-height", "", "行高(用于设置行间距, 默认为1.5rem)")
	fs.StringVar(&book.TitleSize, "title-size", "", "章节标题字号, 单位rem, 不填时默认1.8")
	fs.StringVar(&book.Font, "font", "", "嵌入字体, 之后epub的正文都将使用该字体")
	fs.StringVar(&book.Lang, "lang", utils.GetEnv("KAF_CLI_LANG", "zh"), "设置语言: en,de,fr,it,es,zh,ja,pt,ru,nl。环境变量KAF_CLI_LANG可修改默认值")
	fs.StringVar(&book.Format, "format", utils.GetEnv("KAF_CLI_FORMAT", "all"), "书籍格式: all、epub、mobi、azw3, 可以用逗号组合(如 epub,azw3)。环境变量KAF_CLI_FORMAT可修改默认值")
	fs.StringVar(&book.Out, "out", "", "输出文件名，不需要包含格式后缀")
	fs.BoolVar(&book.Tips, "tips", true, "添加本软件教程")
	fs.BoolVar(&book.SeparateChapterNumber, "separate-chapter-number", false, "是否分离章节序号和标题样式（序号单独一行显示）")
	fs.StringVar(&book.CustomCSS, "custom-css", "", "自定义 CSS 内容, 原样追加到默认样式之后")
	fs.StringVar(&book.CustomCSSFile, "custom-css-file", "", "自定义 CSS 文件路径, 优先级高于 -custom-css")
	return fs
}

// BookMeta 是书名/作者自动识别的结果:字段为空表示那一项没识别出来。
// TitleSource/AuthorSource 逐字段标明来源("正文"、"文件名",空串=该字段未识别到);
// 没有整体来源字段,避免「只认到作者」时被误读为书名也来自正文。
type BookMeta = core.BookMeta

// DetectBookMeta 从 txt 正文开头识别书名和作者,识别不出的字段再回退文件名补齐。
// 只读文件开头约 64KB,不修改 book 的任何字段;GUI 的「从内容重新识别」用的就是它。
func DetectBookMeta(book *Book) BookMeta {
	return core.DetectBookMeta(book)
}

// Check 校验配置、识别书名作者(正文优先、文件名回退)、处理封面并编译正则。
// 在线封面是一次网络请求,受 ctx 控制。
func Check(ctx context.Context, book *Book, version string) error {
	return core.Check(ctx, book, version)
}

// Parse 读取 txt 文件、识别编码并切分章节,结果写入 book.SectionList。
func Parse(ctx context.Context, book *Book) error {
	return core.Parse(ctx, book)
}

// Build 根据已解析的内容生成 epub/azw3/mobi 文件。
// 调用前必须已经调用 Check 和 Parse(或自行填充 SectionList)。
func Build(ctx context.Context, book *Book) error {
	conv := converter.Dispatcher{Book: book}
	return conv.Convert(ctx)
}

// Convert 走完 Check → Parse → Build 全流程。
func Convert(ctx context.Context, book *Book) error {
	if err := core.Check(ctx, book, Version); err != nil {
		return err
	}
	if err := core.Parse(ctx, book); err != nil {
		return err
	}
	return Build(ctx, book)
}

// Preview 走完 Check → Parse 并返回章节列表,不生成任何文件。
func Preview(ctx context.Context, book *Book) ([]Section, error) {
	if err := core.Check(ctx, book, Version); err != nil {
		return nil, err
	}
	if err := core.Parse(ctx, book); err != nil {
		return nil, err
	}
	return book.SectionList, nil
}
