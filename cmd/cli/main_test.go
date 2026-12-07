package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/model"
)

// TestMain 关掉 usage 停留:双击运行才需要等用户看屏幕,测试里等 10 秒毫无意义。
func TestMain(m *testing.M) {
	usagePause = 0
	os.Exit(m.Run())
}

// pinEnv 清掉会影响参数默认值的环境变量,保证测试结果不依赖机器配置。
func pinEnv(t *testing.T) {
	t.Helper()
	t.Setenv("KAF_CLI_ALIGN", "")
	t.Setenv("KAF_CLI_LANG", "")
	t.Setenv("KAF_CLI_FORMAT", "")
	// 测试构建里 secret/measurement 是空值,埋点不会发请求;这里再显式关掉一道。
	t.Setenv("KAF_CLI_NO_TELEMETRY", "1")
}

// writeTxt 在临时目录写一本两章的小书。
func writeTxt(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "测试书.txt")
	content := strings.Join([]string{
		"第一章 起", "正文A", "第二章 走", "正文B", "",
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// 这些用例覆盖的是命令行参数解析与退出码,这两处历史上出过
// "参数被静默忽略" 和 "失败也返回 0" 的问题。

// 拼写修正后旧参数名必须继续可用:用户的命令、脚本和 Agent Skill 里已经写了旧名。
func TestUnknownTitleFlagAcceptsBothSpellings(t *testing.T) {
	for _, name := range []string{"-unknown-title", "-unknow-title"} {
		book, err := model.NewBookSimple("")
		if err != nil {
			t.Fatal(err)
		}
		fs := newBookFlags(book)
		if err := fs.Parse([]string{name, "自定义正文"}); err != nil {
			t.Fatalf("%s 解析失败: %v", name, err)
		}
		if book.UnknownTitle != "自定义正文" {
			t.Errorf("%s 没作用到 UnknownTitle, 实际 %q", name, book.UnknownTitle)
		}
	}
}

func TestRunMissingFilename(t *testing.T) {
	pinEnv(t)
	if code := run(nil); code != exitUsage {
		t.Errorf("文件名为空时退出码 = %d, 期望 %d", code, exitUsage)
	}
}

func TestRunRejectsNonTxtFile(t *testing.T) {
	pinEnv(t)
	pdf := filepath.Join(t.TempDir(), "book.pdf")
	if err := os.WriteFile(pdf, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"-filename", pdf}); code != exitUsage {
		t.Errorf("非 txt 文件退出码 = %d, 期望 %d", code, exitUsage)
	}
}

func TestRunMissingFileReturnsParseExitCode(t *testing.T) {
	pinEnv(t)
	code := run([]string{"-filename", filepath.Join(t.TempDir(), "没有这个文件.txt")})
	if code != exitParseFile {
		t.Errorf("文件不存在退出码 = %d, 期望 %d", code, exitParseFile)
	}
}

func TestRunInvalidRegexIsUsageError(t *testing.T) {
	pinEnv(t)
	code := run([]string{"-filename", writeTxt(t), "-match", "("})
	if code != exitUsage {
		t.Errorf("非法正则退出码 = %d, 期望 %d(不能 panic)", code, exitUsage)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	pinEnv(t)
	if code := run([]string{"-不存在的参数"}); code != exitUsage {
		t.Errorf("未知参数退出码 = %d, 期望 %d", code, exitUsage)
	}
}

func TestRunHelpExitsWithoutError(t *testing.T) {
	pinEnv(t)
	if code := run([]string{"-h"}); code != exitOK {
		t.Errorf("-h 退出码 = %d, 期望 %d", code, exitOK)
	}
}

// 回归测试: 文件名写在最前面时(kaf-cli 测试书.txt -format epub),
// flag 包会在第一个非参数项处停止解析,后面的参数曾经被静默丢弃。
func TestRunPositionalFilenameKeepsFollowingFlags(t *testing.T) {
	pinEnv(t)
	src := writeTxt(t)
	// 输出必须显式指定:不带 -out 时产物会落在进程当前目录,测试不该污染仓库。
	out := filepath.Join(filepath.Dir(src), "输出结果")

	if code := run([]string{src, "-format", "epub", "-out", out, "-cover", "none"}); code != exitOK {
		t.Fatalf("转换退出码 = %d, 期望 %d", code, exitOK)
	}
	if _, err := os.Stat(out + ".epub"); err != nil {
		t.Fatalf("epub 未生成: %v", err)
	}
	for _, ext := range []string{".azw3", ".mobi"} {
		if _, err := os.Stat(out + ext); err == nil {
			t.Errorf("位置参数后面的 -format 没生效,多产出了 %s", ext)
		}
	}
}

// 回归测试: 转换失败必须反映到退出码上,不能只打一行日志就返回 0。
func TestRunConversionFailureIsNonZero(t *testing.T) {
	pinEnv(t)
	missingCSS := filepath.Join(t.TempDir(), "没有这个文件.css")
	code := run([]string{
		"-filename", writeTxt(t),
		"-out", filepath.Join(t.TempDir(), "out"),
		"-cover", "none",
		"-format", "epub",
		"-custom-css-file", missingCSS,
	})
	if code == exitOK {
		t.Fatal("CSS 文件缺失导致转换失败时退出码不能为 0")
	}
	if code != exitUsage {
		t.Errorf("退出码 = %d, 期望 %d", code, exitUsage)
	}
}
