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

	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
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

// Check 校验配置、从文件名提取书名作者、处理封面并编译正则。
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
