// Package progress 提供人类可读的转换进度输出。
//
// 库代码不直接写 stdout:输出目标由调用方注入。命令行传入 os.Stdout,
// kaf-mcp 传入丢弃(stdio 传输的 stdout 承载 JSON-RPC 帧,写进去会破坏协议),
// 测试和 cgo 调用方同样传入丢弃。零值和 nil 都是安全的。
package progress

import (
	"fmt"
	"io"
)

// Printer 把进度信息写到一个 io.Writer。
type Printer struct {
	w io.Writer
}

// New 返回写入 w 的 Printer。w 为 nil 时等价于 Nop。
func New(w io.Writer) *Printer {
	return &Printer{w: w}
}

// Nop 返回丢弃全部输出的 Printer。
func Nop() *Printer {
	return &Printer{}
}

// Printf 输出一行信息。format 会经过 fmt.Fprintf 处理,
// 因此不能包含裸的 % 字符。
//
// 写入错误故意忽略:进度输出尽力而为,不能因为输出管道关闭就中断转换。
//
//nolint:errcheck // 进度输出不可操作,真正的产物错误由转换流程自己报
func (p *Printer) Printf(format string, args ...any) {
	if p == nil || p.w == nil {
		return
	}
	fmt.Fprintf(p.w, format+"\n", args...)
}

// Println 输出一行信息,行为同 fmt.Println。写入错误同 Printf 一样忽略。
//
//nolint:errcheck // 进度输出不可操作,真正的产物错误由转换流程自己报
func (p *Printer) Println(args ...any) {
	if p == nil || p.w == nil {
		return
	}
	fmt.Fprintln(p.w, args...)
}

// Raw 返回直接写入底层输出的 io.Writer,用于把外部命令的原样输出接过去。
// 未设置输出目标时返回 io.Discard。
func (p *Printer) Raw() io.Writer {
	if p == nil || p.w == nil {
		return io.Discard
	}
	return p.w
}
