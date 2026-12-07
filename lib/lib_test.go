package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/model"
)

// lib 包的两个导出函数只是 C 指针与 Go 值之间的薄壳,实体是 convertBook / previewBook,
// 这里直接测实体。错误码是 cgo 宿主的编程接口,一旦发出去就不能再改,
// 所以每个阶段的码都要钉住。

// writeBook 造一本小书,返回 txt 路径。
func writeBook(t *testing.T) string {
	t.Helper()
	var sb strings.Builder
	for _, title := range []string{"第一章 起点", "第二章 转折", "第三章 结局"} {
		sb.WriteString(title)
		sb.WriteString("\n这是正文内容。\n")
	}
	path := filepath.Join(t.TempDir(), "测试书.txt")
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// params 组装 cgo 入参 JSON。Book 没有 json tag,键名就是字段名。
func params(t *testing.T, fields map[string]any) string {
	t.Helper()
	bs, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return string(bs)
}

func TestConvertBookInvalidJSONReturnsParamError(t *testing.T) {
	if got := convertBook("{不是 JSON"); got != 1 {
		t.Errorf("非法 JSON 应返回 1, 实际 %d", got)
	}
}

func TestConvertBookRejectsNonTxt(t *testing.T) {
	p := params(t, map[string]any{"filename": filepath.Join(t.TempDir(), "书.pdf")})
	if got := convertBook(p); got != 2 {
		t.Errorf("非 txt 应返回校验错误 2, 实际 %d", got)
	}
}

// 文件不存在要在解析阶段失败,而不是悄悄产出一本空书。
func TestConvertBookMissingFileReturnsParseError(t *testing.T) {
	p := params(t, map[string]any{
		"filename": filepath.Join(t.TempDir(), "没有这本书.txt"),
		"out":      filepath.Join(t.TempDir(), "out"),
		"format":   "epub",
		"cover":    "none",
	})
	if got := convertBook(p); got != 3 {
		t.Errorf("文件不存在应返回解析错误 3, 实际 %d", got)
	}
}

func TestConvertBookMissingOutputDirReturnsCheckError(t *testing.T) {
	p := params(t, map[string]any{
		"filename": writeBook(t),
		"out":      filepath.Join(t.TempDir(), "不存在的目录", "书"),
		"format":   "epub",
		"cover":    "none",
	})
	if got := convertBook(p); got != 2 {
		t.Errorf("输出目录不存在应在校验阶段就返回 2, 实际 %d", got)
	}
}

func TestConvertBookSuccessWritesProduct(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "测试书")
	p := params(t, map[string]any{
		"filename": writeBook(t),
		"out":      out,
		"format":   "epub",
		"cover":    "none",
	})

	if got := convertBook(p); got != 0 {
		t.Fatalf("转换应成功, 实际错误码 %d", got)
	}
	if _, err := os.Stat(out + ".epub"); err != nil {
		t.Errorf("产物未生成: %v", err)
	}
}

// cgo 转换不能往宿主的 stdout 写东西:很多宿主(嵌入脚本引擎、GUI)会把它当成协议数据。
func TestConvertBookStaysSilentOnStdout(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	code := convertBook(params(t, map[string]any{
		"filename": writeBook(t),
		"out":      filepath.Join(t.TempDir(), "静默"),
		"format":   "epub",
		"cover":    "none",
	}))
	_ = w.Close()
	os.Stdout = old
	bs := make([]byte, 4096)
	n, _ := r.Read(bs)
	if n > 0 {
		t.Errorf("转换往 stdout 写了内容: %q", bs[:n])
	}
	if code != 0 {
		t.Fatalf("转换失败, 错误码 %d", code)
	}
}

func TestPreviewBookInvalidJSON(t *testing.T) {
	got := previewBook("{不是 JSON")
	if !strings.HasPrefix(got, "ERROR: 参数错误") {
		t.Errorf("非法 JSON 应返回参数错误文本, 实际 %q", got)
	}
}

func TestPreviewBookReturnsSectionsJSON(t *testing.T) {
	got := previewBook(params(t, map[string]any{
		"filename": writeBook(t),
		"cover":    "none",
	}))
	if strings.HasPrefix(got, "ERROR:") {
		t.Fatalf("preview 失败: %s", got)
	}
	var sections []model.Section
	if err := json.Unmarshal([]byte(got), &sections); err != nil {
		t.Fatalf("返回值不是合法章节 JSON: %v (%s)", err, got)
	}
	if len(sections) == 0 {
		t.Error("章节列表为空")
	}
}

// preview 不能顺手把书也生成了:宿主只是想看章节结构。
func TestPreviewBookWritesNoFiles(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "测试书.txt")
	if err := os.WriteFile(src, []byte("第一章 标题\n正文\n第二章 标题\n正文\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got := previewBook(params(t, map[string]any{
		"filename": src,
		"out":      filepath.Join(dir, "预览"),
		"cover":    "none",
	}))
	if strings.HasPrefix(got, "ERROR:") {
		t.Fatalf("preview 失败: %s", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("preview 只该解析不落盘, 目录里却有: %v", names)
	}
}

func TestPreviewBookMissingFileReturnsParseError(t *testing.T) {
	got := previewBook(params(t, map[string]any{
		"filename": filepath.Join(t.TempDir(), "没有.txt"),
		"cover":    "none",
	}))
	if !strings.HasPrefix(got, "ERROR: 解析错误") {
		t.Errorf("文件不存在应报解析错误, 实际 %q", got)
	}
}
