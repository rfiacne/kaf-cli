package mcp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/server"

	"github.com/ystyle/kaf-cli/internal/model"
)

// newTestService 注册一次工具:顺带覆盖 RegisterTools,并让 service 拿到版本号。
func newTestService(t *testing.T) *ConverterService {
	t.Helper()
	t.Setenv("KAF_CLI_NO_TELEMETRY", "1")
	svc := &ConverterService{}
	svc.RegisterTools(server.NewMCPServer("test", "test"), "test")
	return svc
}

// writeTxt 在临时目录写一本两章的小书,返回文件路径。
func writeTxt(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "测试书.txt")
	content := strings.Join([]string{"第一章 起", "正文A", "第二章 走", "正文B", ""}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// writeTxtNamed 造一本指定书名的 txt,用于需要区分产物的并发用例。
func writeTxtNamed(t *testing.T, bookname string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), bookname+".txt")
	content := strings.Join([]string{
		"第一章 起", bookname + "的正文A",
		"第二章 走", bookname + "的正文B", "",
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvertBookRequiresFilename(t *testing.T) {
	svc := newTestService(t)
	if _, _, err := svc.convertBook(context.Background(), map[string]any{}); err == nil {
		t.Fatal("缺少 filename 时必须返回错误")
	}
}

func TestConvertBookMissingFileReturnsError(t *testing.T) {
	svc := newTestService(t)
	args := map[string]any{
		"filename": filepath.Join(t.TempDir(), "没有这个文件.txt"),
		"out":      filepath.Join(t.TempDir(), "out"),
	}
	if _, _, err := svc.convertBook(context.Background(), args); err == nil {
		t.Fatal("输入文件不存在时必须返回错误")
	}
}

// 成功路径必须返回书名和确实存在的产物绝对路径:
// 客户端拿这个路径渲染可点击链接,返回不存在的路径等于骗用户。
func TestConvertBookReturnsExistingAbsolutePath(t *testing.T) {
	svc := newTestService(t)
	src := writeTxt(t)
	out := filepath.Join(filepath.Dir(src), "输出结果")

	name, file, err := svc.convertBook(context.Background(), map[string]any{
		"filename": src,
		"out":      out,
		"format":   "epub",
		"cover":    "none",
		"author":   "测试作者",
	})
	if err != nil {
		t.Fatalf("转换失败: %v", err)
	}
	if name == "" {
		t.Error("书名为空,客户端无法生成可读的返回结果")
	}
	if !filepath.IsAbs(file) {
		t.Errorf("返回路径应为绝对路径: %q", file)
	}
	if ext := filepath.Ext(file); ext != ".epub" {
		t.Errorf("产物后缀 = %q, 期望 .epub", ext)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatalf("产物不存在: %v", err)
	}
	if info.Size() == 0 {
		t.Error("产物为空文件")
	}
	// format=epub 时不应顺带产出其他格式。
	for _, ext := range []string{".azw3", ".mobi"} {
		if _, err := os.Stat(out + ext); err == nil {
			t.Errorf("format=epub 却多产出了 %s", ext)
		}
	}
}

func TestConvertBookRespectsCancellation(t *testing.T) {
	svc := newTestService(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := svc.convertBook(ctx, map[string]any{
		"filename": writeTxt(t),
		"out":      filepath.Join(t.TempDir(), "out"),
		"format":   "epub",
		"cover":    "none",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("已取消的请求应返回 context.Canceled, 实际: %v", err)
	}
}

// 同一个输出路径上排队时必须能被取消:占住那把锁模拟"上一本还在转",
// 新请求不能一直挂到前一个结束(kindlegen 可以跑几分钟)。
func TestConvertBookCancellationWhileQueued(t *testing.T) {
	svc := newTestService(t)
	out := filepath.Join(t.TempDir(), "out")

	release, err := svc.outLocks.acquire(context.Background(), outputKey(out))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)

	args := map[string]any{
		"filename": writeTxt(t),
		"out":      out,
		"format":   "epub",
		"cover":    "none",
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, cerr := svc.convertBook(canceledCtx, args); !errors.Is(cerr, context.Canceled) {
		t.Errorf("已取消的请求应立刻失败, 实际: %v", cerr)
	}

	ctx, cancelTimeout := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancelTimeout()

	start := time.Now()
	_, _, err = svc.convertBook(ctx, args)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("排队期间应响应取消, 实际: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("排队取消不该等前一个转换结束, 实际耗时 %v", elapsed)
	}
}

// 两本不同的书写到不同路径,不需要串行。这是把全局锁换成按输出路径加锁的目的。
func TestConvertBookRunsDifferentOutputsInParallel(t *testing.T) {
	svc := newTestService(t)
	dir := t.TempDir()
	bookA := writeTxtNamed(t, "甲书")
	bookB := writeTxtNamed(t, "乙书")

	type result struct {
		file string
		err  error
	}
	results := make([]result, 2)
	args := []map[string]any{
		{"filename": bookA, "out": filepath.Join(dir, "甲"), "format": "epub", "cover": "none"},
		{"filename": bookB, "out": filepath.Join(dir, "乙"), "format": "epub", "cover": "none"},
	}

	var wg sync.WaitGroup
	for i := range args {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, file, err := svc.convertBook(context.Background(), args[i])
			results[i] = result{file, err}
		}(i)
	}
	wg.Wait()

	for i, got := range results {
		if got.err != nil {
			t.Fatalf("第 %d 本转换失败: %v", i+1, got.err)
		}
		if _, err := os.Stat(got.file); err != nil {
			t.Errorf("第 %d 本产物缺失: %v", i+1, err)
		}
	}
	// 产物不能串书:各自的输出名各自的文件。
	if results[0].file == results[1].file {
		t.Errorf("两本书返回了同一个产物: %s", results[0].file)
	}
}

// 并发回归:两个请求写同一个输出名时,按输出路径的锁必须把它们串行化,
// 最终留完整产物,不能因为两边同时写盘而损坏。
func TestConvertBookSerialisesConversions(t *testing.T) {
	svc := newTestService(t)

	dir := t.TempDir()
	out := filepath.Join(dir, "same-output")
	results := make([]string, 2)
	errs := make([]error, 2)

	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			src := filepath.Join(dir, "书A.txt")
			if i == 1 {
				src = filepath.Join(dir, "书B.txt")
			}
			content := "第一章 起\n正文A\n第二章 走\n正文B\n"
			if err := os.WriteFile(src, []byte(content), 0o600); err != nil {
				errs[i] = err
				return
			}
			_, file, err := svc.convertBook(context.Background(), map[string]any{
				"filename": src,
				"out":      out,
				"format":   "epub",
				"cover":    "none",
			})
			results[i], errs[i] = file, err
		}(i)
	}
	wg.Wait()

	for i := range results {
		if errs[i] != nil {
			t.Fatalf("第%d个并发请求失败: %v", i+1, errs[i])
		}
		info, err := os.Stat(results[i])
		if err != nil {
			t.Fatalf("第%d个请求的产物缺失: %v", i+1, err)
		}
		if info.Size() == 0 {
			t.Errorf("第%d个请求的产物为空,疑似被并发覆盖", i+1)
		}
	}
	if results[0] != out+".epub" || results[1] != out+".epub" {
		t.Errorf("两个请求应返回同一个输出: %q / %q", results[0], results[1])
	}
}

// 工具参数改名后旧名必须继续接受:已经配好的客户端不会改参数名。
func TestApplyBookArgumentsAcceptsLegacyUnknownTitle(t *testing.T) {
	book, err := model.NewBookSimple("书.txt")
	if err != nil {
		t.Fatal(err)
	}
	applyBookArguments(book, map[string]any{"unknow-title": "旧名正文"})
	if book.UnknownTitle != "旧名正文" {
		t.Errorf("旧参数名没生效: %q", book.UnknownTitle)
	}

	book, err = model.NewBookSimple("书.txt")
	if err != nil {
		t.Fatal(err)
	}
	applyBookArguments(book, map[string]any{"unknown-title": "新名正文"})
	if book.UnknownTitle != "新名正文" {
		t.Errorf("新参数名没生效: %q", book.UnknownTitle)
	}

	// 两个同时给时新名优先。
	book, err = model.NewBookSimple("书.txt")
	if err != nil {
		t.Fatal(err)
	}
	applyBookArguments(book, map[string]any{"unknown-title": "新", "unknow-title": "旧"})
	if book.UnknownTitle != "新" {
		t.Errorf("新旧同时传时应取新名, 实际 %q", book.UnknownTitle)
	}
}

// JSON-RPC 里的数字都是 float64,映射时转错了不会报错只会默默丢参数。
func TestApplyBookArgumentsMapsNumbersAndDefaults(t *testing.T) {
	book, err := model.NewBookSimple("书.txt")
	if err != nil {
		t.Fatal(err)
	}
	applyBookArguments(book, map[string]any{
		"indent":                  float64(4),
		"max":                     float64(50),
		"cover-orly-idx":          float64(7),
		"separate-chapter-number": true,
	})
	if book.Format != "epub" {
		t.Errorf("format 缺省时应为 epub, 实际 %q", book.Format)
	}
	if book.Indent != 4 || book.Max != 50 || book.CoverOrlyIdx != 7 || !book.SeparateChapterNumber {
		t.Errorf("数值/布尔参数映射错误: indent=%d max=%d idx=%d sep=%v",
			book.Indent, book.Max, book.CoverOrlyIdx, book.SeparateChapterNumber)
	}
}

func TestRepoURLToolIsRegistered(t *testing.T) {
	svc := newTestService(t)
	if svc.version != "test" {
		t.Errorf("RegisterTools 应记录版本号, 实际 %q", svc.version)
	}
}
