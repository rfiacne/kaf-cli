package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 嵌入的 lucide 图标必须都在、都能解析。图标是打包进产物的资源,
// 少一个文件或者坏一个 XML 都该在这里炸,而不是等界面上缺一块。
func TestLucideIconsEmbed(t *testing.T) {
	entries, err := lucideFS.ReadDir("assets/lucide")
	if err != nil {
		t.Fatalf("读不到嵌入目录: %v", err)
	}
	if len(entries) < 8 {
		t.Errorf("嵌入图标只有 %d 个,界面用到的都该在", len(entries))
	}
	// 界面会点到的名字一个都不能少。
	for _, name := range []string{
		"book-open", "list-checks", "scan-text", "palette", "terminal",
		"file-plus", "play", "square",
	} {
		if _, err := lucideFS.ReadFile("assets/lucide/" + name + ".svg"); err != nil {
			t.Errorf("缺图标 %s: %v", name, err)
		}
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".svg") {
			continue // LICENSE 也在包里,但不是图标。
		}
		data, err := lucideFS.ReadFile("assets/lucide/" + e.Name())
		if err != nil {
			t.Errorf("读 %s 失败: %v", e.Name(), err)
			continue
		}
		if !strings.Contains(string(data), "currentColor") {
			t.Errorf("%s 没用 currentColor,图标会顶掉文字颜色", e.Name())
		}
		if _, err := ui.ParseSVG(data); err != nil {
			t.Errorf("%s 解析不了: %v", e.Name(), err)
		}
	}
}
