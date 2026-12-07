package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/model"
)

func TestOutputPathPrefersEpub(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	for _, name := range []string{base + ".epub", base + ".azw3", base + ".mobi"} {
		if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := outputPaths(&model.Book{Out: base})
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.Abs(base + ".epub"); got[0] != want {
		t.Errorf("主产物 = %q, 期望 %q", got[0], want)
	}
	if len(got) != 3 {
		t.Errorf("全部产物应一并报出, 实际 %d 个: %v", len(got), got)
	}
}

func TestOutputPathFallsBackToOtherFormats(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	if err := os.WriteFile(base+".azw3", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := outputPaths(&model.Book{Out: base})
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := filepath.Abs(base + ".azw3"); got[0] != want {
		t.Errorf("主产物 = %q, 期望 %q", got[0], want)
	}
}

// 回归测试:azw3 章节数超过阈值时会拆卷,根本没有 out.azw3 这个文件。
// 只找 out.azw3 会把一次成功的转换报成"没有产出任何文件"。
func TestOutputPathsIncludesAzw3Chunks(t *testing.T) {
	base := filepath.Join(t.TempDir(), "书")
	for _, i := range []int{1, 2} {
		name := fmt.Sprintf("%s_%d.azw3", base, i)
		if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	book := &model.Book{Out: base}
	// 超过两个分卷阈值,对应 out_1.azw3 和 out_2.azw3。
	for i := 0; i < converter.Azw3ChunksSize*2-1; i++ {
		book.SectionList = append(book.SectionList, model.Section{Title: "章节"})
	}

	got, err := outputPaths(book)
	if err != nil {
		t.Fatalf("拆卷产物必须被找到: %v", err)
	}
	want1, _ := filepath.Abs(base + "_1.azw3")
	want2, _ := filepath.Abs(base + "_2.azw3")
	if len(got) != 2 || got[0] != want1 || got[1] != want2 {
		t.Errorf("分卷 = %v, 期望 [%s %s] 按序号排列", got, want1, want2)
	}

	// 拆卷时结果文本要把全部卷列出,否则剩下的卷对用户隐身的。
	summary := summarizeProducts("书名", got, nil)
	if !strings.Contains(summary, "2 个文件") || !strings.Contains(summary, want2) {
		t.Errorf("摘要应列出全部产物: %q", summary)
	}
}

func TestSummarizeProductsSingleFileIsJustBookname(t *testing.T) {
	if got := summarizeProducts("书名", []string{"/x/书.epub"}, nil); got != "书名" {
		t.Errorf("单产物摘要 = %q, 期望就是书名", got)
	}
}

// 封面降级这类提示必须随结果一起告知,否则用户会以为封面真生成了。
func TestSummarizeProductsAppendsWarnings(t *testing.T) {
	got := summarizeProducts("书名", []string{"/x/书.epub"}, []string{"在线封面生成失败(x),已改用无封面继续转换"})
	if !strings.Contains(got, "书名") || !strings.Contains(got, "封面") {
		t.Errorf("摘要应同时包含书名和提示: %q", got)
	}
}

// 转换没产出任何文件时必须报错,而不是返回一个不存在的路径给客户端。
func TestOutputPathNoOutput(t *testing.T) {
	base := filepath.Join(t.TempDir(), "book")
	_, err := outputPaths(&model.Book{Out: base})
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
