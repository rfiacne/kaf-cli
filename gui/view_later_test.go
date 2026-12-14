package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 复现用户看到的情况:窗口先开起来(队列是空的),之后才添加文件。
// 现在规则与排版不再有独立页签:默认值在「默认设置」页随时可改(不必先有书),
// 新入队的书继承它;单本的改动走队列行「规则」弹窗。
func TestDefaultsUsableBeforeAnyBook(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1140, 700)

	// 空队列时先看一眼默认设置页。
	if err := tt.Click("默认设置"); err != nil {
		t.Fatalf("点 默认设置: %v", err)
	}
	if !waitText(tt, "章节标题正则 -match", 3*time.Second) {
		t.Fatalf("空队列时默认设置页没有规则表单,实际显示:%v", tt.Texts())
	}
	// 空队列时就能改默认值。
	a.defaults.indent.Set("3")
	a.rememberPrefs()

	// 走真实入口:按钮/拖拽都调 enqueue。
	a.enqueue([]string{writeTXT(t, "活着.txt")})
	if err := tt.Click("转换队列"); err != nil {
		t.Fatal(err)
	}
	if !waitText(tt, "就绪 1 本", 10*time.Second) {
		t.Fatalf("加完文件后队列没更新:%v", tt.Texts())
	}
	if got := itemNamed(t, a, "活着.txt").indent.Get(); got != "3" {
		t.Errorf("新书缩进 %q,应该继承默认设置页改过的 3", got)
	}
}
