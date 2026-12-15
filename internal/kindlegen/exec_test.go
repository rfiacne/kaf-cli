package kindlegen

import (
	"bytes"
	"context"
	"runtime"
	"strings"
	"testing"
)

// successCommand 返回一条在两个平台上都肯定存在、且会打印标记的命令。
func successCommand(t *testing.T) (name string, args []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", "echo kaf-output-marker"}
	}
	return "/bin/echo", []string{"kaf-output-marker"}
}

// 回归测试:命令输出必须写到调用方注入的 writer。
// 之前写死 os.Stdout,在 stdio 型 mcp 服务里会把 JSON-RPC 协议流冲掉。
func TestRunWritesToInjectedWriter(t *testing.T) {
	var buf bytes.Buffer
	name, args := successCommand(t)
	if err := Run(context.Background(), &buf, name, args...); err != nil {
		t.Fatalf("命令执行失败: %v", err)
	}
	if !strings.Contains(buf.String(), "kaf-output-marker") {
		t.Errorf("输出没有进入注入的 writer, 实际: %q", buf.String())
	}
}

func TestRunMissingCommandReturnsError(t *testing.T) {
	var buf bytes.Buffer
	err := Run(context.Background(), &buf, "kaf-cli-不存在的命令-xyz")
	if err == nil {
		t.Fatal("命令不存在时必须返回错误")
	}
	if !strings.Contains(err.Error(), "kaf-cli-不存在的命令-xyz") {
		t.Errorf("错误信息应包含命令名: %v", err)
	}
}

// 取消的 context 必须让命令立即失败,而且错误能区分出是取消。
func TestRunCancelledContextReturnsError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var buf bytes.Buffer
	err := Run(ctx, &buf, "kaf-cli-不存在的命令-xyz")
	if err == nil {
		t.Fatal("context 已取消时必须返回错误")
	}
	if !strings.Contains(err.Error(), "取消") {
		t.Errorf("错误应说明是被取消,方便和工具报错区分: %v", err)
	}
}

func TestLookKindlegenDoesNotPanic(t *testing.T) {
	// 没装 kindlegen 的机器上必须安静地返回空字符串。
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("LookKindlegen panic: %v", r)
		}
	}()
	_ = LookKindlegen()
}
