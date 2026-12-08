package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 队列空着的时候,后三页也得说清楚现状(默认规则、默认排版、示例命令),
// 不能只剩一句副标题——那是用户报告「后面的页面没东西」时看到的样子。
func TestPagesUsableWithEmptyQueue(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1140, 700)
	tt.Advance(100 * time.Millisecond)

	checks := map[string]string{
		"章节与正则":   "先在「转换队列」里选中一本书",
		"封面与排版":   "先在「转换队列」里选中一本书",
		"CLI 与日志": "命令行按当前参数生成",
	}
	for tab, want := range checks {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("切到 %s: %v", tab, err)
		}
		tt.Advance(150 * time.Millisecond)
		if !tt.HasText(want) {
			lines := visibleLines(tt)
			if len(lines) < 4 {
				t.Errorf("%s 在空队列下几乎空白(%d 段): %v", tab, len(lines), lines)
			} else {
				t.Errorf("%s 在空队列下没给出默认值说明 %q", tab, want)
			}
		}
	}
}

// visibleLines 挑出有意义的文字,方便失败时一眼看出页面剩了什么。
func visibleLines(tt *ui.Tester) []string {
	var lines []string
	for _, s := range tt.Texts() {
		if len([]rune(s)) > 3 {
			lines = append(lines, s)
		}
	}
	return lines
}
