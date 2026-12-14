package main

import (
	"regexp"
	"strings"
	"testing"
)

// TestConsolePanelRendersTaggedRows 盯日志面板的渲染形状(不只是归类):
// 一行一个 Text、行首是稿子那种「[HH:MM:SS] [LEVEL] 」前缀、六个档位各自的
// 级别名都要出现在面板里。渲染层以前把时间戳的方括号吞了,归类与颜色单测
// 全都发现不了——所以这条钉在渲染上。
func TestConsolePanelRendersTaggedRows(t *testing.T) {
	a, tt := newWindowedApp(t)
	// 六档各来一行(与 loglevel_test.go 的主用例同源)。
	for _, line := range []string{
		"加入 2 本。",
		"正在读取txt文件...",
		"读取文件耗时: 771.8555ms",
		"kindlegen 转换完成,但存在警告",
		"转换为mobi格式失败: exit status 2",
		"转换完成! 总耗时: 1.5799769s",
	} {
		a.console.WriteString(line + "\n")
	}
	if !settle(t, tt, func() bool { return len(a.console.Value()) > 0 }) {
		t.Fatal("日志没进缓冲")
	}
	if err := tt.Click("CLI 与日志"); err != nil {
		t.Fatalf("切到 CLI 与日志: %v", err)
	}
	tt.Frame()

	texts := tt.Texts()
	joined := strings.Join(texts, "\n")
	// 每档一行正文都渲染出来了。
	for _, want := range []string{"加入 2 本。", "正在读取txt文件...", "读取文件耗时: 771.8555ms",
		"kindlegen 转换完成,但存在警告", "转换为mobi格式失败: exit status 2", "转换完成! 总耗时: 1.5799769s"} {
		if !strings.Contains(joined, want) {
			t.Errorf("日志面板里没有 %q,可见文案 %v", want, visibleLines(tt))
		}
	}
	// 前缀成对出现:[HH:MM:SS] 与 [LEVEL] 各带方括号。
	tagged := regexp.MustCompile(`\[\d{2}:\d{2}:\d{2}\] \[(INFO|OK|WARN|ERR)\] `)
	if n := len(tagged.FindAllString(joined, -1)); n < 6 {
		t.Errorf("带「[HH:MM:SS] [LEVEL]」前缀的行只有 %d 条,想要 6 条(六档各一行)。可见文案 %v", n, visibleLines(tt))
	}
	for _, lvl := range []string{"[INFO]", "[OK]", "[WARN]", "[ERR]"} {
		if !strings.Contains(joined, lvl) {
			t.Errorf("面板里没有级别名 %s,可见文案 %v", lvl, visibleLines(tt))
		}
	}
	// 前缀必须与正文分成两个 Text:颜色不同(前缀暗一档),不能拼成一坨。
	var prefixes int
	for _, s := range texts {
		if ok, _ := regexp.MatchString(`^\[\d{2}:\d{2}:\d{2}\] \[(INFO|OK|WARN|ERR)\] $`, s); ok {
			prefixes++
		}
	}
	if prefixes < 6 {
		t.Errorf("独立成 Text 的前缀只有 %d 个,想要 6 个(前缀与正文得分开才谈得上两种颜色)", prefixes)
	}
}
