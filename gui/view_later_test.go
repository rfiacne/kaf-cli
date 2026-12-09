package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 复现用户看到的情况:窗口先开起来(队列是空的),之后才添加文件。
// 章节页与排版页跟随「当前选中项」,如果加完文件不重绘,这两页就只剩标题。
func TestPagesRefreshAfterAddingLater(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1140, 700)

	// 空队列时先看过一眼这两页。
	for _, tab := range []string{"章节与正则", "封面与排版"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("点 %s: %v", tab, err)
		}
	}

	// 走真实入口:按钮/拖拽都调 enqueue。
	a.enqueue([]string{writeTXT(t, "活着.txt")})
	if err := tt.Click("转换队列"); err != nil {
		t.Fatal(err)
	}
	if !waitText(tt, "就绪 1 本", 10*time.Second) {
		t.Fatalf("加完文件后队列没更新:%v", tt.Texts())
	}

	for tab, want := range map[string]string{
		"章节与正则":   "章节标题正则 -match",
		"封面与排版":   "封面模式 -cover",
		"CLI 与日志": "kaf-cli -bookname",
	} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("点 %s: %v", tab, err)
		}
		if !waitText(tt, want, 3*time.Second) {
			t.Errorf("%s 页缺少 %q,实际显示:%v", tab, want, tt.Texts())
		}
	}
}
