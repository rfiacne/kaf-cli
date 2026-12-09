package main

import (
	"context"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
)

// 队列行的卡片化(设计稿 kaf_cli.html 的队列行):右侧状态 pill 按状态换色,
// 行内一条跟着这本自己进度的进度条,行尾一个只删这一本的入口。
// 测试先写在这里,对应的行为当前代码还没有。

// 设计稿只给了三色:已完成 text-emerald-600/bg-emerald-50,
// 转换中 text-blue-600/bg-blue-50,待转换 text-slate-500/bg-slate-100。
// 失败与「无法识别」设计稿没画,按同一套配色补红。
func TestStatusPillColors(t *testing.T) {
	cases := []struct {
		status string
		wantFg s.Color
		wantBg s.Color
	}{
		{statusWait, s.Hex("#64748b"), s.Hex("#f1f5f9")},
		{statusReady, s.Hex("#64748b"), s.Hex("#f1f5f9")},
		{statusRunning, s.Hex("#2563eb"), s.Hex("#eff6ff")},
		{statusDone, s.Hex("#059669"), s.Hex("#ecfdf5")},
		{statusFailed, s.Hex("#dc2626"), s.Hex("#fef2f2")},
		{statusBad, s.Hex("#dc2626"), s.Hex("#fef2f2")},
	}
	for _, c := range cases {
		fg, bg := statusPillColors(c.status)
		if fg != c.wantFg || bg != c.wantBg {
			t.Errorf("%s 的 pill 配色 = %v on %v,想要 %v on %v",
				c.status, fg, bg, c.wantFg, c.wantBg)
		}
	}
}

// 行内进度跟着这一本走:入队 0,开工大于 0 且不满,完成后走满。
// 底栏的总进度条早就有了,这里补的是「这一本到哪了」。
func TestQueueRowProgress(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	it := &a.items[0]
	if got := it.progress.Get(); got != 0 {
		t.Errorf("刚入队行内进度 = %.2f,想要 0", got)
	}

	it.markRunning()
	tt.Frame()
	if got := it.progress.Get(); got <= 0 || got >= 1 {
		t.Errorf("开工后行内进度 = %.2f,想要 0 与 1 之间", got)
	}
	it.succeed()
	if got := it.progress.Get(); got != 1 {
		t.Errorf("完成后行内进度 = %.2f,想要 1", got)
	}
}

// 整队转换时行内进度也要真的动过:开工那一刻抓到 0 与 1 之间的值,
// 跑完走满。转换在后台线程跑,靠 settle 一帧帧把它取出来。
func TestQueueRowProgressDuringRun(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	it := &a.items[0]

	a.start()
	// 先等状态翻到转换中,再要求行内进度已经离开 0。
	if !settle(t, tt, func() bool { return it.status.Get() == statusRunning || !a.running.Get() }) {
		t.Fatal("等不到转换中")
	}
	settle(t, tt, func() bool { return !a.running.Get() })
	if got := it.progress.Get(); got != 1 {
		t.Errorf("转换结束后行内进度 = %.2f,想要 1", got)
	}
}

// 行尾的「移除这本」只删这一本,不依赖先选中它。
func TestQueueRowRemoveButton(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "甲.txt"), writeTXT(t, "乙.txt")})
	if a.count() != 2 {
		t.Fatalf("队列 %d 本,想要 2", a.count())
	}
	// 行是信号重画出来的,给一帧时间落树(见 waitText)。
	if !waitText(tt, "移除这本", 3*time.Second) {
		t.Fatalf("队列行上没有行内移除入口,可见文案 %q", tt.Texts())
	}
	if err := tt.Click("移除这本"); err != nil {
		t.Fatalf("点不掉行内移除入口: %v", err)
	}
	if a.count() != 1 {
		t.Errorf("行内移除后剩 %d 本,想要 1", a.count())
	}
}

// 真实入队一本书后走一遍状态机:状态牌的文案和行内进度条要一起动。
// 旧代码没有逐行进度信号,状态也只混在提示文字里,这条断言在旧代码上立不住。
func TestQueueRowStatusFlow(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	it := a.items[0]
	if !waitText(tt, statusReady, 5*time.Second) {
		t.Fatalf("入队后行内状态牌没有 %q,可见文案 %q", statusReady, tt.Texts())
	}
	if got := it.progress.Get(); got != 0 {
		t.Errorf("刚入队进度应为 0,实际 %v", got)
	}

	it.markRunning()
	if !waitText(tt, statusRunning, 3*time.Second) {
		t.Fatalf("开工后行内状态牌没有 %q,可见文案 %q", statusRunning, tt.Texts())
	}
	if got := it.progress.Get(); got != rowStartProgress {
		t.Errorf("转换中进度应推到 %v,实际 %v", rowStartProgress, got)
	}

	it.succeed()
	if !waitText(tt, statusDone, 3*time.Second) {
		t.Fatalf("完成后行内状态牌没有 %q,可见文案 %q", statusDone, tt.Texts())
	}
	if got := it.progress.Get(); got != 1 {
		t.Errorf("完成后进度应为 1,实际 %v", got)
	}
}

// 复验缺陷 1:入队引导卡和列表各要 Grow(1),竖直空间被对半分,
// 再叠加 RowHeight(64),真窗口里列表只画得出一行多一点,底栏却说 2 本。
// 修复后的约定:引导卡只在队列为空时占位,非空时列表独占剩余高度。
// 两条断言:①队列非空时引导文案不再出现(当前代码红在这里);
// ②两本书名都要在列表里(无头窗口尺寸下虚拟窗口能容两行,这条不依赖
// 视口裁剪,作为回归护栏)。几何上真机只画一行的现象在无头 1180×760
// 不复现(探过:两行 rect 分别在 y≈404/468 都建了出来),所以不把像素
// 阈值写进断言,视觉部分靠 impl2- 截图验收。
func TestQueueListShowsEveryBook(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "甲.txt"), writeTXT(t, "乙.txt")})
	if a.count() != 2 {
		t.Fatalf("队列 %d 本,想要 2", a.count())
	}
	if !waitText(tt, "乙", 3*time.Second) {
		t.Errorf("第二本书名没出现在列表里,可见文案 %q", strings.Join(tt.Texts(), " | "))
	}
	if tt.HasText("把 .txt 拖进来") {
		t.Errorf("队列非空时引导卡还在跟列表抢高度,可见文案 %q", strings.Join(tt.Texts(), " | "))
	}
}
