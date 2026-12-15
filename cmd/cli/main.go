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
	"github.com/ystyle/kaf-cli/internal/analytics"
	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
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
	fs := kafcli.NewBookFlags(book)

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
