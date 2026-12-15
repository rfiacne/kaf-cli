package kindlegen

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

// Run 执行外部命令,标准输出与标准错误都写到 out。
// 输出目标由调用方注入:命令行是 stdout,而 mcp 必须丢弃
// (stdio 传输的 stdout 承载 JSON-RPC 帧)。
// ctx 取消或超时时会直接干掉子进程(kindlegen 质望时很实用)。
func Run(ctx context.Context, out io.Writer, command string, args ...string) error {
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		// 取消造成的失败单独包装,调用方能区分"用户中断"和"工具报错"。
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("执行 %s 被取消: %w", command, ctxErr)
		}
		return fmt.Errorf("执行 %s 失败: %w", command, err)
	}
	return nil
}
