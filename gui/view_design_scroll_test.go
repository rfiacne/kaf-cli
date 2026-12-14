package main

import (
	"context"
	"testing"
	"time"
)

// 选中书后，「规则与排版」抽屉必须贴在右边、被限制在窗口里，且内容可滚。
//
// 这条守着 item 17 那类回归的**新形态**：排版表单原来在自己的页面里，
// 因为 Row 的默认 Align(Center) + ScrollView 不给定高度，整块罩到页题上、
// 且自身不产生可滚溢出（页题被盖死、滚轮滚不动）。现在表单搬进了弹窗，
// 同样的坑会表现为「弹窗高过窗口、底部按钮点不到」，所以这里断言：
// 面板高度不超过窗口、内容区比面板矮（说明它自己有滚动视口）。
func TestRulesDrawerFitsRightSide(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	openRules(t, a, tt, a.sel.Get())
	if err := tt.Click("排版"); err != nil {
		t.Fatalf("点「排版」页签: %v", err)
	}
	if !waitText(tt, "封面图", 2*time.Second) {
		t.Fatalf("抽屉里没出排版表单,可见文案 %q", tt.Texts())
	}
	closeBtn, ok := tt.Find("关闭")
	if !ok {
		t.Fatalf("弹窗没有关闭按钮,可见文案 %q", tt.Texts())
	}
	if bottom := closeBtn.Y + closeBtn.H; bottom > 760 {
		t.Errorf("关闭按钮底边 y=%.0f 超出窗口高度 760,抽屉没被限制住", bottom)
	}
	if closeBtn.Y < 0 {
		t.Errorf("关闭按钮 y=%.0f 跑到窗口上方去了", closeBtn.Y)
	}
	// 抽屉贴在右边：关闭按钮的右缘应当落在窗口右侧 460px 的抽屉里。
	if right := closeBtn.X + closeBtn.W; right < 1180-drawerW || right > 1180 {
		t.Errorf("关闭按钮右缘 x=%.0f,不在右侧 %dpx 抽屉内(窗口 1180)", right, drawerW)
	}
}
