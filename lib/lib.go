// Command lib 把 kaf-cli 以 cgo 导出的形式编成动态库供其他宿主调用。
//
// 构建方式:
//
//	go build -buildmode=c-shared -o kaf-cli.so ./lib
//
// 导出函数见 KafConvert 和 KafPreview。
package main

import "C"
import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	kafcli "github.com/ystyle/kaf-cli"
	"github.com/ystyle/kaf-cli/internal/analytics"
	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
)

var (
	secret      string
	measurement string
	// version 由构建时 ldflags 注入,未注入时退回库里的版本号。
	version = kafcli.Version
)

// KafConvert 转换一本书。params 是 model.Book 的 JSON。
// 返回 0 表示成功,非 0 是各阶段的错误码:
// 1=参数错误、2=参数校验失败、3=解析失败、4=转换失败。
//
// 转换过程中的进度信息会被丢弃:cgo 宿主进程的 stdout 不属于本库。
//
//export KafConvert
func KafConvert(params *C.char) int64 {
	return convertBook(C.GoString(params))
}

// convertBook 是 KafConvert 的实体,进出都是 Go 类型。
// 下面两个导出函数刻意只留一行:Go 不允许在 _test.go 里用 cgo,
// 边界层无法直接用单测覆盖,所以把可测逻辑全部下沉到这里,
// 导出层则由 TestSharedLibraryExportsAPI 编真实动态库验证符号进了 ABI。
func convertBook(params string) int64 {
	var book model.Book
	if err := json.Unmarshal([]byte(params), &book); err != nil {
		return 1
	}
	book.Printer = progress.Nop()
	// cgo 入参里没有取消通道可用,只能用根 context。
	ctx := context.Background()
	if err := core.Check(ctx, &book, version); err != nil {
		return 2
	}
	if err := analytics.Analytics(ctx, version, secret, measurement, book.Format); err != nil {
		// 上报失败不影响转换,只在宿主的标准错误上留一行提示。
		fmt.Fprintf(os.Stderr, "kaf: 数据上报失败,已忽略: %v\n", err)
	}
	if err := core.Parse(ctx, &book); err != nil {
		return 3
	}
	conv := converter.Dispatcher{
		Book: &book,
	}
	if err := conv.Convert(ctx); err != nil {
		return 4
	}
	return 0
}

// KafPreview 解析并返回章节列表的 JSON;出错时返回以 ERROR: 开头的文本。
//
// 返回的字符串由 C.CString 分配,调用方用完后必须 free。
//
//export KafPreview
func KafPreview(params *C.char) *C.char {
	return C.CString(previewBook(C.GoString(params)))
}

// previewBook 是 KafPreview 的实体,返回 Go 字符串。
func previewBook(params string) string {
	var bookArg model.Book
	if err := json.Unmarshal([]byte(params), &bookArg); err != nil {
		return fmt.Sprintf("ERROR: 参数错误, %s", err.Error())
	}
	bookArg.Printer = progress.Nop()
	// 同上:cgo 入口没有取消信号。
	ctx := context.Background()
	if err := core.Check(ctx, &bookArg, version); err != nil {
		return fmt.Sprintf("ERROR: 参数错误, %s", err.Error())
	}
	if err := core.Parse(ctx, &bookArg); err != nil {
		return fmt.Sprintf("ERROR: 解析错误, %s", err.Error())
	}
	bs, err := json.Marshal(bookArg.SectionList)
	if err != nil {
		return fmt.Sprintf("ERROR: 序列化章节失败, %s", err.Error())
	}
	return string(bs)
}

func main() {
}
