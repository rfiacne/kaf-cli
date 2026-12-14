package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 三个页签都能点开,每页显示自己的内容;中文标题能读回来。
// 章节正则/封面排版不再占页签,改由「默认设置」页 + 队列行「规则」弹窗承担（item 30）。
func TestTabs(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	for _, want := range []struct{ tab, text string }{
		{"转换队列", "添加 TXT"},
		{"默认设置", "正则规则"},
		{"CLI 与日志", "等价 kaf-cli 命令"},
	} {
		if err := tt.Click(want.tab); err != nil {
			t.Fatalf("click %s: %v", want.tab, err)
		}
		if !tt.HasText(want.text) {
			t.Errorf("tab %s: want %q, texts %q", want.tab, want.text, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding at %v", u)
	}
}

// TestEnqueueTellsYouWhenNothingLands 来自实测反馈:选完文件后队列没变化,
// 界面一句话也不说,人就以为程序坏了。日志要把原因讲清楚,顺手弹一条提示。
func TestEnqueueTellsYouWhenNothingLands(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("CLI 与日志"); err != nil {
		t.Fatalf("click CLI 与日志: %v", err)
	}

	missing := filepath.Join(t.TempDir(), "不存在.txt")
	a.enqueue([]string{filepath.Join(t.TempDir(), "笔记.md"), missing})
	if !waitText(tt, "都没加入", 3*time.Second) {
		t.Errorf("一本都没加入时日志没讲原因,实际:%q", tt.Texts())
	}

	a.enqueue([]string{writeTXT(t, "活着.txt")})
	if !waitText(tt, "加入 1 本", 3*time.Second) {
		t.Errorf("正常入队时日志没记笔数,实际:%q", tt.Texts())
	}
}
