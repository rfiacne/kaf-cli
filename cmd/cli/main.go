// Command cli 是 kaf-cli 的命令行入口。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"time"

	kafcli "github.com/ystyle/kaf-cli"
	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
	"github.com/ystyle/kaf-cli/internal/utils"
	"github.com/ystyle/kaf-cli/pkg/analytics"
)

// secret 和 measurement 用于埋点上报,发布构建时用 ldflags 注入。
// 两者任一为空时不会发起任何网络请求。
var (
	secret      string
	measurement string
)

// 退出码约定: 0 成功, 1 表示参数错误或转换失败, 2 表示读取/解析 txt 失败,
// 130 表示被用户 Ctrl-C 中断(沿用 shell 的 128+SIGINT 惯例)。
const (
	exitOK        = 0
	exitUsage     = 1
	exitParseFile = 2
	exitInterrupt = 130
)

// newBookFlags 构造一个全新的参数集合。
// 每次新建 FlagSet 而不是复用 flag.CommandLine,帮助信息才能重复打印
// 而不触发 flag 重复注册。
func newBookFlags(book *model.Book) *flag.FlagSet {
	fs := flag.NewFlagSet("kaf-cli", flag.ContinueOnError)
	fs.StringVar(&book.Filename, "filename", "", "txt 文件名")
	fs.StringVar(&book.Bookname, "bookname", "", "书名: 默认为txt文件名")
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
	fs.StringVar(&book.Format, "format", utils.GetEnv("KAF_CLI_FORMAT", "all"), "书籍格式: all、epub、mobi、azw3。环境变量KAF_CLI_FORMAT可修改默认值")
	fs.StringVar(&book.Out, "out", "", "输出文件名，不需要包含格式后缀")
	fs.BoolVar(&book.Tips, "tips", true, "添加本软件教程")
	fs.BoolVar(&book.SeparateChapterNumber, "separate-chapter-number", false, "是否分离章节序号和标题样式（序号单独一行显示）")
	fs.StringVar(&book.CustomCSS, "custom-css", "", "自定义 CSS 内容, 原样追加到默认样式之后")
	fs.StringVar(&book.CustomCSSFile, "custom-css-file", "", "自定义 CSS 文件路径, 优先级高于 -custom-css")
	return fs
}

// usagePause 是 Windows 下双击运行后usage 信息的停留时间,
// 否则窗口一闪而过,用户看不到错误。测试里会置 0。
var usagePause = 10 * time.Second

// printUsage 打印错误原因、版本信息和全部参数。
func printUsage(fs *flag.FlagSet, reason string) {
	if reason != "" {
		fmt.Printf("错误: %s\n", reason)
	}
	fmt.Printf("软件版本: \t%s\n", kafcli.Version)
	fmt.Println("简洁模式: \t把文件拖放到kaf-cli上")
	fmt.Println("命令行简单模式: kaf-cli ebook.txt")
	fmt.Println("\n以下为kaf-cli的全部参数")
	if fs != nil {
		fs.PrintDefaults()
	}
	// 只在交互式终端里停留:输出被重定向、管道或跑在 CI 里时,
	// 白等十秒只会让调用方觉得卡住。
	if runtime.GOOS == "windows" && usagePause > 0 && isInteractiveTerminal() {
		time.Sleep(usagePause)
	}
}

// isInteractiveTerminal 判断标准输出是不是终端(字符设备)。
func isInteractiveTerminal() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// main 只负责把 run 的返回码交给 os.Exit:
// 退出码集中在 run 里用 return 表达,信号注册的清理 defer 才能正常运行。
func main() {
	os.Exit(run(os.Args[1:]))
}

// run 跑完整个命令行流程并返回退出码。参数由调用方传入,
// 这样参数解析和退出码这些历史上出过 bug 的行为可以被测试覆盖。
func run(args []string) int {
	// go-epub 通过标准库 log 输出内部细节(写到 stderr),对使用者没有意义。
	// 在程序入口统一关闭,不去库代码里修改全局 logger。
	log.SetOutput(io.Discard)

	book, err := model.NewBookSimple("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %s\n", err)
		return exitUsage
	}
	book.Printer = progress.New(os.Stdout)
	// 非致命提示(封面服务不可用等)统一在退出前打到 stderr,
	// 不管从哪个 return 出去都不会漏。
	defer func() {
		for _, w := range book.Warnings {
			fmt.Fprintf(os.Stderr, "提示: %s\n", w)
		}
	}()
	fs := newBookFlags(book)

	// Ctrl-C 取消整条转换链路:解析、在线封面请求、kindlegen 子进程都会停下。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Go 的 flag 包遇到第一个非参数项就停止解析,而拖拽或直接传文件时
	// 文件名往往就在最前面(kaf-cli ebook.txt -format epub),
	// 这里先把开头的文件名取出来,再解析剩下的参数。
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		book.Filename = args[0]
		args = args[1:]
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		// flag 自己已经打印过错误和用法。
		return exitUsage
	}
	if book.Filename == "" && fs.NArg() > 0 {
		book.Filename = fs.Arg(0)
	}

	if book.Filename == "" {
		printUsage(fs, "文件名不能为空")
		return exitUsage
	}

	if err := core.Check(ctx, book, kafcli.Version); err != nil {
		if errors.Is(err, model.ErrNotTxtFile) {
			// 拖到了非 txt 文件上,不需要刷屏打印全部参数。
			fmt.Fprintf(os.Stderr, "错误: %s\n", err)
			return exitUsage
		}
		printUsage(fs, err.Error())
		return exitUsage
	}

	// 埋点只是旁路统计,用 WithoutCancel:用户 Ctrl-C 后不应该再卡住退出,
	// 但也不因为主链路取消而丢掉这一条统计(内部自带超时)。
	if err := analytics.Analytics(context.WithoutCancel(ctx), kafcli.Version, secret, measurement, book.Format); err != nil {
		fmt.Fprintf(os.Stderr, "提示: 数据上报失败,已忽略: %v\n", err)
	}
	if err := book.WriteInfo(os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %s\n", err)
		return exitUsage
	}

	if err := core.Parse(ctx, book); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %s\n", err)
		if errors.Is(err, context.Canceled) {
			return exitInterrupt
		}
		return exitParseFile
	}

	conv := converter.Dispatcher{Book: book}
	if err := conv.Convert(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %s\n", err)
		if errors.Is(err, context.Canceled) {
			return exitInterrupt
		}
		return exitUsage
	}
	return exitOK
}
