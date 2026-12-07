package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Go 不支持在 _test.go 里使用 cgo(cmd/go 直接拒绝编译),所以 cgo 边界层只能用
// 真实产物来验证:按宿主链接的方式把动态库编出来,确认两个导出函数真的进了公共 ABI。
//
// 这一步不是多余的:go build ./... 只能保证包能编译,而 //export 注释丢一行、
// cgo preamble 被改坏、导出符号没进头文件,都只有编真实产物才看得见。
func TestSharedLibraryExportsAPI(t *testing.T) {
	if testing.Short() {
		t.Skip("需要完整编译 c-shared 产物, -short 时跳过")
	}

	out := filepath.Join(t.TempDir(), "kaf-cli."+sharedExt())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	build := exec.CommandContext(ctx, "go", "build", "-buildmode=c-shared", "-o", out, ".")
	if bs, err := build.CombinedOutput(); err != nil {
		t.Fatalf("c-shared 构建失败: %v\n%s", err, bs)
	}

	headerPath := strings.TrimSuffix(out, filepath.Ext(out)) + ".h"
	header, err := os.ReadFile(headerPath)
	if err != nil {
		t.Fatalf("读取生成头文件失败: %v", err)
	}
	// 宿主是按这个头文件调用的:符号没进去就是发布出去的库少了一个 API。
	for _, symbol := range []string{"KafConvert", "KafPreview"} {
		if !strings.Contains(string(header), symbol) {
			t.Errorf("导出符号 %s 没有出现在 %s 中", symbol, filepath.Base(headerPath))
		}
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("动态库产物缺失: %v", err)
	}
}

func sharedExt() string {
	switch runtime.GOOS {
	case "windows":
		return "dll"
	case "darwin":
		return "dylib"
	default:
		return "so"
	}
}
