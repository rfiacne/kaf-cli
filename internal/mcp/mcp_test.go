package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/model"
)

func TestOutputPathPrefersEpub(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	for _, name := range []string{base + ".epub", base + ".azw3", base + ".mobi"} {
		if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := outputPath(&model.Book{Out: base})
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.Abs(base + ".epub"); got != want {
		t.Errorf("outputPath = %q, 期望 %q", got, want)
	}
}

func TestOutputPathFallsBackToOtherFormats(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	if err := os.WriteFile(base+".azw3", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := outputPath(&model.Book{Out: base})
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.Abs(base + ".azw3"); got != want {
		t.Errorf("outputPath = %q, 期望 %q", got, want)
	}
}

// 转换没产出任何文件时必须报错,而不是返回一个不存在的路径给客户端。
func TestOutputPathNoOutput(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	_, err := outputPath(&model.Book{Out: base})
	if err == nil {
		t.Fatal("没有产物时应返回错误")
	}
	if !strings.Contains(err.Error(), "没有产出") {
		t.Errorf("错误信息不够明确: %v", err)
	}
}

// 回归测试:InitLogger 以前直接 panic,现在最多返回一个"日志降级"错误。
func TestInitLoggerNeverPanics(t *testing.T) {
	// 把用户目录指到临时目录,避免测试往真实家目录写日志。
	// 日志文件会被 logger 持有句柄,Windows 下删不掉,所以只能忽略清理错误
	// (不用 t.TempDir,否则收尾的强制删除会让测试失败)。
	home, err := os.MkdirTemp("", "kaf-home")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(home) }()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	for _, value := range []string{"", "true", "false"} {
		t.Run("LOGGER="+value, func(t *testing.T) {
			t.Setenv("LOGGER", value)
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("InitLogger panic: %v", r)
				}
			}()
			if err := InitLogger(); err != nil {
				t.Logf("日志降级(可接受): %v", err)
			}
		})
	}
}
