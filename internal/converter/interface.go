// Package converter 把解析好的章节列表写成各种电子书格式。
//
// 所有转换器都不直接往 stdout 写进度:进度信息写到 book.Printer,
// 由命令行、mcp 和 cgo 调用方各自决定去向。
package converter

import (
	"context"
	"fmt"

	"github.com/ystyle/kaf-cli/internal/model"
)

// Converter 把一本书写成某种格式。
type Converter interface {
	// Build 写出文件并返回第一个致命错误;进度写到 book.Printer,
	// ctx 取消时应在下一个检查点尽快返回。
	Build(ctx context.Context, book model.Book) error
}

// checkCancel 供逐章节的长循环检查取消信号,取消时返回带上下文的错误。
func checkCancel(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("转换已取消: %w", ctx.Err())
	default:
		return nil
	}
}
